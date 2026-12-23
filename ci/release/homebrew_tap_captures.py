"""Pure loaders for captured Homebrew tap and published-release evidence."""

from __future__ import annotations

import stat
from dataclasses import dataclass
from pathlib import Path

import homebrew_pr as policy
import homebrew_pr_records as rec
import homebrew_release
from homebrew_release_state import ReleaseSnapshot
from release_lane_api_records import RefRecord, parse_ref
from release_lane_artifacts import require_real_dir, require_regular
from release_lane_captures import (
    MAX_PAGES,
    PAGE_SIZE,
    flatten_pages,
    read_capture_file,
)
from release_lane_records import (
    fail,
    validate_positive_int,
    validate_sha,
    validate_tag,
)

TEMPLATE_PATH = Path(__file__).with_name("homebrew_formula.rb.tmpl")
CANDIDATE_MODE = 0o644
BRANCH_REFS_CAPTURE = "branch-refs.json"
COMPARE_CAPTURE = "compare-parent-main.json"
CREATE_CAPTURE = "create.json"
FORMULA_CAPTURE = "formula-chameleon.rb"
HEAD_COMMIT_CAPTURE = "head-commit.json"
MAIN_REF_CAPTURE = "main-ref.json"
MAIN_SHA_CAPTURE = "main-sha.txt"
MERGE_CAPTURE = "merge.json"
MERGE_FORMULA_CAPTURE = "merge-formula-chameleon.rb"
PR_CAPTURE = "pr.json"
PR_FILES_CAPTURE = "pr-files.json"
PULLS_CAPTURE = "pulls.json"
TAP_REPOSITORY_CAPTURE = "tap-repository.json"
MAIN_REF = f"refs/heads/{rec.TAP_DEFAULT_BRANCH}"


@dataclass(frozen=True)
class PublishContext:
    tag: str
    source_sha: str
    app_slug: str
    snapshot: ReleaseSnapshot
    template: str
    candidate: bytes


@dataclass(frozen=True)
class PreflightState:
    branch_ref: RefRecord | None
    pulls: tuple[rec.PullRequestSummary, ...]


def read_capture(captures: Path, name: str) -> bytes:
    return read_capture_file(captures / name, name)


def _read_formula_file(root: Path, label: str) -> bytes | None:
    require_real_dir(root, label)
    formula_dir = root / "Formula"
    if formula_dir.is_symlink():
        fail(f"{label} Formula directory is a symlink")
    if not formula_dir.exists():
        return None
    if not formula_dir.is_dir():
        fail(f"{label} Formula directory is not a real directory")
    path = root / rec.FORMULA_PATH
    if path.is_symlink():
        fail(f"{label} formula is a symlink")
    if not path.exists():
        return None
    if not path.is_file():
        fail(f"{label} formula is not a regular file")
    try:
        return path.read_bytes()
    except OSError as error:
        fail(f"cannot read {label} formula: {error}")


def _load_template() -> str:
    try:
        return TEMPLATE_PATH.read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError) as error:
        fail(f"cannot read canonical formula template: {error}")


def _load_candidate(candidate_tap: Path, expected: bytes) -> bytes:
    require_real_dir(candidate_tap, "candidate tap")
    require_real_dir(candidate_tap / "Formula", "candidate Formula directory")
    path = candidate_tap / rec.FORMULA_PATH
    require_regular(path, "candidate formula")
    if stat.S_IMODE(path.lstat().st_mode) != CANDIDATE_MODE:
        fail("candidate formula mode must be 0644")
    try:
        candidate = path.read_bytes()
    except OSError as error:
        fail(f"cannot read candidate formula: {error}")
    if candidate != expected:
        fail("candidate formula bytes do not match the retained release receipt")
    return candidate


