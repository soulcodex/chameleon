"""Typed fixed-tap repository, Git-data, pull request, and merge API records."""

from __future__ import annotations

import base64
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
FORMULA_DIR = "Formula"
REGULAR_BLOB_MODE = "100644"
TREE_MODE = "040000"
MODES = {"100644": "blob", "100755": "blob", "120000": "blob", "040000": "tree", "160000": "commit"}


@dataclass(frozen=True)
class TapRepository:
    repository_id: int
    full_name: str
    node_id: str
    default_branch: str


@dataclass(frozen=True)
class GitTreeEntry:
    path: str
    mode: str
    object_type: str
    sha: str


@dataclass(frozen=True)
class TapTree:
    sha: str
    truncated: bool
    entries: tuple[GitTreeEntry, ...]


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


def _validate_tree_path(path: str, label: str) -> None:
    if not path or "\\" in path or any(not character.isprintable() for character in path):
        fail(f"{label}.path is not a canonical relative path")
    if any(part in ("", ".", "..") for part in path.split("/")):
        fail(f"{label}.path is not a canonical relative path")


def parse_tree(data: bytes, expected_sha: str) -> TapTree:
    obj = expect_object(decode_json(data, "tap tree"), "tap tree")
    sha = validate_sha(expect_string(obj, "sha", "tap tree"), "tap tree SHA")
    if sha != expected_sha:
        fail("tap tree SHA does not match the requested tree")
    items = expect_array(obj.get("tree"), "tap tree entries")
    entries: list[GitTreeEntry] = []
    seen: set[str] = set()
    for index, item in enumerate(items):
        label = f"tap tree entry[{index}]"
        entry = expect_object(item, label)
        path = expect_string(entry, "path", label)
        _validate_tree_path(path, label)
        mode = expect_string(entry, "mode", label)
        object_type = expect_string(entry, "type", label)
        if MODES.get(mode) != object_type:
            fail(f"{label} has an unsupported mode or type")
        entry_sha = validate_sha(expect_string(entry, "sha", label), f"{label} SHA")
        if path in seen:
            fail(f"tap tree contains a duplicate path: {path}")
        seen.add(path)
        entries.append(GitTreeEntry(path, mode, object_type, entry_sha))
    return TapTree(sha, expect_bool(obj, "truncated", "tap tree"), tuple(entries))


def parse_commit(data: bytes, expected_sha: str) -> TapCommit:
    obj = expect_object(decode_json(data, "tap commit"), "tap commit")
    sha = validate_sha(expect_string(obj, "sha", "tap commit"), "tap commit SHA")
    if sha != expected_sha:
        fail("tap commit SHA does not match the requested commit")
    tree = expect_object(obj.get("tree"), "tap commit.tree")
    tree_sha = validate_sha(expect_string(tree, "sha", "tap commit.tree"), "commit tree SHA")
    items = expect_array(obj.get("parents"), "tap commit parents")
    parent_shas: list[str] = []
    for index, item in enumerate(items):
        label = f"tap commit parents[{index}]"
        parent = expect_object(item, label)
        parent_shas.append(validate_sha(expect_string(parent, "sha", label), f"{label} SHA"))
    message = expect_string(obj, "message", "tap commit")
    if not message:
        fail("tap commit message is empty")
    return TapCommit(sha, tree_sha, tuple(parent_shas), message)


def parse_blob(data: bytes, expected_sha: str) -> bytes:
    obj = expect_object(decode_json(data, "tap blob"), "tap blob")
    sha = validate_sha(expect_string(obj, "sha", "tap blob"), "tap blob SHA")
    if sha != expected_sha:
        fail("tap blob SHA does not match the requested blob")
    if expect_string(obj, "encoding", "tap blob") != "base64":
        fail("tap blob encoding must be base64")
    content = expect_string(obj, "content", "tap blob")
    size = expect_int(obj, "size", "tap blob")
    if size < 0 or not content.isascii() or "\r" in content:
        fail("tap blob content or size is not canonical")
    compact = content.replace("\n", "")
    try:
        decoded = base64.b64decode(compact, validate=True)
    except ValueError:
        fail("tap blob content is not canonical base64")
    if len(decoded) != size or base64.b64encode(decoded).decode("ascii") != compact:
        fail("tap blob content does not match canonical base64 size")
    return decoded


def parse_pull_request_list(data: bytes) -> tuple[PullRequestSummary, ...]:
    items = expect_array(decode_json(data, "pull request list"), "pull request list")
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


def parse_pull_request_files(data: bytes) -> tuple[PullRequestFile, ...]:
    items = expect_array(decode_json(data, "pull request files"), "pull request files")
    result: list[PullRequestFile] = []
    for index, item in enumerate(items):
        label = f"pull request files[{index}]"
        obj = expect_object(item, label)
        previous = obj.get("previous_filename")
        if previous is not None and (not isinstance(previous, str) or not previous):
            fail(f"{label}.previous_filename must be a nonempty string or null")
        filename = expect_string(obj, "filename", label)
        status = expect_string(obj, "status", label)
        sha = validate_sha(expect_string(obj, "sha", label), f"{label} SHA")
        result.append(PullRequestFile(filename, status, sha, previous))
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
