#!/usr/bin/env python3
"""Publish one owned Homebrew formula through verified tap PR squash merge."""

from __future__ import annotations

import argparse
import stat
import sys
from dataclasses import dataclass
from pathlib import Path

sys.dont_write_bytecode = True

import homebrew_pr as policy  # noqa: E402
import homebrew_pr_records as rec  # noqa: E402
from homebrew_github import SourceReleaseClient  # noqa: E402
from homebrew_pr import Head, Main  # noqa: E402
from homebrew_release import ReleaseSource as Source  # noqa: E402
from homebrew_release import load_receipt, refresh_release  # noqa: E402
from homebrew_release_state import ReleaseSnapshot  # noqa: E402
from homebrew_tap_github import HomebrewTapClient, TapPort  # noqa: E402
from release_lane_api_records import RefRecord  # noqa: E402
from release_lane_artifacts import require_real_dir, require_regular  # noqa: E402
from release_lane_records import ReleaseLaneError, fail, write_outputs  # noqa: E402
from release_manifest import ReleaseVerificationError  # noqa: E402

TEMPLATE_PATH = Path(__file__).with_name("homebrew_formula.rb.tmpl")
TAP_MAIN_REF = f"refs/heads/{rec.TAP_DEFAULT_BRANCH}"
CANDIDATE_MODE = 0o644
PROGRESS = "tag version release_id source_sha branch pr_number head_sha merge_sha run_url".split()
Progress = dict[str, str]
Outputs = dict[str, str]


@dataclass(frozen=True)
class PublishRequest:
    receipt_path: Path
    candidate_tap: Path
    app_slug: str
    run_url: str


@dataclass(frozen=True)
class Context:
    req: PublishRequest
    snapshot: ReleaseSnapshot
    template: str
    candidate: bytes
    tag: str
    source_sha: str
    branch: str
    source: Source
    tap: TapPort
    progress: Progress


class PublishFailure(ReleaseLaneError):
    def __init__(self, message: str, values: Outputs) -> None:
        super().__init__(message)
        self.values = values


def _audit(ctx: Context, run_url: str) -> str:
    return policy.audit_body(ctx.tag, ctx.source_sha, run_url)


def _validate_pr(ctx: Context, detail: rec.PullRequestDetail, body: str) -> None:
    policy.validate_pr_identity(
        detail, ctx.branch, policy.pr_title(ctx.tag), body, ctx.req.app_slug
    )


def _action(ctx: Context, formula: bytes | None) -> str:
    return policy.candidate_formula_action(ctx.template, ctx.snapshot, formula, ctx.candidate)


def _load_context(req: PublishRequest, source: Source, tap: TapPort, progress: Progress) -> Context:
    policy.validate_app_slug(req.app_slug)
    progress["run_url"] = policy.validate_run_url(req.run_url)
    snap = load_receipt(req.receipt_path)
    release = snap.release
    tag = release.tag
    branch = policy.branch_name(tag)
    progress["tag"] = tag
    progress["version"] = release.version
    progress["release_id"] = str(release.release_id)
    progress["source_sha"] = release.source_sha
    progress["branch"] = branch
    if refresh_release(req.receipt_path, source) != snap:
        fail("release receipt changed during publication")
    try:
        tmpl = TEMPLATE_PATH.read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError) as error:
        fail(f"cannot read canonical formula template: {error}")
    root = req.candidate_tap
    require_real_dir(root, "candidate tap")
    require_real_dir(root / rec.FORMULA_DIR, "candidate Formula directory")
    path = root / rec.FORMULA_PATH
    require_regular(path, "candidate formula")
    if stat.S_IMODE(path.lstat().st_mode) != CANDIDATE_MODE:
        fail("candidate formula mode must be 0644")
    try:
        cand = path.read_bytes()
    except OSError as error:
        fail(f"cannot read candidate formula: {error}")
    if policy.expected_candidate_formula(tmpl, snap) != cand:
        fail("candidate formula bytes do not match the retained release receipt")
    return Context(req, snap, tmpl, cand, tag, release.source_sha, branch, source, tap, progress)


def _read_commit_formula(
    tap: TapPort, sha: str
) -> tuple[rec.TapCommit, rec.TapTree, rec.GitTreeEntry | None, bytes | None]:
    commit = tap.read_commit(sha)
    tree = tap.read_tree(commit.tree_sha)
    leaf = policy.formula_leaf(tree)
    data = None if leaf is None else tap.read_blob(leaf.sha)
    return commit, tree, leaf, data