def load_context(
    tag: str,
    source_sha: str,
    app_slug: str,
    snapshot_captures: Path,
    candidate_tap: Path,
) -> PublishContext:
    policy.validate_app_slug(app_slug)
    validate_tag(tag)
    validate_sha(source_sha, "release source SHA")
    snapshot = homebrew_release.load_snapshot(snapshot_captures, tag)
    if snapshot.release.source_sha != source_sha:
        fail("published release source does not match the selected source")
    template = _load_template()
    expected = policy.expected_candidate_formula(template, snapshot)
    candidate = _load_candidate(candidate_tap, expected)
    return PublishContext(tag, source_sha, app_slug, snapshot, template, candidate)


def _parse_main_ref(data: bytes) -> RefRecord:
    ref = parse_ref(data, MAIN_REF)
    policy.validate_ref(ref, MAIN_REF)
    return ref


def load_main(captures: Path, tap_main: Path) -> policy.Main:
    parsed_ref = _parse_main_ref(read_capture(captures, MAIN_REF_CAPTURE))
    try:
        text = read_capture(captures, MAIN_SHA_CAPTURE).decode("ascii")
    except UnicodeDecodeError as error:
        fail(f"captured tap main SHA is not ASCII: {error}")
    main_sha = validate_sha(text.strip(), "tap main SHA")
    if main_sha != parsed_ref.sha:
        fail("captured tap main SHA does not match the main ref")
    formula = _read_formula_file(tap_main, "tap main")
    return policy.Main(formula)


def load_branch_ref(captures: Path, branch: str) -> RefRecord | None:
    expected_ref = f"refs/heads/{branch}"
    ref = rec.parse_matching_refs(read_capture(captures, BRANCH_REFS_CAPTURE), expected_ref)
    if ref is not None:
        policy.validate_ref(ref, expected_ref)
    return ref


def load_preflight(captures: Path, branch: str, app_slug: str) -> PreflightState:
    policy.validate_app_slug(app_slug)
    repository = rec.parse_tap_repository(read_capture(captures, TAP_REPOSITORY_CAPTURE))
    policy.validate_tap_repository(repository)
    _parse_main_ref(read_capture(captures, MAIN_REF_CAPTURE))
    branch_ref = load_branch_ref(captures, branch)
    items = flatten_pages(
        read_capture(captures, PULLS_CAPTURE),
        "pull request list",
        max_pages=MAX_PAGES,
        page_size=PAGE_SIZE,
    )
    return PreflightState(branch_ref, rec.parse_pull_request_list_items(items))


def load_pr_detail(captures: Path) -> rec.PullRequestDetail:
    return rec.parse_pull_request_detail(read_capture(captures, PR_CAPTURE))


def load_pr_files(captures: Path) -> tuple[rec.PullRequestFile, ...]:
    items = flatten_pages(
        read_capture(captures, PR_FILES_CAPTURE),
        "pull request files",
        max_pages=MAX_PAGES,
        page_size=PAGE_SIZE,
    )
    return rec.parse_pull_request_file_items(items)


def load_head_commit(
    captures: Path, head_sha: str
) -> tuple[rec.TapCommit, tuple[rec.PullRequestFile, ...], bytes]:
    commit, files = rec.parse_commit_summary(read_capture(captures, HEAD_COMMIT_CAPTURE), head_sha)
    formula = read_capture(captures, FORMULA_CAPTURE)
    return commit, files, formula


def load_compare(captures: Path) -> rec.CompareResult:
    return rec.parse_compare_result(read_capture(captures, COMPARE_CAPTURE))


def load_merge_response(captures: Path) -> rec.MergeResult:
    return rec.parse_merge_result(read_capture(captures, MERGE_CAPTURE))


def load_creation_number(captures: Path) -> int:
    return rec.parse_pull_request_number(read_capture(captures, CREATE_CAPTURE))


def load_merge_formula(captures: Path) -> bytes:
    return read_capture(captures, MERGE_FORMULA_CAPTURE)


def require_positive_number(value: int | None, label: str) -> int:
    if value is None:
        fail(f"{label} is required")
    return validate_positive_int(value, label)


def require_text(value: str | None, label: str) -> str:
    if value is None or not value:
        fail(f"{label} is required")
    return value
