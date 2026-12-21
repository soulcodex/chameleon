"""Bounded native gh API I/O with fixed host, API version, and token handling."""

from __future__ import annotations

from pathlib import Path
from urllib.parse import urlencode

from github_cli import (
    API_VERSION,
    DIAGNOSTIC_LIMIT,
    GITHUB_HOST,
    MAX_RESPONSE_BYTES,
    NativeGhTransport,
)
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
    validate_positive_int,
    validate_safe_name,
    validate_tag,
)

UPLOAD_BASE = f"https://uploads.github.com/repos/{EXPECTED_REPOSITORY}/releases"
__all__ = (
    "API_VERSION",
    "DIAGNOSTIC_LIMIT",
    "GITHUB_HOST",
    "MAX_RESPONSE_BYTES",
    "GhClient",
    "UPLOAD_BASE",
)


class GhClient:
    """Native gh api client for the fixed public release repository."""

    def __init__(self) -> None:
        self._transport = NativeGhTransport.from_environment(auth_variable="GH_TOKEN")

    def _get_ref(self, suffix: str, expected_ref: str) -> RefRecord:
        endpoint = f"repos/{EXPECTED_REPOSITORY}/git/ref/{suffix}"
        return parse_ref(self._transport.read_json("GET", endpoint), expected_ref)

    def get_repository(self) -> RepositoryRecord:
        endpoint = f"repos/{EXPECTED_REPOSITORY}"
        return parse_repository(self._transport.read_json("GET", endpoint))

    def get_main_ref(self) -> RefRecord:
        return self._get_ref("heads/main", "refs/heads/main")

    def get_tag_ref(self, tag: str) -> RefRecord:
        validate_tag(tag)
        return self._get_ref(f"tags/{tag}", f"refs/tags/{tag}")

    def get_release(self, release_id: int) -> ReleaseRecord:
        validate_positive_int(release_id, "release ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}"
        return parse_release(self._transport.read_json("GET", endpoint))

    def list_release_assets(self, release_id: int) -> tuple[AssetRecord, ...]:
        validate_positive_int(release_id, "release ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}/assets?per_page=100&page=1"
        return parse_assets(self._transport.read_json("GET", endpoint))

    def get_artifact(self, artifact_id: int) -> ArtifactRecord:
        validate_positive_int(artifact_id, "artifact ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/actions/artifacts/{artifact_id}"
        return parse_artifact(self._transport.read_json("GET", endpoint))

    def get_run_attempt(self, run_id: int, attempt: int) -> RunAttemptRecord:
        validate_positive_int(run_id, "run ID")
        validate_positive_int(attempt, "run attempt")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/actions/runs/{run_id}/attempts/{attempt}"
        return parse_run_attempt(self._transport.read_json("GET", endpoint))

    def patch_release_draft(self, release_id: int) -> None:
        validate_positive_int(release_id, "release ID")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}"
        self._transport.run_silent("PATCH", endpoint, ("--field", "draft=false"))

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
        self._transport.run_silent("POST", endpoint, extra)
