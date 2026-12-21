"""Deterministic Homebrew tap formula, branch, PR, and merge policy."""

from __future__ import annotations

import re
from dataclasses import dataclass

import homebrew_formula
import homebrew_pr_records as rec
from homebrew_release_state import ReleaseSnapshot
from release_lane_api_records import RefRecord
from release_lane_records import (
    fail,
    validate_positive_int,
    validate_sha,
    validate_tag,
)
from release_manifest import expected_archives, resolve_release_version

RUN_URL_PATTERN = re.compile(r"^https://github\.com/soulcodex/chameleon/actions/runs/[1-9][0-9]*$")
AUDIT_LINE_COUNT = 3


@dataclass(frozen=True)
class Main:
    ref_sha: str
    tree: rec.TapTree
    leaf: rec.GitTreeEntry | None
    formula: bytes | None


@dataclass(frozen=True)
class Head:
    head_sha: str
    leaf_sha: str
    base_present: bool
    run_url: str


def branch_name(tag: str) -> str:
    validate_tag(tag)
    return f"chameleon-release-{tag}"


def pr_title(tag: str) -> str:
    return f"chameleon {resolve_release_version(tag)}"


def validate_run_url(run_url: str) -> str:
    if RUN_URL_PATTERN.fullmatch(run_url) is None:
        fail("run URL must be a canonical Chameleon Actions run URL")
    return run_url


def validate_app_slug(app_slug: str) -> None:
    if app_slug != rec.EXPECTED_APP_SLUG:
        fail("minted App slug does not match the fixed Homebrew App identity")


def audit_body(tag: str, source_sha: str, run_url: str) -> str:
    validate_tag(tag)
    validate_sha(source_sha, "release source SHA")
    validate_run_url(run_url)
    return f"Release: {tag}\nSource: {source_sha}\nRun: {run_url}"


def commit_message(tag: str, source_sha: str, run_url: str) -> str:
    return f"{pr_title(tag)}\n\n{audit_body(tag, source_sha, run_url)}"


def parse_audit_body(body: str | None, tag: str, source_sha: str) -> str:
    if not isinstance(body, str):
        fail("release audit body must be text")
    text = body[:-1] if body.endswith("\n") else body
    lines = text.split("\n")
    if len(lines) != AUDIT_LINE_COUNT:
        fail("release audit body must contain Release, Source, and Run lines")
    if lines[0] != f"Release: {tag}" or lines[1] != f"Source: {source_sha}":
        fail("release audit body does not match the release tag and source")
    if not lines[2].startswith("Run: "):
        fail("release audit body is missing the Run line")
    return validate_run_url(lines[2].removeprefix("Run: "))


def recover_commit_run_url(message: str, tag: str, source_sha: str) -> str:
    text = message[:-1] if message.endswith("\n") else message
    title_line, separator, body = text.partition("\n\n")
    if title_line != pr_title(tag) or separator != "\n\n":
        fail("candidate commit message is not the canonical release audit message")
    run_url = parse_audit_body(body, tag, source_sha)
    if body != audit_body(tag, source_sha, run_url):
        fail("candidate commit message is not the canonical release audit message")
    return run_url


def archive_hex_digests(snapshot: ReleaseSnapshot) -> dict[str, str]:
    assets = {asset.name: asset.digest for asset in snapshot.assets}
    digests: dict[str, str] = {}
    for name in expected_archives(snapshot.release.version):
        digest = assets.get(name)
        if digest is None or not digest.startswith("sha256:"):
            fail(f"release receipt has no canonical archive digest: {name}")
        digests[name] = digest.removeprefix("sha256:")
    return digests


def expected_candidate_formula(template: str, snapshot: ReleaseSnapshot) -> bytes:
    rendered = homebrew_formula.render_formula(
        template, snapshot.release.tag, archive_hex_digests(snapshot)
    )
    return rendered.encode("utf-8")


def candidate_formula_action(
    template: str,
    snapshot: ReleaseSnapshot,
    current_main_bytes: bytes | None,
    candidate_bytes: bytes,
) -> str:
    action, rendered = homebrew_formula.decide_formula_action(
        template, current_main_bytes, snapshot.release.tag, archive_hex_digests(snapshot)
    )
    if rendered != candidate_bytes:
        fail("candidate formula bytes do not match the retained release receipt")
    return action


def validate_tap_repository(repository: rec.TapRepository) -> None:
    if (
        repository.repository_id != rec.TAP_REPOSITORY_ID
        or repository.full_name != rec.TAP_REPOSITORY
        or repository.node_id != rec.TAP_REPOSITORY_NODE_ID
        or repository.default_branch != rec.TAP_DEFAULT_BRANCH
    ):
        fail("tap repository identity does not match the fixed Homebrew tap")


def validate_ref(ref: RefRecord, expected_ref: str) -> None:
    if ref.ref != expected_ref or ref.object_type != "commit":
        fail(f"tap ref must be a commit ref: {expected_ref}")
    validate_sha(ref.sha, "tap ref SHA")


def _tree_map(tree: rec.TapTree) -> dict[str, rec.GitTreeEntry]:
    validate_sha(tree.sha, "tap tree SHA")
    if tree.truncated:
        fail("tap tree is truncated")
    entries: dict[str, rec.GitTreeEntry] = {}
    for entry in tree.entries:
        if entry.path in entries:
            fail(f"tap tree contains a duplicate path: {entry.path}")
        if rec.MODES.get(entry.mode) != entry.object_type:
            fail(f"tap tree entry has an unsupported mode or type: {entry.path}")
        entries[entry.path] = entry
    return entries


