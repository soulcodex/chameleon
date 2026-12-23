"""Typed fixed-tap repository, commit, pull request, and merge API records."""

from __future__ import annotations

from dataclasses import dataclass

from release_lane_api_records import RefRecord
from release_lane_records import (
    decode_json,
    expect_array,
    expect_bool,
    expect_int,
    expect_object,
    expect_string,
    fail,
    validate_positive_int,
    validate_sha,
)

TAP_REPOSITORY = "soulcodex/homebrew-tap"
TAP_REPOSITORY_ID = 1477787124
TAP_REPOSITORY_NODE_ID = "R_kgDOWBU99A"
TAP_DEFAULT_BRANCH = "main"
EXPECTED_APP_SLUG = "chameleon-s-automation"
EXPECTED_BOT_ID = 369084751
EXPECTED_BOT_LOGIN = "chameleon-s-automation[bot]"
EXPECTED_BOT_TYPE = "Bot"
FORMULA_PATH = "Formula/chameleon.rb"


@dataclass(frozen=True)
class TapRepository:
    repository_id: int
    full_name: str
    node_id: str
    default_branch: str


@dataclass(frozen=True)
class TapCommit:
    sha: str
    tree_sha: str
    parent_shas: tuple[str, ...]
    message: str


@dataclass(frozen=True)
class PullRequestSummary:
    number: int
    state: str


@dataclass(frozen=True)
class PullRequestDetail:
    number: int
    state: str
    merged: bool
    draft: bool
    title: str
    body: str | None
    user_id: int
    user_login: str
    user_type: str
    head_ref: str
    head_sha: str
    head_repository: str
    base_ref: str
    base_repository: str
    merge_commit_sha: str | None


@dataclass(frozen=True)
class PullRequestFile:
    filename: str
    status: str
    sha: str
    previous_filename: str | None


@dataclass(frozen=True)
class CompareResult:
    status: str


@dataclass(frozen=True)
class MergeResult:
    merged: bool
    sha: str | None
    message: str | None


def parse_tap_repository(data: bytes) -> TapRepository:
    obj = expect_object(decode_json(data, "tap repository"), "tap repository")
    return TapRepository(
        validate_positive_int(expect_int(obj, "id", "tap repository"), "tap repository ID"),
        expect_string(obj, "full_name", "tap repository"),
        expect_string(obj, "node_id", "tap repository"),
        expect_string(obj, "default_branch", "tap repository"),
    )


def _parse_ref_object(value: object, label: str) -> RefRecord:
    obj = expect_object(value, label)
    target = expect_object(obj.get("object"), f"{label}.object")
    return RefRecord(
        expect_string(obj, "ref", label),
        expect_string(target, "type", f"{label}.object"),
        validate_sha(expect_string(target, "sha", f"{label}.object"), f"{label} SHA"),
    )


def parse_matching_refs(data: bytes, expected_ref: str) -> RefRecord | None:
    items = expect_array(decode_json(data, "tap matching refs"), "tap matching refs")
    found: RefRecord | None = None
    for index, item in enumerate(items):
        ref = _parse_ref_object(item, f"tap matching refs[{index}]")
        if ref.ref != expected_ref:
            continue
        if found is not None:
            fail("tap matching refs contain a duplicate exact ref")
        found = ref
    return found


def _parse_parent_shas(items: list[object], label: str) -> tuple[str, ...]:
    parent_shas: list[str] = []
    for index, item in enumerate(items):
        parent_label = f"{label}[{index}]"
        parent = expect_object(item, parent_label)
        parent_shas.append(validate_sha(expect_string(parent, "sha", parent_label), parent_label))
    return tuple(parent_shas)


def _parse_pull_request_file(value: object, label: str) -> PullRequestFile:
    obj = expect_object(value, label)
    previous = obj.get("previous_filename")
    if previous is not None and (not isinstance(previous, str) or not previous):
        fail(f"{label}.previous_filename must be a nonempty string or null")
    return PullRequestFile(
        expect_string(obj, "filename", label),
        expect_string(obj, "status", label),
        validate_sha(expect_string(obj, "sha", label), f"{label} SHA"),
        previous,
    )


def parse_pull_request_file_items(items: list[object]) -> tuple[PullRequestFile, ...]:
    return tuple(
        _parse_pull_request_file(item, f"pull request files[{index}]")
        for index, item in enumerate(items)
    )


