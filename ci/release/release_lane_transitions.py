"""ID-bound draft attachment and explicit same-bundle publication transitions."""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path

from release_lane_api_records import (
    AssetRecord,
    RefRecord,
    ReleaseRecord,
    validate_assets,
    validate_lightweight_tag,
    validate_main_ref,
    validate_release_draft,
    validate_release_published,
    validate_release_reference,
)
from release_lane_artifacts import load_and_verify_artifact
from release_lane_gh import GhClient
from release_lane_identity import ArtifactIdentity, IdentityFile
from release_lane_records import (
    EXPECTED_REPOSITORY_ID,
    SIGNED_STATE,
    ReleaseLaneError,
    artifact_name,
    fail,
    validate_digest,
    validate_positive_int,
    validate_sha,
    validate_tag,
)


@dataclass(frozen=True)
class PublishRequest:
    publish: bool
    artifact_dir: Path
    artifact_id: int
    artifact_digest: str
    source_run_id: int
    source_run_attempt: int
    source_sha: str
    tag: str
    release_id: int


@dataclass(frozen=True)
class ReleaseState:
    release: ReleaseRecord
    assets: tuple[AssetRecord, ...]
    tag_ref: RefRecord
    main_ref: RefRecord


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


def _refresh(
    gh: GhClient,
    request: PublishRequest,
    expected: dict[str, IdentityFile],
) -> tuple[ReleaseState, dict[str, AssetRecord]]:
    main_ref = gh.get_main_ref()
    validate_main_ref(main_ref, request.source_sha)
    tag_ref = gh.get_tag_ref(request.tag)
    validate_lightweight_tag(tag_ref, request.tag, request.source_sha)
    release = gh.get_release(request.release_id)
    validate_release_reference(release, request.release_id, request.tag)
    assets = gh.list_release_assets(request.release_id)
    existing = validate_assets(assets, expected)
    return ReleaseState(release, assets, tag_ref, main_ref), existing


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


def _upload_missing(
    gh: GhClient,
    request: PublishRequest,
    asset_paths: dict[str, Path],
    missing: list[str],
) -> None:
    for name in missing:
        try:
            gh.upload_release_asset(request.release_id, name, asset_paths[name])
        except ReleaseLaneError as error:
            fail(
                f"{error}; asset={name}; release_id={request.release_id}; "
                f"signed_artifact_id={request.artifact_id}; "
                f"source_run_id={request.source_run_id}; "
                f"source_run_attempt={request.source_run_attempt}"
            )


def _attach_missing(
    gh: GhClient,
    request: PublishRequest,
    expected: dict[str, IdentityFile],
    asset_paths: dict[str, Path],
) -> dict[str, AssetRecord]:
    state, existing = _refresh(gh, request, expected)
    if not state.release.draft:
        fail(f"draft release drifted before upload: release_id={request.release_id}")
    validate_release_draft(state.release)
    missing = sorted(set(expected) - set(existing))
    _upload_missing(gh, request, asset_paths, missing)
    state, after = _refresh(gh, request, expected)
    validate_release_draft(state.release)
    _require_preserved_ids(existing, after, request)
    _require_complete(after, expected, "draft release", request)
    return after


def _publish_release(
    gh: GhClient,
    request: PublishRequest,
    expected: dict[str, IdentityFile],
    attached: dict[str, AssetRecord],
) -> dict[str, AssetRecord]:
    state, existing = _refresh(gh, request, expected)
    validate_release_draft(state.release)
    _require_complete(existing, expected, "pre-publication release", request)
    if _asset_ids(existing) != _asset_ids(attached):
        fail(
            "release asset IDs drifted immediately before publication: "
            f"release_id={request.release_id}"
        )
    gh.patch_release_draft(request.release_id)
    final_state, final_existing = _refresh(gh, request, expected)
    validate_release_published(final_state.release)
    _require_complete(final_existing, expected, "published release", request)
    if _asset_ids(final_existing) != _asset_ids(existing):
        fail(f"release asset IDs drifted during publication: release_id={request.release_id}")
    return final_existing


def _result(
    request: PublishRequest,
    published: bool,
    noop: bool,
) -> dict[str, str]:
    return {
        "published": "true" if published else "false",
        "noop": "true" if noop else "false",
        "release_id": str(request.release_id),
        "signed_artifact_id": str(request.artifact_id),
        "source_run_id": str(request.source_run_id),
    }


def run_publish(request: PublishRequest) -> dict[str, str]:
    identity, bundle_dir = _load_signed_artifact(request)
    expected = identity.files
    asset_paths = {name: bundle_dir / name for name in expected}
    gh = GhClient()
    state, existing = _refresh(gh, request, expected)
    if not state.release.draft:
        if not request.publish:
            fail(f"release is already published: release_id={request.release_id}")
        validate_release_published(state.release)
        _require_complete(existing, expected, "published release", request)
        return _result(request, True, True)
    validate_release_draft(state.release)
    missing = sorted(set(expected) - set(existing))
    if missing:
        attached = _attach_missing(gh, request, expected, asset_paths)
    else:
        attached = existing
    if request.publish:
        published_assets = _publish_release(gh, request, expected, attached)
        _require_complete(published_assets, expected, "published release", request)
        return _result(request, True, False)
    _require_complete(attached, expected, "draft release", request)
    return _result(request, False, False)
