"""Typed published source release snapshots, release policy, and receipts."""

from __future__ import annotations

import json
from dataclasses import dataclass

from release_lane_api_records import AssetRecord
from release_lane_records import (
    EXPECTED_REPOSITORY,
    EXPECTED_REPOSITORY_ID,
    decode_json,
    expect_bool,
    expect_int,
    expect_object,
    expect_string,
    fail,
    validate_digest,
    validate_positive_int,
    validate_sha,
    validate_tag,
)
from release_manifest import expected_entries

RECEIPT_FORMAT = "chameleon-homebrew-release-receipt-v1"
RECEIPT_KEYS = frozenset(
    "format repository repository_id release_id tag version source_sha "
    "draft prerelease immutable published_at assets".split()
)
ASSET_RECEIPT_KEYS = frozenset({"id", "size", "digest"})


@dataclass(frozen=True)
class PublishedRelease:
    release_id: int
    tag: str
    version: str
    source_sha: str
    draft: bool
    prerelease: bool
    immutable: bool
    published_at: str | None


@dataclass(frozen=True)
class PublishedAsset:
    asset_id: int
    name: str
    size: int
    digest: str


@dataclass(frozen=True)
class ReleaseSnapshot:
    repository_id: int
    repository: str
    release: PublishedRelease
    assets: tuple[PublishedAsset, ...]


@dataclass(frozen=True)
class ListedRelease:
    release_id: int
    tag: str
    draft: bool
    prerelease: bool
    immutable: bool
    published_at: str | None


def validate_published_release(release: PublishedRelease) -> None:
    validate_positive_int(release.release_id, "release ID")
    tag = validate_tag(release.tag)
    if release.version != tag[1:]:
        fail("release version does not match the canonical tag")
    validate_sha(release.source_sha, "release source SHA")
    if release.draft or release.prerelease or not release.published_at or not release.immutable:
        fail(f"release is not an immutable published release: {release.release_id}")


def validate_release_assets(
    assets: tuple[AssetRecord, ...], version: str
) -> tuple[PublishedAsset, ...]:
    expected = expected_entries(version, signed=True)
    if len(assets) != len(expected):
        fail(f"release must contain exactly {len(expected)} canonical assets")
    result: dict[str, PublishedAsset] = {}
    seen_ids: set[int] = set()
    for asset in assets:
        asset_id = validate_positive_int(asset.asset_id, "release asset ID")
        if asset.name not in expected:
            fail(f"release contains an unexpected asset: {asset.name}")
        if asset.name in result:
            fail(f"release contains a duplicate asset: {asset.name}")
        if asset_id in seen_ids:
            fail(f"release contains a duplicate asset ID: {asset_id}")
        if asset.state != "uploaded":
            fail(f"release asset is not uploaded: {asset.name}")
        if asset.digest is None:
            fail(f"release asset is missing its server digest: {asset.name}")
        if asset.size <= 0:
            fail(f"release asset size must be positive: {asset.name}")
        digest = validate_digest(asset.digest, f"release asset digest {asset.name}")
        result[asset.name] = PublishedAsset(asset_id, asset.name, asset.size, digest)
        seen_ids.add(asset_id)
    missing = sorted(expected - set(result))
    if missing:
        fail(f"release is missing canonical assets: {', '.join(missing)}")
    return tuple(result[name] for name in sorted(result))


def _version_key(version: str) -> tuple[int, int, int]:
    major, minor, patch = version.split(".")
    return int(major), int(minor), int(patch)


def validate_release_currency(
    selected: PublishedRelease, entries: tuple[ListedRelease, ...]
) -> None:
    by_version: dict[str, tuple[int, str]] = {}
    seen_ids: set[int] = set()
    for entry in entries:
        validate_positive_int(entry.release_id, "release ID")
        if entry.draft or entry.prerelease:
            continue
        tag = validate_tag(entry.tag)
        if not entry.immutable:
            fail(f"published stable release is not immutable: {entry.release_id}")
        if not entry.published_at:
            fail(f"published stable release has no published_at: {entry.release_id}")
        version = tag[1:]
        if entry.release_id in seen_ids:
            fail(f"ambiguous published release ID: {entry.release_id}")
        if version in by_version:
            fail(f"ambiguous published stable release version: {version}")
        seen_ids.add(entry.release_id)
        by_version[version] = (entry.release_id, tag)
    candidate = by_version.get(selected.version)
    if candidate != (selected.release_id, selected.tag):
        fail(f"selected release is not a published stable release: {selected.tag}")
    latest = max(by_version, key=_version_key)
    if _version_key(selected.version) < _version_key(latest):
        fail(f"selected release {selected.tag} is superseded by v{latest}")