def _validate_formula_entry(entry: rec.GitTreeEntry, label: str) -> None:
    if entry.mode != rec.REGULAR_BLOB_MODE or entry.object_type != "blob":
        fail(f"{label} Formula/chameleon.rb must be a regular 100644 blob")


def formula_leaf(tree: rec.TapTree) -> rec.GitTreeEntry | None:
    entry = _tree_map(tree).get(rec.FORMULA_PATH)
    if entry is not None:
        _validate_formula_entry(entry, "tap tree")
    return entry


def require_single_formula_change(
    base_tree: rec.TapTree, head_tree: rec.TapTree
) -> tuple[rec.GitTreeEntry, rec.GitTreeEntry | None]:
    base = _tree_map(base_tree)
    head = _tree_map(head_tree)
    head_leaf = head.get(rec.FORMULA_PATH)
    if head_leaf is None:
        fail("head tree is missing Formula/chameleon.rb")
    _validate_formula_entry(head_leaf, "head tree")
    base_leaf = base.get(rec.FORMULA_PATH)
    if base_leaf is not None:
        _validate_formula_entry(base_leaf, "base tree")
    head_dir = head.get(rec.FORMULA_DIR)
    if head_dir is None or head_dir.mode != rec.TREE_MODE or head_dir.object_type != "tree":
        fail("head tree is missing the Formula tree entry")
    base_dir = base.get(rec.FORMULA_DIR)
    if base_dir is not None and (base_dir.mode != rec.TREE_MODE or base_dir.object_type != "tree"):
        fail("base tree Formula entry is not a tree")
    for path in sorted((set(base) | set(head)) - {rec.FORMULA_PATH, rec.FORMULA_DIR}):
        if base.get(path) != head.get(path):
            fail(f"tree change includes an unexpected path: {path}")
    if base_leaf == head_leaf:
        fail("candidate tree does not change Formula/chameleon.rb")
    return head_leaf, base_leaf


def require_formula_match(
    leaf: rec.GitTreeEntry | None, actual_bytes: bytes, expected_bytes: bytes
) -> None:
    if leaf is None:
        fail("tree is missing Formula/chameleon.rb")
    _validate_formula_entry(leaf, "formula")
    if actual_bytes != expected_bytes:
        fail("Formula/chameleon.rb bytes do not match the candidate formula")


def require_formula_unchanged(
    parent_leaf: rec.GitTreeEntry | None,
    current_leaf: rec.GitTreeEntry | None,
    parent_bytes: bytes | None,
    current_bytes: bytes | None,
) -> None:
    if parent_leaf is not None:
        _validate_formula_entry(parent_leaf, "parent tree")
    if current_leaf is not None:
        _validate_formula_entry(current_leaf, "current tap tree")
    if (parent_leaf is None) != (current_leaf is None):
        fail("parent Formula/chameleon.rb presence does not match current tap main")
    if parent_bytes != current_bytes:
        fail("parent Formula/chameleon.rb does not match current tap main")


def sole_parent_sha(commit: rec.TapCommit) -> str:
    if len(commit.parent_shas) != 1:
        fail("candidate commit must have exactly one parent")
    return validate_sha(commit.parent_shas[0], "candidate parent SHA")


def require_ancestor_status(compare: rec.CompareResult, label: str) -> None:
    if compare.status not in ("ahead", "identical"):
        fail(f"{label} is not in current tap main history")


def validate_pr_identity(
    detail: rec.PullRequestDetail,
    branch: str,
    title: str,
    expected_body: str,
    app_slug: str,
) -> None:
    validate_app_slug(app_slug)
    validate_positive_int(detail.number, "pull request number")
    if detail.state not in ("open", "closed"):
        fail("pull request state is not open or closed")
    if detail.state == "open" and detail.merged:
        fail("open pull request exposes a merged state")
    if (
        detail.user_id != rec.EXPECTED_BOT_ID
        or detail.user_login != rec.EXPECTED_BOT_LOGIN
        or detail.user_type != rec.EXPECTED_BOT_TYPE
    ):
        fail("pull request author does not match the fixed Homebrew App bot identity")
    if detail.head_repository != rec.TAP_REPOSITORY or detail.base_repository != rec.TAP_REPOSITORY:
        fail("pull request head or base repository does not match the fixed tap")
    if detail.head_ref != branch or detail.base_ref != rec.TAP_DEFAULT_BRANCH:
        fail("pull request head or base branch does not match the release lane")
    if detail.title != title:
        fail("pull request title does not match the canonical release title")
    if detail.body != expected_body:
        fail("pull request body does not match the original release audit receipt")
    if detail.draft:
        fail("pull request must not be a draft")


def validate_pr_files(
    files: tuple[rec.PullRequestFile, ...], leaf_sha: str, *, base_present: bool
) -> None:
    if len(files) != 1:
        fail("pull request must change exactly one file")
    file = files[0]
    expected_status = "modified" if base_present else "added"
    if (
        file.filename != rec.FORMULA_PATH
        or file.status != expected_status
        or file.previous_filename is not None
    ):
        fail("pull request must add or modify only Formula/chameleon.rb")
    if validate_sha(file.sha, "pull request file SHA") != leaf_sha:
        fail("pull request file SHA does not match the immutable head formula blob")


def require_merged_pr(detail: rec.PullRequestDetail, admitted_head: str, merge_sha: str) -> None:
    if detail.state != "closed" or not detail.merged:
        fail("pull request is not closed and merged")
    if detail.head_sha != admitted_head or detail.merge_commit_sha != merge_sha:
        fail("merged pull request does not match admitted head and squash commit")


def require_merge_result(result: rec.MergeResult) -> str:
    if not result.merged or result.sha is None:
        fail(f"pull request squash merge was not accepted: {result.message!r}")
    return validate_sha(result.sha, "merge response squash SHA")