def _read_main(tap: TapPort) -> Main:
    ref = tap.read_main_ref()
    policy.validate_ref(ref, TAP_MAIN_REF)
    _, tree, leaf, data = _read_commit_formula(tap, ref.sha)
    return Main(ref.sha, tree, leaf, data)


def _validate_head_commit(ctx: Context, main: Main, head_sha: str, *, matches: bool) -> Head:
    commit, tree, _, data = _read_commit_formula(ctx.tap, head_sha)
    parent = policy.sole_parent_sha(commit)
    policy.require_ancestor_status(
        ctx.tap.compare_commits(parent, main.ref_sha), "candidate parent"
    )
    _, parent_tree, parent_leaf, parent_bytes = _read_commit_formula(ctx.tap, parent)
    if matches:
        policy.require_formula_unchanged(parent_leaf, main.leaf, parent_bytes, main.formula)
        if _action(ctx, main.formula) not in ("created", "updated"):
            fail("current tap main formula does not accept the candidate")
    head_leaf, base_leaf = policy.require_single_formula_change(parent_tree, tree)
    if data is None:
        fail("head tree is missing Formula/chameleon.rb")
    policy.require_formula_match(head_leaf, data, ctx.candidate)
    run_url = policy.recover_commit_run_url(commit.message, ctx.tag, ctx.source_sha)
    ctx.progress.update(run_url=run_url, head_sha=head_sha)
    return Head(head_sha, head_leaf.sha, base_leaf is not None, run_url)


def _approve_open_pr(ctx: Context, main: Main, detail: rec.PullRequestDetail) -> Head:
    ref = ctx.tap.read_branch_ref(ctx.branch)
    if ref is None:
        fail("open pull request release branch is absent")
    policy.validate_ref(ref, f"refs/heads/{ctx.branch}")
    if ref.sha != detail.head_sha:
        fail("open pull request head does not match its release branch")
    head = _validate_head_commit(ctx, main, detail.head_sha, matches=True)
    _validate_pr(ctx, detail, _audit(ctx, head.run_url))
    if detail.state != "open" or detail.merged:
        fail("pull request is not open")
    files = ctx.tap.read_pull_request_files(detail.number)
    policy.validate_pr_files(files, head.leaf_sha, base_present=head.base_present)
    return head


def _verify_readback(ctx: Context, pr: rec.PullRequestDetail, head: str, merge: str) -> None:
    ctx.progress["merge_sha"] = merge
    _validate_pr(ctx, pr, _audit(ctx, ctx.progress["run_url"]))
    policy.require_merged_pr(pr, head, merge)
    current_main = _read_main(ctx.tap)
    if _action(ctx, current_main.formula) != "unchanged":
        fail("current tap main formula does not match the candidate")
    _, _, leaf, data = _read_commit_formula(ctx.tap, merge)
    if data is None:
        fail("squash commit is missing Formula/chameleon.rb")
    policy.require_formula_match(leaf, data, ctx.candidate)


def _open_pr(ctx: Context, run_url: str) -> rec.PullRequestDetail:
    number = ctx.tap.create_pull_request(ctx.branch, policy.pr_title(ctx.tag), _audit(ctx, run_url))
    ctx.progress["pr_number"] = str(number)
    detail = ctx.tap.read_pull_request(number)
    if detail.number != number:
        fail("created pull request number does not match the response")
    ctx.progress["head_sha"] = detail.head_sha
    return detail


def _merge_open_pr(ctx: Context, main: Main, detail: rec.PullRequestDetail) -> Outputs:
    admission = _approve_open_pr(ctx, main, detail)
    if refresh_release(ctx.req.receipt_path, ctx.source) != ctx.snapshot:
        fail("release receipt changed during publication")
    number = detail.number
    refreshed = ctx.tap.read_pull_request(number)
    if refreshed.number != number:
        fail("pull request number changed before merge")
    fresh_main = _read_main(ctx.tap)
    fresh = _approve_open_pr(ctx, fresh_main, refreshed)
    if fresh.head_sha != admission.head_sha or fresh.run_url != admission.run_url:
        fail("pull request head changed before merge")
    result = ctx.tap.merge_pull_request(number, admission.head_sha)
    merge_sha = policy.require_merge_result(result)
    readback = ctx.tap.read_pull_request(number)
    if readback.number != number:
        fail("merged pull request number does not match the response")
    _verify_readback(ctx, readback, admission.head_sha, merge_sha)
    return {"result": "merged", **ctx.progress}


