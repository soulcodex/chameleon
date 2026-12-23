"""Snapshot, unsigned, and signed release bundle verification orchestration."""

from __future__ import annotations

import shutil
from dataclasses import dataclass
from pathlib import Path

import release_archive
import release_buildinfo
import release_gpg
from release_manifest import (
    CHECKSUM_FILE,
    SIGNATURE_FILE,
    ArchiveTarget,
    ReleaseVerificationError,
    expected_archives,
    expected_entries,
    fail,
    parse_manifest,
    resolve_release_version,
    validate_bundle_entries,
    verify_archive_digest,
)


@dataclass(frozen=True)
class BundleInput:
    bundle: Path
    version: str
    signed: bool
    goroot: Path
    gpg_captures: release_gpg.GpgCaptures | None


def extracted_binary_name(target: ArchiveTarget) -> str:
    return f"chameleon-{target.os_name}-{target.arch}"


def _verify_family_integrity(
    bundle: Path,
    version: str,
    *,
    signed: bool,
    gpg_captures: release_gpg.GpgCaptures | None,
) -> tuple[dict[str, ArchiveTarget], dict[str, str]]:
    archives = expected_archives(version)
    validate_bundle_entries(bundle, expected_entries(version, signed))
    manifest_path = bundle / CHECKSUM_FILE
    if signed:
        if gpg_captures is None:
            fail("signed release verification requires captured GnuPG evidence")
        release_gpg.verify_detached_signature(
            gpg_captures,
            CHECKSUM_FILE,
            manifest_path,
            bundle / SIGNATURE_FILE,
        )
    manifest = parse_manifest(manifest_path, set(archives))
    for name, digest in manifest.items():
        verify_archive_digest(bundle / name, digest)
    return archives, manifest


def verify_signed_family(
    bundle: Path,
    tag: str,
    gpg_captures: release_gpg.GpgCaptures,
) -> dict[str, str]:
    """Verify signed release-family integrity and return verified manifest digests."""
    _, manifest = _verify_family_integrity(
        bundle,
        resolve_release_version(tag),
        signed=True,
        gpg_captures=gpg_captures,
    )
    return manifest


def _family_integrity(
    bundle_input: BundleInput,
) -> tuple[dict[str, ArchiveTarget], dict[str, str]]:
    return _verify_family_integrity(
        bundle_input.bundle,
        bundle_input.version,
        signed=bundle_input.signed,
        gpg_captures=bundle_input.gpg_captures,
    )


def verify_bundle(bundle_input: BundleInput, sha: str, build_info_dir: Path) -> None:
    """Verify family integrity, archive safety, attribution, and captured Go metadata."""
    archives, _ = _family_integrity(bundle_input)
    for name, target in archives.items():
        evidence = release_buildinfo.read_binary_evidence(build_info_dir, target)
        release_archive.verify_archive(
            bundle_input.bundle / name,
            target,
            sha,
            bundle_input.goroot,
            evidence,
        )


def extract_binaries(bundle_input: BundleInput, extract_dir: Path) -> None:
    """Extract verified binary members for native go-version metadata capture."""
    archives, _ = _family_integrity(bundle_input)
    if extract_dir.exists() or extract_dir.is_symlink():
        fail("binary extraction directory already exists")
    try:
        extract_dir.mkdir(parents=True)
    except OSError as error:
        fail(f"cannot create binary extraction directory: {error}")
    try:
        for name, target in archives.items():
            release_archive.extract_archive_binary(
                bundle_input.bundle / name,
                target,
                bundle_input.goroot,
                extract_dir / extracted_binary_name(target),
            )
    except (OSError, ReleaseVerificationError):
        shutil.rmtree(extract_dir, ignore_errors=True)
        raise
