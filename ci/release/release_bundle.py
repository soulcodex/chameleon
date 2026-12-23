"""Snapshot and signed release bundle orchestration."""

from __future__ import annotations

import tempfile
from pathlib import Path

import release_archive
import release_buildinfo
import release_gpg
from release_manifest import (
    CHECKSUM_FILE,
    SIGNATURE_FILE,
    ArchiveTarget,
    expected_archives,
    expected_entries,
    parse_manifest,
    resolve_release_version,
    resolve_snapshot_version,
    validate_bundle_entries,
    validate_commit_sha,
    verify_archive_digest,
)


def _verify_family_integrity(
    bundle: Path, version: str, signed: bool
) -> tuple[dict[str, ArchiveTarget], dict[str, str]]:
    archives = expected_archives(version)
    validate_bundle_entries(bundle, expected_entries(version, signed))
    manifest_path = bundle / CHECKSUM_FILE
    if signed:
        release_gpg.verify_detached_signature(manifest_path, bundle / SIGNATURE_FILE)
    manifest = parse_manifest(manifest_path, set(archives))
    for name, digest in manifest.items():
        verify_archive_digest(bundle / name, digest)
    return archives, manifest


def _verify_bundle(bundle: Path, version: str, sha: str, signed: bool) -> None:
    archives, _ = _verify_family_integrity(bundle, version, signed)
    with tempfile.TemporaryDirectory(prefix="cv-bundle-") as temporary:
        scratch = Path(temporary)
        tool = release_buildinfo.resolve_go_tool(scratch)
        for name, target in archives.items():
            release_archive.verify_archive(bundle / name, target, sha, tool, scratch)


def verify_signed_family(bundle: Path, tag: str) -> dict[str, str]:
    """Verify signed release-family integrity and return verified manifest digests."""
    version = resolve_release_version(tag)
    _, manifest = _verify_family_integrity(bundle, version, signed=True)
    return manifest


def verify_snapshot_bundle(bundle: Path, version: str, sha: str) -> None:
    """Verify an unsigned local snapshot bundle against explicit version and commit."""
    validate_commit_sha(sha)
    expected_version = resolve_snapshot_version(version, sha)
    _verify_bundle(bundle, expected_version, sha, signed=False)


def verify_unsigned_release_bundle(bundle: Path, tag: str, sha: str) -> None:
    """Verify an unsigned release-layout bundle against a canonical tag and commit."""
    validate_commit_sha(sha)
    version = resolve_release_version(tag)
    _verify_bundle(bundle, version, sha, signed=False)


def verify_signed_bundle(bundle: Path, tag: str, sha: str) -> None:
    """Verify a signed release-layout bundle against a canonical tag and commit."""
    validate_commit_sha(sha)
    version = resolve_release_version(tag)
    _verify_bundle(bundle, version, sha, signed=True)
