#!/usr/bin/env python3
"""Validate captured owned Homebrew tap pull request evidence and decisions."""

from __future__ import annotations

import argparse
import sys
from dataclasses import dataclass
from pathlib import Path

sys.dont_write_bytecode = True

import homebrew_pr as policy  # noqa: E402
import homebrew_pr_records as rec  # noqa: E402
import homebrew_tap_captures as tap  # noqa: E402
from homebrew_tap_captures import PublishContext  # noqa: E402
from release_lane_api_records import RefRecord  # noqa: E402
from release_lane_records import (  # noqa: E402
    ReleaseLaneError,
    fail,
    validate_sha,
    validate_tag,
    write_outputs,
)
from release_manifest import ReleaseVerificationError  # noqa: E402

MODES = ("preflight", "creation", "branch", "admit", "merge-response", "readback")


@dataclass(frozen=True)
class AdmitState:
    context: PublishContext
    captures: Path
    tap_main: Path
    pr_number: int
    ref: RefRecord | None
    main: policy.Main
    detail: rec.PullRequestDetail
    head: policy.Head


@dataclass(frozen=True)
class ModeRequest:
    mode: str
    tag: str
    source_sha: str
    app_slug: str
    captures: Path
    snapshot_captures: Path | None = None
    candidate_tap: Path | None = None
    tap_main: Path | None = None
    pr_number: int | None = None
    expected_head: str | None = None
    merge_sha: str | None = None
    run_url: str | None = None


def _require_path(value: Path | None, label: str) -> Path:
    if value is None:
        fail(f"{label} is required for this mode")
    return value


def _context(request: ModeRequest) -> PublishContext:
    return tap.load_context(
        request.tag,
        request.source_sha,
        request.app_slug,
        _require_path(request.snapshot_captures, "--snapshot-captures"),
        _require_path(request.candidate_tap, "--candidate-tap"),
    )


def _validate_common(request: ModeRequest) -> None:
    policy.validate_app_slug(request.app_slug)
    validate_tag(request.tag)
    validate_sha(request.source_sha, "release source SHA")


def _main_action(context: PublishContext, main: policy.Main) -> str:
    return policy.candidate_formula_action(
        context.template, context.snapshot, main.formula, context.candidate
    )


def _require_main_accepts(context: PublishContext, main: policy.Main) -> None:
    if _main_action(context, main) not in ("created", "updated"):
        fail("current tap main formula does not accept the candidate")


def _require_main_unchanged(context: PublishContext, captures: Path, tap_main: Path) -> None:
    main = tap.load_main(captures, tap_main)
    if _main_action(context, main) != "unchanged":
        fail("current tap main formula does not match the candidate")


def _require_merge_formula(context: PublishContext, captures: Path) -> None:
    if tap.load_merge_formula(captures) != context.candidate:
        fail("squash merge formula bytes do not match the candidate formula")


def _validate_head(context: PublishContext, captures: Path, head_sha: str) -> policy.Head:
    commit, files, formula = tap.load_head_commit(captures, head_sha)
    policy.sole_parent_sha(commit)
    expected_blob = policy.blob_sha(context.candidate)
    policy.validate_commit_files(files, expected_blob)
    if formula != context.candidate:
        fail("Formula/chameleon.rb bytes do not match the candidate formula")
    policy.require_ancestor_status(tap.load_compare(captures), "candidate parent")
    run_url = policy.recover_commit_run_url(commit.message, context.tag, context.source_sha)
    base_present = files[0].status == "modified"
    return policy.Head(head_sha, expected_blob, base_present, run_url)


def _preflight(request: ModeRequest) -> dict[str, str]:
    _validate_common(request)
    branch = policy.branch_name(request.tag)
    state = tap.load_preflight(request.captures, branch, request.app_slug)
    if len(state.pulls) > 1:
        fail("multiple pull requests exist for the release branch")
    if len(state.pulls) == 1:
        return {"action": "inspect", "pr_number": str(state.pulls[0].number)}
    if state.branch_ref is None:
        return {"action": "create"}
    return {"action": "branch", "head_sha": state.branch_ref.sha}


def _creation(request: ModeRequest) -> dict[str, str]:
    _validate_common(request)
    return {"pr_number": str(tap.load_creation_number(request.captures))}


def _merge_response(request: ModeRequest) -> dict[str, str]:
    _validate_common(request)
    result = tap.load_merge_response(request.captures)
    return {"merge_sha": policy.require_merge_result(result)}


def _branch(request: ModeRequest) -> dict[str, str]:
    context = _context(request)
    tap_main = _require_path(request.tap_main, "--tap-main")
    main = tap.load_main(request.captures, tap_main)
    ref = tap.load_branch_ref(request.captures, policy.branch_name(context.tag))
    if ref is None:
        fail("release branch ref is missing")
    head = _validate_head(context, request.captures, ref.sha)
    _require_main_accepts(context, main)
    return {"run_url": head.run_url, "head_sha": head.head_sha}


