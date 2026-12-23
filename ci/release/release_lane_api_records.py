"""Bounded GitHub API record parsing and release-state predicates."""

from __future__ import annotations

from dataclasses import dataclass

from release_lane_identity import IdentityFile
from release_lane_records import (
    EXPECTED_REPOSITORY,
    EXPECTED_REPOSITORY_ID,
    decode_json,
    expect_array,
    expect_bool,
    expect_int,
    expect_object,
    expect_optional_string,
    expect_string,
    fail,
    parse_artifact_name,
    validate_digest,
    validate_positive_int,
    validate_safe_name,
    validate_sha,
    validate_tag,
)

MAX_ASSETS_PAGE = 100


def parse_source_commit(data: bytes, source_sha: str) -> None:
    obj = expect_object(decode_json(data, "commit"), "commit")
    if expect_string(obj, "sha", "commit") != source_sha:
        fail("captured commit SHA does not match the validated source")
    if not isinstance(obj.get("commit"), dict):
        fail("captured commit response is not a commit object")


@dataclass(frozen=True)
class RepositoryRecord:
    repository_id: int
    full_name: str


def parse_repository(data: bytes) -> RepositoryRecord:
    obj = expect_object(decode_json(data, "repository"), "repository")
    repository_id = expect_int(obj, "id", "repository")
    full_name = expect_string(obj, "full_name", "repository")
    if repository_id != EXPECTED_REPOSITORY_ID or full_name != EXPECTED_REPOSITORY:
        fail("GitHub repository identity does not match the fixed repository")
    return RepositoryRecord(repository_id, full_name)


@dataclass(frozen=True)
class RefRecord:
    ref: str
    object_type: str
    sha: str


def parse_ref(data: bytes, expected_ref: str) -> RefRecord:
    obj = expect_object(decode_json(data, "git ref"), "git ref")
    ref = expect_string(obj, "ref", "git ref")
    if ref != expected_ref:
        fail("GitHub ref name does not match the requested ref")
    target = expect_object(obj.get("object"), "git ref.object")
    return RefRecord(
        ref,
        expect_string(target, "type", "git ref.object"),
        validate_sha(expect_string(target, "sha", "git ref.object"), "git ref SHA"),
    )


@dataclass(frozen=True)
class ReleaseRecord:
    release_id: int
    tag: str
    draft: bool
    prerelease: bool
    published_at: str | None


def parse_release(data: bytes) -> ReleaseRecord:
    obj = expect_object(decode_json(data, "release"), "release")
    return ReleaseRecord(
        validate_positive_int(expect_int(obj, "id", "release"), "release.id"),
        validate_tag(expect_string(obj, "tag_name", "release"), "release tag"),
        expect_bool(obj, "draft", "release"),
        expect_bool(obj, "prerelease", "release"),
        expect_optional_string(obj, "published_at", "release"),
    )


@dataclass(frozen=True)
class AssetRecord:
    asset_id: int
    name: str
    state: str
    size: int
    digest: str | None


def _parse_asset(value: object, label: str) -> AssetRecord:
    obj = expect_object(value, label)
    digest_value = obj.get("digest")
    if digest_value is not None and not isinstance(digest_value, str):
        fail(f"{label}.digest must be a string or null")
    digest = None if digest_value is None else validate_digest(digest_value, f"{label}.digest")
    size = expect_int(obj, "size", label)
    if size < 0:
        fail(f"{label}.size must not be negative")
    return AssetRecord(
        validate_positive_int(expect_int(obj, "id", label), f"{label}.id"),
        validate_safe_name(expect_string(obj, "name", label), f"{label}.name"),
        expect_string(obj, "state", label),
        size,
        digest,
    )


def parse_assets(data: bytes) -> tuple[AssetRecord, ...]:
    items = expect_array(decode_json(data, "release assets"), "release assets")
    if len(items) >= MAX_ASSETS_PAGE:
        fail("release asset list reaches the single-page bound")
    return tuple(_parse_asset(item, f"assets[{index}]") for index, item in enumerate(items))


@dataclass(frozen=True)
class ArtifactRecord:
    artifact_id: int
    name: str
    expired: bool
    digest: str | None
    run_id: int
    repository_id: int
    head_repository_id: int
    head_branch: str
    head_sha: str