def parse_pull_request_list_items(items: list[object]) -> tuple[PullRequestSummary, ...]:
    result: list[PullRequestSummary] = []
    for index, item in enumerate(items):
        label = f"pull request list[{index}]"
        obj = expect_object(item, label)
        number = validate_positive_int(expect_int(obj, "number", label), "pull request number")
        state = expect_string(obj, "state", label)
        if state not in ("open", "closed"):
            fail(f"{label} state is not open or closed")
        result.append(PullRequestSummary(number, state))
    return tuple(result)


def _parse_pr_author(obj: dict[str, object], label: str) -> tuple[int, str, str]:
    user = expect_object(obj.get("user"), f"{label}.user")
    return (
        validate_positive_int(expect_int(user, "id", f"{label}.user"), "author ID"),
        expect_string(user, "login", f"{label}.user"),
        expect_string(user, "type", f"{label}.user"),
    )


def _parse_pr_side(obj: dict[str, object], key: str, label: str) -> tuple[str, str, str]:
    side = expect_object(obj.get(key), f"{label}.{key}")
    ref = expect_string(side, "ref", f"{label}.{key}")
    sha = validate_sha(expect_string(side, "sha", f"{label}.{key}"), f"{label} {key} SHA")
    repo = expect_object(side.get("repo"), f"{label}.{key}.repo")
    return ref, sha, expect_string(repo, "full_name", f"{label}.{key}.repo")


def parse_pull_request_detail(data: bytes) -> PullRequestDetail:
    label = "pull request detail"
    obj = expect_object(decode_json(data, label), label)
    number = validate_positive_int(expect_int(obj, "number", label), "pull request number")
    state = expect_string(obj, "state", label)
    if state not in ("open", "closed"):
        fail("pull request detail state is not open or closed")
    body = obj.get("body")
    if body is not None and not isinstance(body, str):
        fail("pull request detail body must be a string or null")
    merge_value = obj.get("merge_commit_sha")
    merge_sha: str | None = None
    if merge_value is not None:
        merge_sha = validate_sha(
            expect_string(obj, "merge_commit_sha", label), "pull request merge commit SHA"
        )
    head_ref, head_sha, head_repo = _parse_pr_side(obj, "head", label)
    base_ref, _, base_repo = _parse_pr_side(obj, "base", label)
    return PullRequestDetail(
        number,
        state,
        expect_bool(obj, "merged", label),
        expect_bool(obj, "draft", label),
        expect_string(obj, "title", label),
        body,
        *_parse_pr_author(obj, label),
        head_ref,
        head_sha,
        head_repo,
        base_ref,
        base_repo,
        merge_sha,
    )


def parse_compare_result(data: bytes) -> CompareResult:
    label = "compare result"
    obj = expect_object(decode_json(data, label), label)
    return CompareResult(expect_string(obj, "status", label))


def parse_merge_result(data: bytes) -> MergeResult:
    label = "merge result"
    obj = expect_object(decode_json(data, label), label)
    sha_value = obj.get("sha")
    sha = (
        None
        if sha_value is None
        else validate_sha(expect_string(obj, "sha", label), "merge result squash SHA")
    )
    message = obj.get("message")
    if message is not None and not isinstance(message, str):
        fail("merge result message must be a string or null")
    return MergeResult(expect_bool(obj, "merged", label), sha, message)


def parse_pull_request_number(data: bytes) -> int:
    label = "created pull request"
    obj = expect_object(decode_json(data, label), label)
    return validate_positive_int(expect_int(obj, "number", label), "pull request number")


def parse_commit_summary(
    data: bytes, expected_sha: str
) -> tuple[TapCommit, tuple[PullRequestFile, ...]]:
    label = "commit summary"
    obj = expect_object(decode_json(data, label), label)
    sha = validate_sha(expect_string(obj, "sha", label), f"{label} SHA")
    if sha != expected_sha:
        fail("commit summary SHA does not match the expected commit")
    commit_obj = expect_object(obj.get("commit"), f"{label}.commit")
    tree = expect_object(commit_obj.get("tree"), f"{label}.commit.tree")
    tree_sha = validate_sha(expect_string(tree, "sha", f"{label}.commit.tree"), "commit tree SHA")
    parents = expect_array(obj.get("parents"), f"{label}.parents")
    message = expect_string(commit_obj, "message", f"{label}.commit")
    if not message:
        fail("commit summary message is empty")
    files = expect_array(obj.get("files"), f"{label}.files")
    commit = TapCommit(sha, tree_sha, _parse_parent_shas(parents, "commit parents"), message)
    return commit, parse_pull_request_file_items(files)
