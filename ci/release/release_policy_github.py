"""Bounded read-only GitHub API acquisition for trusted policy inputs."""

from __future__ import annotations

import base64
import binascii
from collections.abc import Mapping

from release_policy_http import (
    HttpRequest,
    HttpResponse,
    HttpTransport,
    UrllibTransport,
    validate_link_header,
)
from release_policy_json import (
    decode_json,
    expect_array,
    expect_bool,
    expect_int,
    expect_object,
    expect_string,
)
from release_policy_records import parse_pull_file, parse_pull_state
from release_policy_types import (
    API_BASE_URL,
    API_VERSION,
    EXPECTED_REPOSITORY,
    HTTP_STATUS_OK,
    MAX_BLOB_BYTES,
    MAX_PAGES,
    MAX_PULL_FILES,
    MAX_TREE_ENTRIES,
    PER_PAGE,
    PullFile,
    PullState,
    TreeEntry,
    TreeSnapshot,
    fail,
    validate_commit_sha,
)


def _header_value(headers: Mapping[str, str], name: str) -> str | None:
    target = name.lower()
    for key, value in headers.items():
        if key.lower() == target:
            return value
    return None


def _parse_tree_entry(value: object, label: str) -> TreeEntry:
    obj = expect_object(value, label)
    path = expect_string(obj, "path", label)
    if not path:
        fail(f"{label}.path must not be empty")
    sha = validate_commit_sha(expect_string(obj, "sha", label), f"{label}.sha")
    size: int | None = None
    raw_size = obj.get("size")
    if raw_size is not None:
        size = expect_int(obj, "size", label)
        if size < 0 or size > MAX_BLOB_BYTES:
            fail(f"{label}.size is outside bounds")
    return TreeEntry(
        path=path,
        mode=expect_string(obj, "mode", label),
        kind=expect_string(obj, "type", label),
        sha=sha,
        size=size,
    )


def _decode_blob_content(content: str, size: int) -> bytes:
    try:
        encoded = content.encode("ascii")
    except UnicodeEncodeError:
        fail("GitHub blob content is not ASCII base64")
    encoded = encoded.replace(b"\r", b"").replace(b"\n", b"")
    try:
        decoded = base64.b64decode(encoded, validate=True)
    except binascii.Error:
        fail("GitHub blob content is not valid base64")
    if len(decoded) != size:
        fail("GitHub blob size does not match decoded content")
    return decoded


class GitHubAPI:
    def __init__(self, token: str, transport: HttpTransport | None = None) -> None:
        if not token:
            fail("GITHUB_TOKEN is required")
        self._token = token
        self._transport = transport if transport is not None else UrllibTransport()

    def _headers(self) -> dict[str, str]:
        return {
            "Accept": "application/vnd.github+json",
            "Authorization": f"Bearer {self._token}",
            "User-Agent": "chameleon-release-policy",
            "X-GitHub-Api-Version": API_VERSION,
        }

    def _request(self, url: str) -> HttpResponse:
        response = self._transport.request(HttpRequest(url, self._headers()))
        if response.status != HTTP_STATUS_OK:
            fail(f"GitHub API returned HTTP {response.status}")
        return response

    def _get_object(self, path: str) -> dict[str, object]:
        response = self._request(f"{API_BASE_URL}{path}")
        return expect_object(
            decode_json(response.body, "GitHub API response"), "GitHub API response"
        )

    def get_pull(self, number: int) -> PullState:
        value = self._get_object(f"/repos/{EXPECTED_REPOSITORY}/pulls/{number}")
        return parse_pull_state(value, "pull request")

    def list_pull_files(self, number: int, repository_id: int) -> list[PullFile]:
        files: list[PullFile] = []
        page = 1
        url = (
            f"{API_BASE_URL}/repos/{EXPECTED_REPOSITORY}/pulls/{number}/files"
            f"?per_page={PER_PAGE}&page=1"
        )
        while True:
            response = self._request(url)
            raw = expect_array(
                decode_json(response.body, "GitHub API files page"),
                "GitHub API files page",
            )
            if len(raw) > PER_PAGE:
                fail("GitHub files page exceeds per_page bound")
            for index, item in enumerate(raw):
                files.append(parse_pull_file(item, f"files[{index}]"))
            if len(files) >= MAX_PULL_FILES:
                fail("pull request file count reaches API cap")
            link = _header_value(response.headers, "link") or ""
            next_url = validate_link_header(link, page, number, repository_id)
            if next_url is None:
                break
            if len(raw) < PER_PAGE:
                fail("GitHub files pagination is incomplete")
            page += 1
            if page > MAX_PAGES:
                fail("GitHub files pagination exceeds page bound")
            url = next_url
        return files

    def _get_tree(self, tree_sha: str) -> TreeSnapshot:
        path = f"/repos/{EXPECTED_REPOSITORY}/git/trees/{tree_sha}?recursive=1"
        data = self._get_object(path)
        if expect_string(data, "sha", "tree") != tree_sha:
            fail("GitHub tree SHA does not match requested tree")
        if expect_bool(data, "truncated", "tree"):
            fail("GitHub tree response is truncated")
        raw = expect_array(data.get("tree"), "tree.tree")
        if len(raw) > MAX_TREE_ENTRIES:
            fail("GitHub tree exceeds entry bound")
        entries: list[TreeEntry] = []
        seen: set[str] = set()
        for index, item in enumerate(raw):
            entry = _parse_tree_entry(item, f"tree[{index}]")
            if entry.path in seen:
                fail("GitHub tree contains duplicate path")
            seen.add(entry.path)
            entries.append(entry)
        return TreeSnapshot(tree_sha, tuple(entries))

    def get_commit_tree(self, commit_sha: str) -> TreeSnapshot:
        validate_commit_sha(commit_sha, "commit_sha")
        path = f"/repos/{EXPECTED_REPOSITORY}/git/commits/{commit_sha}"
        commit = self._get_object(path)
        if expect_string(commit, "sha", "commit") != commit_sha:
            fail("GitHub commit SHA does not match requested commit")
        tree = expect_object(commit.get("tree"), "commit.tree")
        tree_sha = validate_commit_sha(expect_string(tree, "sha", "commit.tree"), "commit.tree.sha")
        return self._get_tree(tree_sha)

    def get_blob(self, blob_sha: str) -> bytes:
        validate_commit_sha(blob_sha, "blob_sha")
        path = f"/repos/{EXPECTED_REPOSITORY}/git/blobs/{blob_sha}"
        data = self._get_object(path)
        if expect_string(data, "sha", "blob") != blob_sha:
            fail("GitHub blob SHA does not match requested blob")
        size = expect_int(data, "size", "blob")
        if size < 0 or size > MAX_BLOB_BYTES:
            fail("GitHub blob size exceeds bound")
        if expect_string(data, "encoding", "blob") != "base64":
            fail("GitHub blob encoding is unsupported")
        content = expect_string(data, "content", "blob")
        if len(content) > MAX_BLOB_BYTES * 2:
            fail("GitHub blob content exceeds bound")
        return _decode_blob_content(content, size)