def parse_artifact(data: bytes) -> ArtifactRecord:
    obj = expect_object(decode_json(data, "artifact"), "artifact")
    digest_value = obj.get("digest")
    if digest_value is not None and not isinstance(digest_value, str):
        fail("artifact.digest must be a string or null")
    digest = None if digest_value is None else validate_digest(digest_value, "artifact.digest")
    run = expect_object(obj.get("workflow_run"), "artifact.workflow_run")
    name = expect_string(obj, "name", "artifact")
    parse_artifact_name(name)
    return ArtifactRecord(
        validate_positive_int(expect_int(obj, "id", "artifact"), "artifact.id"),
        name,
        expect_bool(obj, "expired", "artifact"),
        digest,
        validate_positive_int(expect_int(run, "id", "artifact.workflow_run"), "run ID"),
        validate_positive_int(
            expect_int(run, "repository_id", "artifact.workflow_run"), "repository ID"
        ),
        validate_positive_int(
            expect_int(run, "head_repository_id", "artifact.workflow_run"), "head repository ID"
        ),
        expect_string(run, "head_branch", "artifact.workflow_run"),
        validate_sha(
            expect_string(run, "head_sha", "artifact.workflow_run"), "artifact run head SHA"
        ),
    )


@dataclass(frozen=True)
class RunAttemptRecord:
    run_id: int
    run_attempt: int
    event: str
    path: str
    head_branch: str
    head_sha: str
    repository_id: int
    head_repository_id: int


def parse_run_attempt(data: bytes) -> RunAttemptRecord:
    obj = expect_object(decode_json(data, "run attempt"), "run attempt")
    repository = expect_object(obj.get("repository"), "run attempt.repository")
    head_repository = expect_object(obj.get("head_repository"), "run attempt.head_repository")
    return RunAttemptRecord(
        validate_positive_int(expect_int(obj, "id", "run attempt"), "run attempt ID"),
        validate_positive_int(expect_int(obj, "run_attempt", "run attempt"), "run attempt"),
        expect_string(obj, "event", "run attempt"),
        expect_string(obj, "path", "run attempt"),
        expect_string(obj, "head_branch", "run attempt"),
        validate_sha(expect_string(obj, "head_sha", "run attempt"), "run attempt head SHA"),
        validate_positive_int(expect_int(repository, "id", "run repository"), "run repository"),
        validate_positive_int(
            expect_int(head_repository, "id", "run head repository"), "run head repository"
        ),
    )


def validate_assets(
    assets: tuple[AssetRecord, ...],
    expected: dict[str, IdentityFile],
) -> dict[str, AssetRecord]:
    if len(assets) > len(expected):
        fail("release has more assets than the exact signed bundle")
    existing: dict[str, AssetRecord] = {}
    seen_ids: set[int] = set()
    for asset in assets:
        if asset.name not in expected:
            fail(f"release contains an unexpected asset: {asset.name}")
        if asset.name in existing or asset.asset_id in seen_ids:
            fail(f"release contains a duplicate asset: {asset.name}")
        if asset.state != "uploaded":
            fail(f"release asset is not uploaded or is a starter: {asset.name}")
        target = expected[asset.name]
        if asset.digest is None:
            fail(f"release asset is missing its server digest: {asset.name}")
        if asset.digest != f"sha256:{target.sha256}":
            fail(f"release asset bytes do not match the signed bundle: {asset.name}")
        if asset.size != target.size:
            fail(f"release asset size does not match the signed bundle: {asset.name}")
        existing[asset.name] = asset
        seen_ids.add(asset.asset_id)
    return existing


def validate_release_reference(release: ReleaseRecord, release_id: int, tag: str) -> None:
    if release.release_id != release_id:
        fail(f"GitHub release ID does not match: release_id={release_id}")
    if release.tag != tag:
        fail(f"GitHub release tag does not match: release_id={release_id}")
    if release.prerelease:
        fail(f"GitHub release is a prerelease: release_id={release_id}")


def validate_lightweight_tag(ref: RefRecord, tag: str, source_sha: str) -> None:
    if ref.object_type != "commit":
        fail(f"release tag must be a lightweight commit tag: {tag}")
    if ref.sha != source_sha:
        fail(f"release tag does not point at the validated source: {tag}")


def validate_main_ref(ref: RefRecord, source_sha: str) -> None:
    if ref.object_type != "commit" or ref.sha != source_sha:
        fail("current main ref does not match the validated source SHA")


def validate_release_draft(release: ReleaseRecord) -> None:
    if not release.draft:
        fail(f"release is already published: release_id={release.release_id}")
    if release.published_at is not None:
        fail(f"draft release has published_at set: release_id={release.release_id}")


def validate_release_published(release: ReleaseRecord) -> None:
    if release.draft or release.published_at is None:
        fail(f"release publication is incomplete or drifted: release_id={release.release_id}")