def _handle_existing_pr(
    ctx: Context, main: Main, ref: RefRecord | None, summary: rec.PullRequestSummary
) -> Outputs:
    detail = ctx.tap.read_pull_request(summary.number)
    if detail.number != summary.number:
        fail("pull request detail number does not match the list entry")
    ctx.progress.update(pr_number=str(detail.number), head_sha=detail.head_sha)
    if detail.state == "open":
        return _merge_open_pr(ctx, main, detail)
    if detail.state != "closed" or not detail.merged:
        fail("closed pull request is not merged")
    if ref is not None and ref.sha != detail.head_sha:
        fail("merged pull request branch points to an unexpected commit")
    admission = _validate_head_commit(ctx, main, detail.head_sha, matches=False)
    _validate_pr(ctx, detail, _audit(ctx, admission.run_url))
    files = ctx.tap.read_pull_request_files(detail.number)
    policy.validate_pr_files(files, admission.leaf_sha, base_present=admission.base_present)
    merge_sha = detail.merge_commit_sha
    if merge_sha is None:
        fail("merged pull request has no merge commit")
    _verify_readback(ctx, detail, detail.head_sha, merge_sha)
    return {"result": "noop", **ctx.progress}


def _publish(request: PublishRequest, source: Source, tap: TapPort, progress: Progress) -> Outputs:
    ctx = _load_context(request, source, tap, progress)
    policy.validate_tap_repository(ctx.tap.read_repository())
    main = _read_main(ctx.tap)
    ref = ctx.tap.read_branch_ref(ctx.branch)
    if ref is not None:
        policy.validate_ref(ref, f"refs/heads/{ctx.branch}")
        progress["head_sha"] = ref.sha
    summaries = ctx.tap.list_pull_requests(ctx.branch)
    if len(summaries) > 1:
        fail("multiple pull requests exist for the release branch")
    if len(summaries) == 1:
        return _handle_existing_pr(ctx, main, ref, summaries[0])
    if ref is not None:
        admission = _validate_head_commit(ctx, main, ref.sha, matches=True)
        detail = _open_pr(ctx, admission.run_url)
        return _merge_open_pr(ctx, main, detail)
    if _action(ctx, main.formula) == "unchanged":
        return {"result": "noop", **ctx.progress}
    message = policy.commit_message(ctx.tag, ctx.source_sha, ctx.req.run_url)
    head_sha = ctx.tap.create_commit(main.tree.sha, main.ref_sha, ctx.candidate, message)
    progress["head_sha"] = head_sha
    ctx.tap.create_branch_ref(ctx.branch, head_sha)
    detail = _open_pr(ctx, ctx.req.run_url)
    return _merge_open_pr(ctx, main, detail)


def publish_homebrew_pr(request: PublishRequest, source: Source, tap: TapPort) -> Outputs:
    """Publish or verify one owned Homebrew formula through the fixed tap lane."""
    progress: Progress = dict.fromkeys(PROGRESS, "")
    try:
        return _publish(request, source, tap, progress)
    except (ReleaseLaneError, ReleaseVerificationError, OSError) as error:
        raise PublishFailure(str(error), {"result": "failed", **progress}) from error


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="homebrew_publish.py")
    parser.add_argument("--receipt", required=True, type=Path)
    parser.add_argument("--candidate-tap", required=True, type=Path)
    parser.add_argument("--app-slug", required=True)
    parser.add_argument("--run-url", required=True)
    parser.add_argument("--outputs", required=True, type=Path)
    return parser


def main(argv: list[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    try:
        request = PublishRequest(args.receipt, args.candidate_tap, args.app_slug, args.run_url)
        values = publish_homebrew_pr(request, SourceReleaseClient(), HomebrewTapClient())
        write_outputs(args.outputs, values)
        print(f"homebrew_publish.py: {values['result']}")
        return 0
    except PublishFailure as error:
        failed = error.values
        print(f"homebrew_publish.py: {error}", file=sys.stderr)
    except (ReleaseLaneError, ReleaseVerificationError, OSError) as error:
        print(f"homebrew_publish.py: {error}", file=sys.stderr)
        return 1
    try:
        write_outputs(args.outputs, failed)
    except (ReleaseLaneError, OSError) as output_error:
        print(f"homebrew_publish.py: {output_error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    raise SystemExit(main())
