"""Privileged fixed-tap GitHub Git-data and pull request API adapter."""

from __future__ import annotations

import base64
import json
import tempfile
from typing import Protocol

from github_cli import NativeGhTransport
from homebrew_pr_records import (
    FORMULA_PATH,
    REGULAR_BLOB_MODE,
    TAP_DEFAULT_BRANCH,
    TAP_REPOSITORY,
    CompareResult,
    MergeResult,
    PullRequestDetail,
    PullRequestFile,
    PullRequestSummary,
    TapCommit,
    TapRepository,
    TapTree,
    parse_blob,
    parse_commit,
    parse_matching_refs,
    parse_pull_request_detail,
    parse_pull_request_files,
    parse_pull_request_list,
    parse_tap_repository,
    parse_tree,
)
from release_lane_api_records import RefRecord, parse_ref
from release_lane_records import (
    decode_json,
    expect_bool,
    expect_int,
    expect_object,
    expect_string,
    fail,
    validate_positive_int,
    validate_safe_name,
    validate_sha,
)

PAGE_SIZE = 100
MAX_PAGES = 100
TAP_OWNER = TAP_REPOSITORY.split("/", 1)[0]


class TapPort(Protocol):
    def read_repository(self) -> TapRepository: ...
    def read_main_ref(self) -> RefRecord: ...
    def read_branch_ref(self, branch: str) -> RefRecord | None: ...
    def read_commit(self, sha: str) -> TapCommit: ...
    def read_tree(self, sha: str) -> TapTree: ...
    def read_blob(self, sha: str) -> bytes: ...
    def list_pull_requests(self, branch: str) -> tuple[PullRequestSummary, ...]: ...
    def read_pull_request(self, number: int) -> PullRequestDetail: ...
    def read_pull_request_files(self, number: int) -> tuple[PullRequestFile, ...]: ...
    def compare_commits(self, base_sha: str, head_sha: str) -> CompareResult: ...
    def create_commit(self, base_tree: str, parent: str, content: bytes, message: str) -> str: ...
    def create_branch_ref(self, branch: str, commit_sha: str) -> None: ...
    def create_pull_request(self, branch: str, title: str, body: str) -> int: ...
    def merge_pull_request(self, number: int, head_sha: str) -> MergeResult: ...


def _json_object(data: bytes, label: str) -> dict[str, object]:
    return expect_object(decode_json(data, label), label)


def parse_compare_result(data: bytes) -> CompareResult:
    obj = _json_object(data, "compare result")
    return CompareResult(expect_string(obj, "status", "compare result"))


def parse_merge_result(data: bytes) -> MergeResult:
    obj = _json_object(data, "merge result")
    sha_value = obj.get("sha")
    sha: str | None = None
    if sha_value is not None:
        sha = validate_sha(expect_string(obj, "sha", "merge result"), "merge result squash SHA")
    message = obj.get("message")
    if message is not None and not isinstance(message, str):
        fail("merge result message must be a string or null")
    return MergeResult(expect_bool(obj, "merged", "merge result"), sha, message)


def parse_sha_response(data: bytes, label: str) -> str:
    obj = _json_object(data, label)
    return validate_sha(expect_string(obj, "sha", label), f"{label} SHA")


def parse_pull_request_number(data: bytes) -> int:
    obj = _json_object(data, "created pull request")
    number = validate_positive_int(
        expect_int(obj, "number", "created pull request"), "pull request number"
    )
    return number


