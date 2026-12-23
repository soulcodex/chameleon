"""Pure captured draft attachment and same-bundle publication transitions."""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path

from release_lane_api_records import (
    AssetRecord,
    ReleaseRecord,
    parse_assets,
    parse_ref,
    parse_release,
    parse_repository,
    validate_assets,
    validate_lightweight_tag,
    validate_main_ref,
    validate_release_draft,
    validate_release_published,
    validate_release_reference,
)
from release_lane_artifacts import load_and_verify_artifact
from release_lane_captures import (
    ASSETS_CAPTURE,
    MAIN_REF_CAPTURE,
    RELEASE_CAPTURE,
    REPOSITORY_CAPTURE,
    TAG_REF_CAPTURE,
    read_capture_file,
    validate_commit_capture,
)
from release_lane_identity import ArtifactIdentity, IdentityFile
from release_lane_records import (
    EXPECTED_REF,
    EXPECTED_REPOSITORY_ID,
    SIGNED_STATE,
    artifact_name,
    fail,
    validate_digest,
    validate_positive_int,
    validate_sha,
    validate_tag,
)
from release_manifest import CHECKSUM_FILE, SIGNATURE_FILE, TARGETS

PUBLISH_BEFORE = "before"
PUBLISH_ATTACHED = "attached"
PUBLISH_PRE = "pre"
PUBLISH_PUBLISHED = "published"
PUBLISH_PHASES = (PUBLISH_BEFORE, PUBLISH_ATTACHED, PUBLISH_PRE, PUBLISH_PUBLISHED)


@dataclass(frozen=True)
class PublishRequest:
    phase: str
    artifact_dir: Path
    artifact_id: int
    artifact_digest: str
    source_run_id: int
    source_run_attempt: int
    source_sha: str
    tag: str
    release_id: int
    captures: Path
    previous_captures: Path | None


@dataclass(frozen=True)
class ReleaseState:
    release: ReleaseRecord
    assets: tuple[AssetRecord, ...]


def _read_capture(directory: Path, name: str) -> bytes:
    return read_capture_file(directory / name, name)


def _load_signed_artifact(request: PublishRequest) -> tuple[ArtifactIdentity, Path]:
    validate_positive_int(request.artifact_id, "signed artifact ID")
    validate_digest(request.artifact_digest, "signed artifact digest")
    validate_positive_int(request.source_run_id, "source run ID")
    validate_positive_int(request.source_run_attempt, "source run attempt")
    validate_positive_int(request.release_id, "release ID")
    validate_sha(request.source_sha)
    validate_tag(request.tag)
    identity = load_and_verify_artifact(request.artifact_dir, SIGNED_STATE)
    expected_name = artifact_name(
        SIGNED_STATE, request.source_sha, request.source_run_id, request.source_run_attempt
    )
    if (
        identity.repository_id != EXPECTED_REPOSITORY_ID
        or identity.source_sha != request.source_sha
        or identity.tag != request.tag
        or identity.release_id != request.release_id
        or identity.producer_run_id != request.source_run_id
        or identity.producer_run_attempt != request.source_run_attempt
        or identity.artifact_name != expected_name
    ):
        fail(
            "signed artifact identity does not match the selected transition: "
            f"release_id={request.release_id}; signed_artifact_id={request.artifact_id}"
        )
    return identity, request.artifact_dir / "bundle"


def _load_state(
    directory: Path,
    request: PublishRequest,
    expected: dict[str, IdentityFile],
) -> tuple[ReleaseState, dict[str, AssetRecord]]:
    parse_repository(_read_capture(directory, REPOSITORY_CAPTURE))
    main_ref = parse_ref(_read_capture(directory, MAIN_REF_CAPTURE), EXPECTED_REF)
    validate_main_ref(main_ref, request.source_sha)
    tag_ref = parse_ref(_read_capture(directory, TAG_REF_CAPTURE), f"refs/tags/{request.tag}")
    validate_lightweight_tag(tag_ref, request.tag, request.source_sha)
    validate_commit_capture(directory, request.source_sha)
    release = parse_release(_read_capture(directory, RELEASE_CAPTURE))
    validate_release_reference(release, request.release_id, request.tag)
    assets = parse_assets(_read_capture(directory, ASSETS_CAPTURE))
    existing = validate_assets(assets, expected)
    return ReleaseState(release, assets), existing


def _asset_ids(existing: dict[str, AssetRecord]) -> dict[str, int]:
    return {name: asset.asset_id for name, asset in existing.items()}


