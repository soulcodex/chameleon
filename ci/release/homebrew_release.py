#!/usr/bin/env python3
"""Fetch or refresh one published Chameleon source release family read-only."""

from __future__ import annotations

import argparse
import shutil
import sys
import tempfile
from pathlib import Path
from typing import Protocol

sys.dont_write_bytecode = True

import homebrew_release_state as release_state  # noqa: E402
from homebrew_github import SourceReleaseClient  # noqa: E402
from release_lane_artifacts import (  # noqa: E402
    hash_regular_file,
    require_real_dir,
    require_regular,
)
from release_lane_records import (  # noqa: E402
    ReleaseLaneError,
    fail,
    validate_tag,
    write_outputs,
)
from release_manifest import (  # noqa: E402
    ReleaseVerificationError,
    validate_bundle_entries,
)

BUNDLE_DIR_NAME = "bundle"
RECEIPT_FILE_NAME = "receipt.json"
STAGING_PREFIX = ".homebrew-release-"


class ReleaseSource(Protocol):
    def read_snapshot(self, tag: str) -> release_state.ReleaseSnapshot: ...

    def download_asset(self, asset: release_state.PublishedAsset, destination: Path) -> None: ...


def _require_destination_absent(destination: Path) -> None:
    if destination.exists() or destination.is_symlink():
        fail("release destination already exists")


def _create_staging(destination: Path) -> Path:
    try:
        return Path(tempfile.mkdtemp(prefix=STAGING_PREFIX, dir=destination.parent))
    except OSError as error:
        fail(f"cannot create release staging directory: {error}")


def _write_receipt(path: Path, data: bytes) -> None:
    try:
        with path.open("xb") as handle:
            handle.write(data)
    except OSError as error:
        fail(f"cannot write release receipt: {error}")


def _download_assets(
    source: ReleaseSource, snapshot: release_state.ReleaseSnapshot, bundle_dir: Path
) -> None:
    for asset in snapshot.assets:
        source.download_asset(asset, bundle_dir / asset.name)


def _verify_retained_bundle(bundle_dir: Path, snapshot: release_state.ReleaseSnapshot) -> None:
    require_real_dir(bundle_dir, "retained release bundle")
    expected_names = {asset.name for asset in snapshot.assets}
    validate_bundle_entries(bundle_dir, expected_names)
    for asset in snapshot.assets:
        actual = hash_regular_file(bundle_dir / asset.name)
        digest = f"sha256:{actual.sha256}"
        if actual.size != asset.size or digest != asset.digest:
            fail(f"retained release asset bytes do not match identity: {asset.name}")


def load_receipt(receipt_path: Path) -> release_state.ReleaseSnapshot:
    """Load and validate the public release receipt file."""
    require_regular(receipt_path, "release receipt")
    try:
        data = receipt_path.read_bytes()
    except OSError as error:
        fail(f"cannot read release receipt: {error}")
    return release_state.parse_receipt(data)


def fetch_release(
    tag: str, destination: Path, source: ReleaseSource
) -> release_state.ReleaseSnapshot:
    """Fetch one current published stable family and write its bundle and receipt."""
    validate_tag(tag)
    _require_destination_absent(destination)
    snapshot = source.read_snapshot(tag)
    staging = _create_staging(destination)
    try:
        bundle_dir = staging / BUNDLE_DIR_NAME
        bundle_dir.mkdir()
        _download_assets(source, snapshot, bundle_dir)
        _verify_retained_bundle(bundle_dir, snapshot)
        observed = source.read_snapshot(tag)
        release_state.require_snapshot_agreement(snapshot, observed)
        _write_receipt(
            staging / RECEIPT_FILE_NAME,
            release_state.receipt_to_bytes(snapshot),
        )
        _require_destination_absent(destination)
        try:
            staging.rename(destination)
        except OSError as error:
            fail(f"cannot commit release destination: {error}")
        return snapshot
    finally:
        if staging.exists():
            shutil.rmtree(staging, ignore_errors=True)


def refresh_release(receipt_path: Path, source: ReleaseSource) -> release_state.ReleaseSnapshot:
    """Refresh remote identity agreement without downloading or rewriting retained files."""
    retained = load_receipt(receipt_path)
    bundle_dir = receipt_path.parent / BUNDLE_DIR_NAME
    _verify_retained_bundle(bundle_dir, retained)
    observed = source.read_snapshot(retained.release.tag)
    release_state.require_snapshot_agreement(retained, observed)
    return retained


def _output_values(
    snapshot: release_state.ReleaseSnapshot,
    bundle_dir: Path,
    receipt_path: Path,
) -> dict[str, str]:
    release = snapshot.release
    return {
        "tag": release.tag,
        "version": release.version,
        "release_id": str(release.release_id),
        "source_sha": release.source_sha,
        "bundle_path": str(bundle_dir),
        "receipt_path": str(receipt_path),
    }


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="homebrew_release.py",
        description="Fetch or refresh one published Chameleon source release family.",
    )
    subcommands = parser.add_subparsers(dest="command", required=True)
    fetch = subcommands.add_parser("fetch", help="fetch published stable family bytes")
    fetch.add_argument("--tag", required=True)
    fetch.add_argument("--destination", required=True, type=Path)
    fetch.add_argument("--outputs", required=True, type=Path)
    refresh = subcommands.add_parser("refresh", help="refresh retained receipt identity")
    refresh.add_argument("--receipt", required=True, type=Path)
    refresh.add_argument("--outputs", required=True, type=Path)
    return parser


def _dispatch(args: argparse.Namespace) -> dict[str, str]:
    if args.command == "fetch":
        validate_tag(args.tag)
        source = SourceReleaseClient()
        snapshot = fetch_release(args.tag, args.destination, source)
        return _output_values(
            snapshot,
            args.destination / BUNDLE_DIR_NAME,
            args.destination / RECEIPT_FILE_NAME,
        )
    source = SourceReleaseClient()
    snapshot = refresh_release(args.receipt, source)
    return _output_values(
        snapshot,
        args.receipt.parent / BUNDLE_DIR_NAME,
        args.receipt,
    )


def main(argv: list[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    try:
        values = _dispatch(args)
        write_outputs(args.outputs, values)
    except (ReleaseLaneError, ReleaseVerificationError, OSError) as error:
        print(f"homebrew_release.py: {error}", file=sys.stderr)
        return 1
    print(f"homebrew_release.py: {args.command} verified")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