class HomebrewTapClient:
    """Privileged fixed-tap Git-data and pull request client."""

    def __init__(self) -> None:
        self._gh = NativeGhTransport.from_environment(auth_variable="GH_TOKEN")

    def _write_json(self, method: str, endpoint: str, payload: object) -> bytes:
        body = json.dumps(payload, sort_keys=True).encode("utf-8")
        with tempfile.NamedTemporaryFile(prefix="cv-tap-", suffix=".json") as handle:
            handle.write(body)
            handle.flush()
            return self._gh.read_json(
                method,
                endpoint,
                ("--header", "Content-Type: application/json", "--input", handle.name),
            )

    def read_repository(self) -> TapRepository:
        return parse_tap_repository(self._gh.read_json("GET", f"repos/{TAP_REPOSITORY}"))

    def read_main_ref(self) -> RefRecord:
        expected_ref = f"refs/heads/{TAP_DEFAULT_BRANCH}"
        endpoint = f"repos/{TAP_REPOSITORY}/git/ref/heads/{TAP_DEFAULT_BRANCH}"
        return parse_ref(self._gh.read_json("GET", endpoint), expected_ref)

    def read_branch_ref(self, branch: str) -> RefRecord | None:
        validate_safe_name(branch, "tap branch")
        endpoint = f"repos/{TAP_REPOSITORY}/git/matching-refs/heads/{branch}"
        return parse_matching_refs(self._gh.read_json("GET", endpoint), f"refs/heads/{branch}")

    def read_commit(self, sha: str) -> TapCommit:
        validate_sha(sha, "tap commit SHA")
        return parse_commit(
            self._gh.read_json("GET", f"repos/{TAP_REPOSITORY}/git/commits/{sha}"), sha
        )

    def read_tree(self, sha: str) -> TapTree:
        validate_sha(sha, "tap tree SHA")
        endpoint = f"repos/{TAP_REPOSITORY}/git/trees/{sha}?recursive=1"
        return parse_tree(self._gh.read_json("GET", endpoint), sha)

    def read_blob(self, sha: str) -> bytes:
        validate_sha(sha, "tap blob SHA")
        return parse_blob(self._gh.read_json("GET", f"repos/{TAP_REPOSITORY}/git/blobs/{sha}"), sha)

    def list_pull_requests(self, branch: str) -> tuple[PullRequestSummary, ...]:
        validate_safe_name(branch, "tap branch")
        entries: list[PullRequestSummary] = []
        for page in range(1, MAX_PAGES + 1):
            endpoint = (
                f"repos/{TAP_REPOSITORY}/pulls?state=all&head={TAP_OWNER}:{branch}"
                f"&base={TAP_DEFAULT_BRANCH}&per_page={PAGE_SIZE}&page={page}"
            )
            items = parse_pull_request_list(self._gh.read_json("GET", endpoint))
            entries.extend(items)
            if len(items) < PAGE_SIZE:
                return tuple(entries)
        fail("tap pull request list exceeds the bounded pagination")
        return ()

    def read_pull_request(self, number: int) -> PullRequestDetail:
        validate_positive_int(number, "pull request number")
        return parse_pull_request_detail(
            self._gh.read_json("GET", f"repos/{TAP_REPOSITORY}/pulls/{number}")
        )

    def read_pull_request_files(self, number: int) -> tuple[PullRequestFile, ...]:
        validate_positive_int(number, "pull request number")
        files: list[PullRequestFile] = []
        for page in range(1, MAX_PAGES + 1):
            endpoint = (
                f"repos/{TAP_REPOSITORY}/pulls/{number}/files?per_page={PAGE_SIZE}&page={page}"
            )
            items = parse_pull_request_files(self._gh.read_json("GET", endpoint))
            files.extend(items)
            if len(items) < PAGE_SIZE:
                return tuple(files)
        fail("tap pull request file list exceeds the bounded pagination")
        return ()

    def compare_commits(self, base_sha: str, head_sha: str) -> CompareResult:
        validate_sha(base_sha, "tap compare base SHA")
        validate_sha(head_sha, "tap compare head SHA")
        endpoint = f"repos/{TAP_REPOSITORY}/compare/{base_sha}...{head_sha}"
        return parse_compare_result(self._gh.read_json("GET", endpoint))

    def create_commit(self, base_tree: str, parent: str, content: bytes, message: str) -> str:
        validate_sha(base_tree, "tap base tree SHA")
        validate_sha(parent, "tap parent SHA")
        blob_data = self._write_json(
            "POST",
            f"repos/{TAP_REPOSITORY}/git/blobs",
            {
                "content": base64.b64encode(content).decode("ascii"),
                "encoding": "base64",
            },
        )
        blob_sha = parse_sha_response(blob_data, "created tap blob")
        tree_data = self._write_json(
            "POST",
            f"repos/{TAP_REPOSITORY}/git/trees",
            {
                "base_tree": base_tree,
                "tree": [
                    {
                        "path": FORMULA_PATH,
                        "mode": REGULAR_BLOB_MODE,
                        "type": "blob",
                        "sha": blob_sha,
                    }
                ],
            },
        )
        tree_sha = parse_sha_response(tree_data, "created tap tree")
        commit_data = self._write_json(
            "POST",
            f"repos/{TAP_REPOSITORY}/git/commits",
            {"message": message, "tree": tree_sha, "parents": [parent]},
        )
        return parse_sha_response(commit_data, "created tap commit")

    def create_branch_ref(self, branch: str, commit_sha: str) -> None:
        validate_safe_name(branch, "tap branch")
        validate_sha(commit_sha, "tap branch commit SHA")
        data = self._write_json(
            "POST",
            f"repos/{TAP_REPOSITORY}/git/refs",
            {"ref": f"refs/heads/{branch}", "sha": commit_sha},
        )
        created = parse_ref(data, f"refs/heads/{branch}")
        if created.object_type != "commit" or created.sha != commit_sha:
            fail("created tap branch ref does not match the candidate commit")

    def create_pull_request(self, branch: str, title: str, body: str) -> int:
        validate_safe_name(branch, "tap branch")
        data = self._write_json(
            "POST",
            f"repos/{TAP_REPOSITORY}/pulls",
            {
                "title": title,
                "head": branch,
                "base": TAP_DEFAULT_BRANCH,
                "body": body,
                "draft": False,
            },
        )
        return parse_pull_request_number(data)

    def merge_pull_request(self, number: int, head_sha: str) -> MergeResult:
        validate_positive_int(number, "pull request number")
        validate_sha(head_sha, "admitted pull request head")
        data = self._write_json(
            "PUT",
            f"repos/{TAP_REPOSITORY}/pulls/{number}/merge",
            {"merge_method": "squash", "sha": head_sha},
        )
        return parse_merge_result(data)