def _require_complete(
    existing: dict[str, AssetRecord],
    expected: dict[str, IdentityFile],
    label: str,
    request: PublishRequest,
) -> None:
    if set(existing) != set(expected):
        missing = sorted(set(expected) - set(existing))
        fail(
            f"{label} is missing signed assets {', '.join(missing)}; "
            f"release_id={request.release_id}; signed_artifact_id={request.artifact_id}"
        )


def _require_preserved_ids(
    before: dict[str, AssetRecord],
    after: dict[str, AssetRecord],
    request: PublishRequest,
) -> None:
    for name, asset in before.items():
        current = after.get(name)
        if current is None or current.asset_id != asset.asset_id:
            fail(
                f"existing release asset ID changed: {name}; "
                f"release_id={request.release_id}; signed_artifact_id={request.artifact_id}"
            )


def _base_result(request: PublishRequest) -> dict[str, str]:
    return {
        "release_id": str(request.release_id),
        "signed_artifact_id": str(request.artifact_id),
        "source_run_id": str(request.source_run_id),
    }


def _missing_flags(version: str, missing: list[str]) -> dict[str, str]:
    missing_set = set(missing)
    flags = {
        "missing_checksum": "true" if CHECKSUM_FILE in missing_set else "false",
        "missing_signature": "true" if SIGNATURE_FILE in missing_set else "false",
    }
    for target in TARGETS:
        key = f"missing_{target.os_name}_{target.arch}"
        flags[key] = "true" if target.archive_name(version) in missing_set else "false"
    return flags


def _plan_before(request: PublishRequest) -> dict[str, str]:
    identity, _ = _load_signed_artifact(request)
    state, existing = _load_state(request.captures, request, identity.files)
    if not state.release.draft:
        validate_release_published(state.release)
        _require_complete(existing, identity.files, "published release", request)
        return {
            **_base_result(request),
            "action": "noop",
            "published": "true",
            "noop": "true",
            "missing_assets": "",
        }
    validate_release_draft(state.release)
    missing = sorted(set(identity.files) - set(existing))
    return {
        **_base_result(request),
        "action": "publish",
        "published": "false",
        "noop": "false",
        "missing_assets": " ".join(missing),
        **_missing_flags(request.tag[1:], missing),
    }


def _previous(request: PublishRequest) -> Path:
    if request.previous_captures is None:
        fail(f"publish phase {request.phase} requires --previous-captures")
    return request.previous_captures


def _verify_attached(request: PublishRequest) -> dict[str, str]:
    identity, _ = _load_signed_artifact(request)
    before_state, before_existing = _load_state(_previous(request), request, identity.files)
    validate_release_draft(before_state.release)
    current_state, current_existing = _load_state(request.captures, request, identity.files)
    validate_release_draft(current_state.release)
    _require_complete(current_existing, identity.files, "draft release", request)
    _require_preserved_ids(before_existing, current_existing, request)
    return {**_base_result(request), "action": "attached"}


def _verify_prepublish(request: PublishRequest) -> dict[str, str]:
    identity, _ = _load_signed_artifact(request)
    attached_state, attached = _load_state(_previous(request), request, identity.files)
    validate_release_draft(attached_state.release)
    _require_complete(attached, identity.files, "pre-publication release", request)
    current_state, current = _load_state(request.captures, request, identity.files)
    validate_release_draft(current_state.release)
    _require_complete(current, identity.files, "pre-publication release", request)
    if _asset_ids(current) != _asset_ids(attached):
        fail(
            "release asset IDs drifted immediately before publication: "
            f"release_id={request.release_id}"
        )
    return {**_base_result(request), "action": "prepublish"}


def _verify_published(request: PublishRequest) -> dict[str, str]:
    identity, _ = _load_signed_artifact(request)
    pre_state, pre_existing = _load_state(_previous(request), request, identity.files)
    validate_release_draft(pre_state.release)
    _require_complete(pre_existing, identity.files, "pre-publication release", request)
    final_state, final_existing = _load_state(request.captures, request, identity.files)
    validate_release_published(final_state.release)
    _require_complete(final_existing, identity.files, "published release", request)
    if _asset_ids(final_existing) != _asset_ids(pre_existing):
        fail(f"release asset IDs drifted during publication: release_id={request.release_id}")
    return {
        **_base_result(request),
        "action": "published",
        "published": "true",
        "noop": "false",
    }


def run_publish(request: PublishRequest) -> dict[str, str]:
    if request.phase not in PUBLISH_PHASES:
        fail("publish phase must be before, attached, pre, or published")
    if request.phase == PUBLISH_BEFORE:
        return _plan_before(request)
    if request.phase == PUBLISH_ATTACHED:
        return _verify_attached(request)
    if request.phase == PUBLISH_PRE:
        return _verify_prepublish(request)
    return _verify_published(request)
