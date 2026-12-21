"""Trusted tree, manifest, changelog, and installer metadata predicate."""

from __future__ import annotations

import re
from typing import cast

from release_policy_github import GitHubAPI
from release_policy_json import try_decode_json
from release_policy_types import (
    CHANGELOG_PATH,
    DATA_MODE,
    INSTALLER_PATH,
    MANIFEST_PATH,
    REGULAR_MODES,
    PullFile,
    TreeEntry,
    canonical_version,
    fail,
)

INSTALLER_MARKER = b"# x-release-please-version"
INSTALLER_LINE_PATTERN = re.compile(
    rb'DEFAULT_VERSION="(v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*))" '
    rb"# x-release-please-version"
)
MANIFEST_KEYS = frozenset({"."})


def _manifest_map(data: bytes) -> dict[str, str] | None:
    decoded = try_decode_json(data)
    if not isinstance(decoded, dict):
        return None
    raw = cast("dict[object, object]", decoded)
    values: dict[str, str] = {}
    for key, value in raw.items():
        if not isinstance(key, str) or not isinstance(value, str):
            return None
        values[key] = value
    return values


def _base_manifest_version(data: bytes) -> tuple[bool, str | None]:
    values = _manifest_map(data)
    if values is None:
        return False, None
    if not values:
        return True, None
    if frozenset(values) != MANIFEST_KEYS:
        return False, None
    version = values["."]
    if canonical_version(version) is None:
        return False, None
    return True, version


def _head_manifest_version(data: bytes) -> str | None:
    values = _manifest_map(data)
    if values is None or frozenset(values) != MANIFEST_KEYS:
        return None
    version = values["."]
    if canonical_version(version) is None:
        return None
    return version


def _marked_installer_line(data: bytes) -> tuple[bytes, bytes] | None:
    if data.count(INSTALLER_MARKER) != 1:
        return None
    marked_line: bytes | None = None
    for line in data.split(b"\n"):
        if INSTALLER_MARKER in line:
            marked_line = line
            break
    if marked_line is None:
        return None
    match = INSTALLER_LINE_PATTERN.fullmatch(marked_line)
    if match is None:
        return None
    literal = match.group(1)
    if canonical_version(literal[1:].decode("ascii")) is None:
        return None
    return marked_line, literal


def _installer_matches(base: bytes, head: bytes, head_version: str) -> bool:
    base_info = _marked_installer_line(base)
    head_info = _marked_installer_line(head)
    if base_info is None or head_info is None:
        return False
    base_line = base_info[0]
    head_literal = head_info[1]
    if head_literal != f"v{head_version}".encode("ascii"):
        return False
    if head == base:
        return True
    expected_line = b'DEFAULT_VERSION="' + head_literal + b'" # x-release-please-version'
    return head == base.replace(base_line, expected_line, 1)


def allowed_file_records(files: list[PullFile]) -> bool:
    has_manifest = False
    for item in files:
        if item.previous_filename is not None:
            return False
        if item.filename == MANIFEST_PATH and item.status == "modified":
            has_manifest = True
        elif item.filename == CHANGELOG_PATH and item.status in {"added", "modified"}:
            continue
        elif item.filename == INSTALLER_PATH and item.status == "modified":
            continue
        else:
            return False
    return has_manifest


def _tree_map(api: GitHubAPI, commit_sha: str) -> dict[str, TreeEntry]:
    return {entry.path: entry for entry in api.get_commit_tree(commit_sha).entries}


def _tree_changed_paths(base_map: dict[str, TreeEntry], head_map: dict[str, TreeEntry]) -> set[str]:
    changed: set[str] = set()
    for path in base_map.keys() | head_map.keys():
        base = base_map.get(path)
        head = head_map.get(path)
        if (base is None or base.kind == "tree") and (head is None or head.kind == "tree"):
            continue
        if base != head:
            changed.add(path)
    return changed


