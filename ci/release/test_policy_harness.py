"""Synthetic policy cases and public CLI invocation harness."""

from __future__ import annotations

import base64
import io
import json
import os
from contextlib import redirect_stderr, redirect_stdout
from dataclasses import dataclass
from pathlib import Path
from unittest import mock

from release_policy import main
from test_policy_fixtures import (
    AUTH_VALUE,
    FIXTURE_BASE_REF,
    FIXTURE_CHANGELOG_PATH,
    FIXTURE_INSTALLER_PATH,
    FIXTURE_MANIFEST_PATH,
    FIXTURE_METADATA_REF,
    FIXTURE_REPOSITORY,
    FIXTURE_REPOSITORY_ID,
    FakeTransport,
    FileMap,
    IdentitySpec,
    ResponseValue,
    blob_sha,
    blob_url,
    commit_url,
    digest_hex,
    file_record,
    files_url,
    installer_bytes,
    json_response,
    manifest_bytes,
    pull_url,
    spec,
    tree_url,
)


def _tree_entries(files: FileMap) -> tuple[str, list[dict[str, object]], dict[str, bytes]]:
    entries: list[dict[str, object]] = []
    blobs: dict[str, bytes] = {}
    for path in sorted(files):
        content, mode = files[path]
        sha = blob_sha(content)
        blobs[sha] = content
        entries.append(
            {"path": path, "mode": mode, "type": "blob", "sha": sha, "size": len(content)}
        )
    tree_sha = digest_hex(json.dumps(entries, sort_keys=True).encode("utf-8"))
    return tree_sha, entries, blobs


def _derive_changed(base: FileMap, head: FileMap) -> list[dict[str, object]]:
    changed: list[dict[str, object]] = []
    for path in sorted(set(base) | set(head)):
        old = base.get(path)
        new = head.get(path)
        if old == new:
            continue
        if old is None and new is not None:
            changed.append(file_record(path, "added", new[0]))
        elif new is None and old is not None:
            changed.append(file_record(path, "removed", old[0]))
        elif new is not None:
            changed.append(file_record(path, "modified", new[0]))
    return changed


class PolicyFixture:
    base_files: FileMap
    head_files: FileMap
    changed: list[dict[str, object]]
    repository_id: int
    repository_name: str
    author: IdentitySpec
    sender: IdentitySpec
    api_author: IdentitySpec | None
    number: int
    state: str
    base_ref: str
    head_ref: str
    head_repo_id: int | None
    head_repo_name: str | None
    changed_files: int | None
    event_changed_files: int | None
    base_tree: str
    base_commit: str
    head_tree: str
    head_commit: str

    def __init__(
        self,
        base_files: FileMap,
        head_files: FileMap,
        changed: list[dict[str, object]] | None = None,
    ) -> None:
        self.base_files = base_files
        self.head_files = head_files
        self.changed = _derive_changed(base_files, head_files) if changed is None else changed
        self.repository_id = FIXTURE_REPOSITORY_ID
        self.repository_name = FIXTURE_REPOSITORY
        self.author = IdentitySpec()
        self.sender = IdentitySpec()
        self.api_author = None
        self.number = 7
        self.state = "open"
        self.base_ref = FIXTURE_BASE_REF
        self.head_ref = FIXTURE_METADATA_REF
        self.head_repo_id = None
        self.head_repo_name = None
        self.changed_files = None
        self.event_changed_files = None
        self.base_tree, _, _ = _tree_entries(base_files)
        self.head_tree, _, _ = _tree_entries(head_files)
        self.base_commit = digest_hex(b"base:" + self.base_tree.encode("ascii"))
        self.head_commit = digest_hex(b"head:" + self.head_tree.encode("ascii"))

    def _count(self) -> int:
        return len(self.changed) if self.changed_files is None else self.changed_files

    def _repo_payload(self) -> dict[str, object]:
        return {"id": self.repository_id, "full_name": self.repository_name}

    def _head_repo_payload(self) -> dict[str, object]:
        return {
            "id": self.repository_id if self.head_repo_id is None else self.head_repo_id,
            "full_name": self.repository_name
            if self.head_repo_name is None
            else self.head_repo_name,
        }

    def _base_endpoint(self) -> dict[str, object]:
        return {"ref": self.base_ref, "sha": self.base_commit, "repo": self._repo_payload()}

    def _head_endpoint(self, head_sha: str | None = None) -> dict[str, object]:
        return {
            "ref": self.head_ref,
            "sha": self.head_commit if head_sha is None else head_sha,
            "repo": self._head_repo_payload(),
        }

    def pull_payload(self, head_sha: str | None = None) -> dict[str, object]:
        author = self.author if self.api_author is None else self.api_author
        return {
            "number": self.number,
            "state": self.state,
            "user": author.payload(),
            "base": self._base_endpoint(),
            "head": self._head_endpoint(head_sha),
            "changed_files": self._count(),
        }

    def event_payload(self, head_sha: str | None = None) -> dict[str, object]:
        changed = self._count() if self.event_changed_files is None else self.event_changed_files
        return {
            "action": "opened",
            "number": self.number,
            "repository": self._repo_payload(),
            "sender": self.sender.payload(),
            "pull_request": {
                "number": self.number,
                "state": self.state,
                "user": self.author.payload(),
                "base": self._base_endpoint(),
                "head": self._head_endpoint(head_sha),
                "changed_files": changed,
            },
        }

    def responses(self) -> dict[str, ResponseValue]:
        base_tree, base_entries, base_blobs = _tree_entries(self.base_files)
        head_tree, head_entries, head_blobs = _tree_entries(self.head_files)
        result: dict[str, ResponseValue] = {}
        for sha, content in {**base_blobs, **head_blobs}.items():
            body = base64.b64encode(content).decode("ascii") + "\n"
            result[blob_url(sha)] = json_response(
                {"sha": sha, "size": len(content), "encoding": "base64", "content": body}
            )
        for commit, tree, entries in (
            (self.base_commit, base_tree, base_entries),
            (self.head_commit, head_tree, head_entries),
        ):
            result[commit_url(commit)] = json_response({"sha": commit, "tree": {"sha": tree}})
            result[tree_url(tree)] = json_response(
                {"sha": tree, "truncated": False, "tree": entries}
            )
        result[pull_url(self.number)] = json_response(self.pull_payload())
        result[files_url(self.number)] = json_response(self.changed)
        return result