def _admit_open(state: AdmitState) -> dict[str, str]:
    if state.ref is None:
        fail("open pull request release branch is absent")
    if state.ref.sha != state.detail.head_sha:
        fail("open pull request head does not match its release branch")
    _require_main_accepts(state.context, state.main)
    return {
        "action": "merge",
        "pr_number": str(state.pr_number),
        "head_sha": state.detail.head_sha,
        "run_url": state.head.run_url,
    }


def _admit_closed(state: AdmitState) -> dict[str, str]:
    if not state.detail.merged:
        fail("closed pull request is not merged")
    if state.ref is not None and state.ref.sha != state.detail.head_sha:
        fail("merged pull request branch points to an unexpected commit")
    merge_sha = state.detail.merge_commit_sha
    if merge_sha is None:
        fail("merged pull request has no merge commit")
    policy.require_merged_pr(state.detail, state.detail.head_sha, merge_sha)
    _require_main_unchanged(state.context, state.captures, state.tap_main)
    _require_merge_formula(state.context, state.captures)
    return {
        "action": "noop",
        "pr_number": str(state.pr_number),
        "head_sha": state.detail.head_sha,
        "merge_sha": merge_sha,
        "run_url": state.head.run_url,
    }


def _admit(request: ModeRequest) -> dict[str, str]:
    context = _context(request)
    tap_main = _require_path(request.tap_main, "--tap-main")
    pr_number = tap.require_positive_number(request.pr_number, "pull request number")
    branch = policy.branch_name(context.tag)
    detail = tap.load_pr_detail(request.captures)
    if detail.number != pr_number:
        fail("pull request detail number does not match the selected pull request")
    ref = tap.load_branch_ref(request.captures, branch)
    main = tap.load_main(request.captures, tap_main)
    head = _validate_head(context, request.captures, detail.head_sha)
    expected_body = policy.audit_body(context.tag, context.source_sha, head.run_url)
    policy.validate_pr_identity(
        detail, branch, policy.pr_title(context.tag), expected_body, context.app_slug
    )
    files = tap.load_pr_files(request.captures)
    policy.validate_pr_files(files, head.leaf_sha, base_present=head.base_present)
    state = AdmitState(context, request.captures, tap_main, pr_number, ref, main, detail, head)
    if detail.state == "open":
        return _admit_open(state)
    return _admit_closed(state)


def _readback(request: ModeRequest) -> dict[str, str]:
    context = _context(request)
    tap_main = _require_path(request.tap_main, "--tap-main")
    pr_number = tap.require_positive_number(request.pr_number, "pull request number")
    expected_head = validate_sha(tap.require_text(request.expected_head, "expected head"), "head")
    merge_sha = validate_sha(tap.require_text(request.merge_sha, "merge SHA"), "merge SHA")
    run_url = policy.validate_run_url(tap.require_text(request.run_url, "run URL"))
    branch = policy.branch_name(context.tag)
    detail = tap.load_pr_detail(request.captures)
    if detail.number != pr_number:
        fail("merged pull request number does not match the selected pull request")
    expected_body = policy.audit_body(context.tag, context.source_sha, run_url)
    policy.validate_pr_identity(
        detail, branch, policy.pr_title(context.tag), expected_body, context.app_slug
    )
    policy.require_merged_pr(detail, expected_head, merge_sha)
    _require_main_unchanged(context, request.captures, tap_main)
    _require_merge_formula(context, request.captures)
    return {
        "result": "merged",
        "pr_number": str(pr_number),
        "head_sha": expected_head,
        "merge_sha": merge_sha,
        "run_url": run_url,
        "tag": context.tag,
        "source_sha": context.source_sha,
        "branch": branch,
    }


def _dispatch(request: ModeRequest) -> dict[str, str]:
    handlers = {
        "preflight": _preflight,
        "creation": _creation,
        "merge-response": _merge_response,
        "branch": _branch,
        "admit": _admit,
        "readback": _readback,
    }
    return handlers[request.mode](request)


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="homebrew_publish.py", description=__doc__)
    parser.add_argument("--mode", required=True, choices=MODES)
    parser.add_argument("--tag", required=True)
    parser.add_argument("--sha", required=True)
    parser.add_argument("--app-slug", required=True)
    parser.add_argument("--captures", required=True, type=Path)
    parser.add_argument("--snapshot-captures", default=None, type=Path)
    parser.add_argument("--candidate-tap", default=None, type=Path)
    parser.add_argument("--tap-main", default=None, type=Path)
    parser.add_argument("--pr-number", default=None, type=int)
    parser.add_argument("--expected-head", default=None)
    parser.add_argument("--merge-sha", default=None)
    parser.add_argument("--run-url", default=None)
    parser.add_argument("--outputs", required=True, type=Path)
    return parser


def main(argv: list[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    request = ModeRequest(
        args.mode,
        args.tag,
        args.sha,
        args.app_slug,
        args.captures,
        args.snapshot_captures,
        args.candidate_tap,
        args.tap_main,
        args.pr_number,
        args.expected_head,
        args.merge_sha,
        args.run_url,
    )
    try:
        values = _dispatch(request)
        write_outputs(args.outputs, values)
    except (ReleaseLaneError, ReleaseVerificationError, OSError) as error:
        print(f"homebrew_publish.py: {error}", file=sys.stderr)
        return 1
    print(f"homebrew_publish.py: {args.mode} verified")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
