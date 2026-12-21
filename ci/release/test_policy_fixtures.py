"""Synthetic consumed GitHub API responses and identity fixtures."""

from __future__ import annotations

import hashlib
import json
from collections.abc import Mapping
from dataclasses import dataclass

from release_policy_http import HttpRequest, HttpResponse
from release_policy_types import (
    API_BASE_URL,
    EXPECTED_BOT_ID,
    EXPECTED_BOT_LOGIN,
    EXPECTED_BOT_TYPE,
    EXPECTED_REPOSITORY,
)

FileSpec = tuple[bytes, str]
FileMap = dict[str, FileSpec]
JsonPayload = dict[str, object] | list[dict[str, object]]
REPO_ID = 99
AUTH_VALUE = "fixture-auth-value"


def digest_hex(value: bytes) -> str:
    return hashlib.sha256(value).hexdigest()[:40]


def blob_sha(content: bytes) -> str:
    return digest_hex(b"blob:" + content)


def spec(content: bytes, mode: str = "100644") -> FileSpec:
    return content, mode


def manifest_bytes(version: str | None) -> bytes:
    if version is None:
        return b"{}\n"
    return f'{{\n  ".": "{version}"\n}}\n'.encode()


def installer_bytes(version: str) -> bytes:
    return (
        "#!/bin/sh\n"
        "set -eu\n"
        f'DEFAULT_VERSION="v{version}" # x-release-please-version\n'
        'printf "%s\\n" "$DEFAULT_VERSION"\n'
    ).encode()


def changelog_bytes(version: str) -> bytes:
    return f"# Changelog\n\n## {version}\n".encode()


@dataclass(frozen=True)
class IdentitySpec:
    numeric_id: int = EXPECTED_BOT_ID
    login: str = EXPECTED_BOT_LOGIN
    account_type: str = EXPECTED_BOT_TYPE

    def payload(self) -> dict[str, object]:
        return {"id": self.numeric_id, "login": self.login, "type": self.account_type}


@dataclass(frozen=True)
class ResponseSpec:
    body: bytes
    status: int = 200
    headers: tuple[tuple[str, str], ...] = ()


ResponseValue = ResponseSpec | list[ResponseSpec]


def json_response(
    payload: JsonPayload,
    headers: Mapping[str, str] | None = None,
    status: int = 200,
) -> ResponseSpec:
    body = json.dumps(payload, separators=(",", ":")).encode("utf-8")
    return ResponseSpec(body=body, status=status, headers=tuple((headers or {}).items()))


def raw_response(
    body: bytes,
    status: int = 200,
    headers: Mapping[str, str] | None = None,
) -> ResponseSpec:
    return ResponseSpec(body=body, status=status, headers=tuple((headers or {}).items()))


class FakeTransport:
    def __init__(self, responses: Mapping[str, ResponseValue]) -> None:
        self._responses: dict[str, ResponseValue] = {}
        for url, value in responses.items():
            self._responses[url] = list(value) if isinstance(value, list) else value

    def request(self, request: HttpRequest) -> HttpResponse:
        if (
            request.headers.get("X-GitHub-Api-Version") != "2022-11-28"
            or request.headers.get("Authorization") != f"Bearer {AUTH_VALUE}"
        ):
            return HttpResponse(400, {}, b"{}")
        value = self._responses.get(request.url)
        if value is None:
            return HttpResponse(404, {}, b"{}")
        if isinstance(value, list):
            selected = value.pop(0) if len(value) > 1 else value[0]
        else:
            selected = value
        return HttpResponse(selected.status, dict(selected.headers), selected.body)


def pull_url(number: int) -> str:
    return f"{API_BASE_URL}/repos/{EXPECTED_REPOSITORY}/pulls/{number}"


def files_url(number: int, page: int = 1) -> str:
    return (
        f"{API_BASE_URL}/repos/{EXPECTED_REPOSITORY}/pulls/{number}/files?per_page=100&page={page}"
    )


def commit_url(sha: str) -> str:
    return f"{API_BASE_URL}/repos/{EXPECTED_REPOSITORY}/git/commits/{sha}"


def tree_url(sha: str) -> str:
    return f"{API_BASE_URL}/repos/{EXPECTED_REPOSITORY}/git/trees/{sha}?recursive=1"


def blob_url(sha: str) -> str:
    return f"{API_BASE_URL}/repos/{EXPECTED_REPOSITORY}/git/blobs/{sha}"


def file_record(
    filename: str,
    status: str,
    content: bytes,
    previous_filename: str | None = None,
) -> dict[str, object]:
    record: dict[str, object] = {
        "filename": filename,
        "status": status,
        "sha": blob_sha(content),
    }
    if previous_filename is not None:
        record["previous_filename"] = previous_filename
    return record