def first_release_fixture() -> PolicyFixture:
    base = {
        FIXTURE_MANIFEST_PATH: spec(manifest_bytes(None)),
        FIXTURE_INSTALLER_PATH: spec(installer_bytes("0.1.0")),
    }
    head = {
        FIXTURE_MANIFEST_PATH: spec(manifest_bytes("0.1.0")),
        FIXTURE_INSTALLER_PATH: spec(installer_bytes("0.1.0")),
        FIXTURE_CHANGELOG_PATH: spec(b"# Changelog\n\n## 0.1.0\n"),
    }
    return PolicyFixture(base, head)


def later_release_fixture() -> PolicyFixture:
    base = {
        FIXTURE_MANIFEST_PATH: spec(manifest_bytes("0.1.0")),
        FIXTURE_INSTALLER_PATH: spec(installer_bytes("0.1.0")),
        FIXTURE_CHANGELOG_PATH: spec(b"# Changelog\n\n## 0.1.0\n"),
    }
    head = {
        FIXTURE_MANIFEST_PATH: spec(manifest_bytes("0.1.1")),
        FIXTURE_INSTALLER_PATH: spec(installer_bytes("0.1.1")),
        FIXTURE_CHANGELOG_PATH: spec(b"# Changelog\n\n## 0.1.0\n\n## 0.1.1\n"),
    }
    return PolicyFixture(base, head)


@dataclass(frozen=True)
class PolicyResult:
    returncode: int
    stdout: str
    stderr: str
    output: str


class PolicyInvoker:
    repository: str
    event_name: str
    event_payload: dict[str, object] | None
    responses: dict[str, ResponseValue] | None

    def __init__(self, fixture: PolicyFixture, tmp_dir: Path) -> None:
        self.fixture = fixture
        self.tmp_dir = tmp_dir
        self.repository = FIXTURE_REPOSITORY
        self.event_name = "pull_request"
        self.event_payload = None
        self.responses = None

    def run(self) -> PolicyResult:
        event_path = self.tmp_dir / "event.json"
        output_path = self.tmp_dir / "output.txt"
        if output_path.exists():
            output_path.unlink()
        payload = self.event_payload or self.fixture.event_payload()
        event_path.write_bytes(json.dumps(payload, separators=(",", ":")).encode("utf-8"))
        mapping = self.responses if self.responses is not None else self.fixture.responses()
        stdout = io.StringIO()
        stderr = io.StringIO()
        with (
            mock.patch.dict(os.environ, {"GITHUB_TOKEN": AUTH_VALUE}),
            redirect_stdout(stdout),
            redirect_stderr(stderr),
        ):
            returncode = main(
                [
                    "--event",
                    str(event_path),
                    "--event-name",
                    self.event_name,
                    "--repository",
                    self.repository,
                    "--output",
                    str(output_path),
                ],
                transport=FakeTransport(mapping),
            )
        output = output_path.read_text(encoding="utf-8") if output_path.exists() else ""
        return PolicyResult(returncode, stdout.getvalue(), stderr.getvalue(), output)