def receipt_to_bytes(snapshot: ReleaseSnapshot) -> bytes:
    release = snapshot.release
    payload: dict[str, object] = {
        "format": RECEIPT_FORMAT,
        "repository": snapshot.repository,
        "repository_id": snapshot.repository_id,
        "release_id": release.release_id,
        "tag": release.tag,
        "version": release.version,
        "source_sha": release.source_sha,
        "draft": release.draft,
        "prerelease": release.prerelease,
        "immutable": release.immutable,
        "published_at": release.published_at,
        "assets": {
            asset.name: {"id": asset.asset_id, "size": asset.size, "digest": asset.digest}
            for asset in snapshot.assets
        },
    }
    return (json.dumps(payload, indent=2, sort_keys=True) + "\n").encode("utf-8")


def _parse_receipt_release(obj: dict[str, object]) -> PublishedRelease:
    release = PublishedRelease(
        validate_positive_int(expect_int(obj, "release_id", "release receipt"), "release ID"),
        validate_tag(expect_string(obj, "tag", "release receipt")),
        expect_string(obj, "version", "release receipt"),
        validate_sha(expect_string(obj, "source_sha", "release receipt"), "release source SHA"),
        expect_bool(obj, "draft", "release receipt"),
        expect_bool(obj, "prerelease", "release receipt"),
        expect_bool(obj, "immutable", "release receipt"),
        expect_string(obj, "published_at", "release receipt"),
    )
    validate_published_release(release)
    return release


def _parse_receipt_assets(value: object, version: str) -> tuple[PublishedAsset, ...]:
    raw_assets = expect_object(value, "release receipt.assets")
    expected = expected_entries(version, signed=True)
    if set(raw_assets) != expected:
        fail("release receipt assets do not match the canonical six files")
    assets: list[PublishedAsset] = []
    seen_ids: set[int] = set()
    for name in sorted(expected):
        label = f"release receipt.assets[{name}]"
        entry = expect_object(raw_assets[name], label)
        if set(entry) != ASSET_RECEIPT_KEYS:
            fail(f"{label} has unexpected or missing fields")
        asset_id = validate_positive_int(expect_int(entry, "id", label), "release asset ID")
        size = expect_int(entry, "size", label)
        if size <= 0:
            fail(f"{label}.size must be positive")
        digest = validate_digest(expect_string(entry, "digest", label), f"{label}.digest")
        if asset_id in seen_ids:
            fail(f"release receipt contains duplicate asset ID: {asset_id}")
        seen_ids.add(asset_id)
        assets.append(PublishedAsset(asset_id, name, size, digest))
    return tuple(assets)


def parse_receipt(data: bytes) -> ReleaseSnapshot:
    obj = expect_object(decode_json(data, "release receipt"), "release receipt")
    if set(obj) != RECEIPT_KEYS:
        fail("release receipt has unexpected or missing fields")
    if expect_string(obj, "format", "release receipt") != RECEIPT_FORMAT:
        fail("release receipt format is not supported")
    repository = expect_string(obj, "repository", "release receipt")
    repository_id = expect_int(obj, "repository_id", "release receipt")
    if repository != EXPECTED_REPOSITORY or repository_id != EXPECTED_REPOSITORY_ID:
        fail("release receipt repository does not match the fixed source repository")
    release = _parse_receipt_release(obj)
    assets = _parse_receipt_assets(obj.get("assets"), release.version)
    return ReleaseSnapshot(repository_id, repository, release, assets)


def require_snapshot_agreement(retained: ReleaseSnapshot, observed: ReleaseSnapshot) -> None:
    if (
        retained.repository_id != observed.repository_id
        or retained.repository != observed.repository
    ):
        fail("published release repository drifted from retained receipt")
    if retained.release != observed.release:
        fail("published release identity drifted from retained receipt")
    if retained.assets != observed.assets:
        fail("published release asset identity drifted from retained receipt")