def _verify_file_entry(
    item: PullFile,
    base_map: dict[str, TreeEntry],
    head_map: dict[str, TreeEntry],
) -> None:
    base = base_map.get(item.filename)
    head = head_map.get(item.filename)
    if item.status == "added":
        if base is not None or head is None:
            fail("added pull file disagrees with base and head commit trees")
    elif base is None or head is None or base == head:
        fail("modified pull file disagrees with base and head commit trees")
    if head is None or head.sha != item.sha:
        fail("pull file SHA disagrees with head commit tree")


def _data_entry(entry: TreeEntry | None) -> TreeEntry | None:
    if entry is None or entry.kind != "blob" or entry.mode != DATA_MODE:
        return None
    return entry


def _installer_entry(entry: TreeEntry | None) -> TreeEntry | None:
    if entry is None or entry.kind != "blob" or entry.mode not in REGULAR_MODES:
        return None
    return entry


def _read_admitted_blob(api: GitHubAPI, entry: TreeEntry) -> bytes:
    data = api.get_blob(entry.sha)
    if entry.size is not None and len(data) != entry.size:
        fail("admitted blob size disagrees with commit tree")
    return data


def _manifest_version(
    api: GitHubAPI,
    base_map: dict[str, TreeEntry],
    head_map: dict[str, TreeEntry],
) -> str | None:
    base_entry = _data_entry(base_map.get(MANIFEST_PATH))
    head_entry = _data_entry(head_map.get(MANIFEST_PATH))
    if base_entry is None or head_entry is None:
        return None
    base_bytes = _read_admitted_blob(api, base_entry)
    head_bytes = _read_admitted_blob(api, head_entry)
    if base_bytes == head_bytes:
        return None
    base_valid, base_version = _base_manifest_version(base_bytes)
    head_version = _head_manifest_version(head_bytes)
    if not base_valid or head_version is None:
        return None
    if base_version is not None:
        base_tuple = canonical_version(base_version)
        head_tuple = canonical_version(head_version)
        if base_tuple is None or head_tuple is None or head_tuple <= base_tuple:
            return None
    return head_version


def _changelog_ok(
    api: GitHubAPI,
    changed: dict[str, PullFile],
    base_map: dict[str, TreeEntry],
    head_map: dict[str, TreeEntry],
) -> bool:
    item = changed.get(CHANGELOG_PATH)
    if item is None:
        return True
    head_entry = _data_entry(head_map.get(CHANGELOG_PATH))
    if head_entry is None:
        return False
    if item.status == "added":
        _read_admitted_blob(api, head_entry)
        return True
    base_entry = _data_entry(base_map.get(CHANGELOG_PATH))
    if base_entry is None:
        return False
    _read_admitted_blob(api, base_entry)
    _read_admitted_blob(api, head_entry)
    return True


def _installer_ok(
    api: GitHubAPI,
    base_map: dict[str, TreeEntry],
    head_map: dict[str, TreeEntry],
    head_version: str,
) -> bool:
    base_entry = _installer_entry(base_map.get(INSTALLER_PATH))
    head_entry = _installer_entry(head_map.get(INSTALLER_PATH))
    if base_entry is None or head_entry is None or base_entry.mode != head_entry.mode:
        return False
    base_bytes = _read_admitted_blob(api, base_entry)
    head_bytes = _read_admitted_blob(api, head_entry)
    return _installer_matches(base_bytes, head_bytes, head_version)


def evaluate_metadata_changes(
    api: GitHubAPI,
    base_sha: str,
    head_sha: str,
    files: list[PullFile],
) -> bool:
    if not allowed_file_records(files):
        return False
    changed = {item.filename: item for item in files}
    base_map = _tree_map(api, base_sha)
    head_map = _tree_map(api, head_sha)
    if _tree_changed_paths(base_map, head_map) != set(changed):
        fail("pull file list does not match base and head commit trees")
    for item in files:
        _verify_file_entry(item, base_map, head_map)
    head_version = _manifest_version(api, base_map, head_map)
    if head_version is None:
        return False
    if not _changelog_ok(api, changed, base_map, head_map):
        return False
    return _installer_ok(api, base_map, head_map, head_version)
