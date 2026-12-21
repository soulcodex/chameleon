"""Bounded native gh API I/O with fixed host, API version, and token handling."""

from __future__ import annotations

import os
import shutil
import subprocess
import tempfile
from pathlib import Path
from urllib.parse import urlencode

from release_lane_api_records import (
    ArtifactRecord,
    AssetRecord,
    RefRecord,
    ReleaseRecord,
    RepositoryRecord,
    RunAttemptRecord,
    parse_artifact,
    parse_assets,
    parse_ref,
    parse_release,
    parse_repository,
    parse_run_attempt,
)
from release_lane_records import (
    EXPECTED_REPOSITORY,
    fail,
    validate_positive_int,
    validate_safe_name,
    validate_tag,
)

API_VERSION = "2026-03-10"
GITHUB_HOST = "github.com"
UPLOAD_BASE = f"https://uploads.github.com/repos/{EXPECTED_REPOSITORY}/releases"
DIAGNOSTIC_LIMIT = 500
MAX_RESPONSE_BYTES = 4 * 1024 * 1024


def _diagnostic(data: bytes) -> str:
    text = data.decode("utf-8", errors="replace").strip()
    if not text:
        return "no diagnostic output"
    return text[-DIAGNOSTIC_LIMIT:]


class GhClient:
    """Native gh api client for the fixed public release repository."""

    def __init__(self) -> None:
        binary = shutil.which("gh")
        if binary is None:
            fail("gh is not available on PATH")
        token = os.environ.get("GH_TOKEN", "")
        if not token:
            fail("GH_TOKEN is required")
        config_dir = os.environ.get("GH_CONFIG_DIR", "")
        if not config_dir:
            fail("job-owned GH_CONFIG_DIR is required")
        self._binary = binary
        self._env: dict[str, str] = {
            "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
            "HOME": os.environ.get("HOME") or tempfile.gettempdir(),
            "TMPDIR": os.environ.get("TMPDIR") or tempfile.gettempdir(),
            "LC_ALL": "C",
            "LANG": "C",
            "GH_TOKEN": token,
            "GH_CONFIG_DIR": config_dir,
            "GH_HOST": GITHUB_HOST,
            "GH_PROMPT_DISABLED": "1",
        }

    def _command(
        self,
        method: str,
        endpoint: str,
        extra: tuple[str, ...],
        *,
        silent: bool = False,
    ) -> list[str]:
        command = [
            self._binary,
            "api",
            "--hostname",
            GITHUB_HOST,
            "--method",
            method,
            "--header",
            f"X-GitHub-Api-Version: {API_VERSION}",
            "--header",
            "Accept: application/vnd.github+json",
            *extra,
        ]
        if silent:
            command.append("--silent")
        command.append(endpoint)
        return command

    def _run_json(self, method: str, endpoint: str, extra: tuple[str, ...] = ()) -> bytes:
        command = self._command(method, endpoint, extra)
        with tempfile.TemporaryFile() as output:
            try:
                result = subprocess.run(  # noqa: S603
                    command,
                    stdout=output,
                    stderr=subprocess.PIPE,
                    env=self._env,
                    check=False,
                )
            except OSError as error:
                fail(f"cannot run gh: {error}")
            if result.returncode != 0:
                fail(f"gh api failed: {_diagnostic(result.stderr)}")
            output.seek(0, os.SEEK_END)
            if output.tell() > MAX_RESPONSE_BYTES:
                fail("GitHub API response exceeds the bounded readback")
            output.seek(0)
            return output.read()

    def _run_silent(self, method: str, endpoint: str, extra: tuple[str, ...]) -> None:
        command = self._command(method, endpoint, extra, silent=True)
        try:
            result = subprocess.run(  # noqa: S603
                command,
                stdout=subprocess.DEVNULL,
                stderr=subprocess.PIPE,
                env=self._env,
                check=False,
            )
        except OSError as error:
            fail(f"cannot run gh: {error}")
        if result.returncode != 0:
            fail(f"gh api failed: {_diagnostic(result.stderr)}")

    def _get_ref(self, suffix: str, expected_ref: str) -> RefRecord:
        endpoint = f"repos/{EXPECTED_REPOSITORY}/git/ref/{suffix}"
        return parse_ref(self._run_json("GET", endpoint), expected_ref)

    def get_repository(self) -> RepositoryRecord:
        endpoint = f"repos/{EXPECTED_REPOSITORY}"
        return parse_repository(self._run_json("GET", endpoint))

    def get_main_ref(self) -> RefRecord:
        return self._get_ref("heads/main", "refs/heads/main")

    def get_tag_ref(self, tag: str) -> RefRecord:
        validate_tag(tag)
        return self._get_ref(f"tags/{tag}", f"refs/tags/{tag}")

    def get_release(self, release_id: int) -> ReleaseRecord:
        validate_positive_int(release_id, "release ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}"
        return parse_release(self._run_json("GET", endpoint))

    def list_release_assets(self, release_id: int) -> tuple[AssetRecord, ...]:
        validate_positive_int(release_id, "release ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}/assets?per_page=100&page=1"
        return parse_assets(self._run_json("GET", endpoint))

    def get_artifact(self, artifact_id: int) -> ArtifactRecord:
        validate_positive_int(artifact_id, "artifact ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/actions/artifacts/{artifact_id}"
        return parse_artifact(self._run_json("GET", endpoint))

    def get_run_attempt(self, run_id: int, attempt: int) -> RunAttemptRecord:
        validate_positive_int(run_id, "run ID")
        validate_positive_int(attempt, "run attempt")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/actions/runs/{run_id}/attempts/{attempt}"
        return parse_run_attempt(self._run_json("GET", endpoint))

    def patch_release_draft(self, release_id: int) -> None:
        validate_positive_int(release_id, "release ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}"
        self._run_silent("PATCH", endpoint, ("--field", "draft=false"))

    def upload_release_asset(self, release_id: int, asset_name: str, path: Path) -> None:
        validate_positive_int(release_id, "release ID")
        validate_safe_name(asset_name, "release asset name")
        endpoint = f"{UPLOAD_BASE}/{release_id}/assets?{urlencode({'name': asset_name})}"
        extra = (
            "--header",
            "Content-Type: application/octet-stream",
            "--input",
            str(path),
        )
        self._run_silent("POST", endpoint, extra)
