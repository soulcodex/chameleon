"""Behavior tests for read-only retained source release acquisition."""

from __future__ import annotations

import hashlib
import json
import stat
import tempfile
import unittest
from dataclasses import replace
from pathlib import Path

from homebrew_release import fetch_release, refresh_release
from homebrew_release_state import PublishedAsset, PublishedRelease, ReleaseSnapshot
from release_lane_records import ReleaseLaneError

TAG = "v0.1.0"
VERSION = "0.1.0"
RELEASE_ID = 77
REPOSITORY = "soulcodex/chameleon"
REPOSITORY_ID = 1169489663
SOURCE_SHA = "1" * 40
OTHER_SHA = "2" * 40
PUBLISHED_AT = "2026-12-21T00:00:00Z"
SENTINEL_BYTES = b"keep-sentinel\n"
SENTINEL_MODE = 0o640
ASSET_NAMES = sorted(
    (
        "SHA256SUMS",
        "SHA256SUMS.sig",
        "chameleon_0.1.0_darwin_amd64.tar.gz",
        "chameleon_0.1.0_darwin_arm64.tar.gz",
        "chameleon_0.1.0_linux_amd64.tar.gz",
        "chameleon_0.1.0_linux_arm64.tar.gz",
    )
)


def _payloads() -> dict[str, bytes]:
    return {name: b"\x00\xff" + name.encode("ascii") + b"\x80\n" for name in ASSET_NAMES}


def _assets(payloads: dict[str, bytes]) -> tuple[PublishedAsset, ...]:
    return tuple(
        PublishedAsset(
            1001 + index,
            name,
            len(payloads[name]),
            "sha256:" + hashlib.sha256(payloads[name]).hexdigest(),
        )
        for index, name in enumerate(ASSET_NAMES)
    )


def _snapshot(payloads: dict[str, bytes] | None = None) -> ReleaseSnapshot:
    data = _payloads() if payloads is None else payloads
    release = PublishedRelease(
        RELEASE_ID, TAG, VERSION, SOURCE_SHA, False, False, True, PUBLISHED_AT
    )
    return ReleaseSnapshot(REPOSITORY_ID, REPOSITORY, release, _assets(data))


def _expected_receipt(snapshot: ReleaseSnapshot) -> dict[str, object]:
    release = snapshot.release
    return {
        "format": "chameleon-homebrew-release-receipt-v1",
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
            asset.name: {
                "id": asset.asset_id,
                "size": asset.size,
                "digest": asset.digest,
            }
            for asset in snapshot.assets
        },
    }


def _tree(root: Path) -> dict[str, tuple[bytes, int, int, int]]:
    snapshot: dict[str, tuple[bytes, int, int, int]] = {}
    for path in sorted(root.rglob("*")):
        if path.is_file():
            info = path.stat()
            snapshot[path.relative_to(root).as_posix()] = (
                path.read_bytes(),
                stat.S_IMODE(info.st_mode),
                info.st_mtime_ns,
                info.st_ino,
            )
    return snapshot


def _sentinel(root: Path) -> Path:
    path = root / "sentinel.txt"
    path.write_bytes(SENTINEL_BYTES)
    path.chmod(SENTINEL_MODE)
    return path


class StubSource:
    def __init__(
        self,
        snapshots: list[ReleaseSnapshot],
        payloads: dict[str, bytes] | None = None,
        *,
        fail_on: str | None = None,
    ) -> None:
        self._snapshots = iter(snapshots)
        self._payloads = payloads
        self._fail_on = fail_on

    def read_snapshot(self, tag: str) -> ReleaseSnapshot:
        return next(self._snapshots)

    def download_asset(self, asset: PublishedAsset, destination: Path) -> None:
        if self._payloads is None:
            raise AssertionError("refresh must not download retained assets")
        if asset.name == self._fail_on:
            destination.write_bytes(b"partial")
            raise OSError("simulated download failure")
        destination.write_bytes(self._payloads[asset.name])


class ReleaseAcquisitionTests(unittest.TestCase):
    def _assert_sentinel(self, sentinel: Path) -> None:
        self.assertEqual(sentinel.read_bytes(), SENTINEL_BYTES)
        self.assertEqual(stat.S_IMODE(sentinel.stat().st_mode), SENTINEL_MODE)

    def test_fetch_retains_exact_bytes_receipt_and_refresh_preserves_files(self) -> None:
        with tempfile.TemporaryDirectory(prefix="cv-homebrew-release-") as temporary:
            root = Path(temporary)
            sentinel = _sentinel(root)
            destination = root / "destination"
            payloads = _payloads()
            snapshot = _snapshot(payloads)
            fetched = fetch_release(TAG, destination, StubSource([snapshot, snapshot], payloads))
            self.assertEqual(fetched, snapshot)
            bundle = destination / "bundle"
            self.assertEqual(sorted(path.name for path in bundle.iterdir()), ASSET_NAMES)
            for name in ASSET_NAMES:
                self.assertEqual((bundle / name).read_bytes(), payloads[name])
            receipt_path = destination / "receipt.json"
            receipt = json.loads(receipt_path.read_text(encoding="utf-8"))
            self.assertEqual(receipt, _expected_receipt(snapshot))
            self._assert_sentinel(sentinel)
            before_tree = _tree(destination)
            refreshed = refresh_release(receipt_path, StubSource([snapshot], None))
            self.assertEqual(refreshed, snapshot)
            self.assertEqual(_tree(destination), before_tree)
            self._assert_sentinel(sentinel)
            self.assertEqual(list(root.glob(".homebrew-release-*")), [])

    def test_fetch_rejects_after_read_snapshot_drift_before_committing_destination(
        self,
    ) -> None:
        with tempfile.TemporaryDirectory(prefix="cv-homebrew-release-") as temporary:
            root = Path(temporary)
            sentinel = _sentinel(root)
            destination = root / "destination"
            payloads = _payloads()
            snapshot = _snapshot(payloads)
            drifted = replace(snapshot, release=replace(snapshot.release, source_sha=OTHER_SHA))
            with self.assertRaises(ReleaseLaneError):
                fetch_release(TAG, destination, StubSource([snapshot, drifted], payloads))
            self.assertFalse(destination.exists())
            self.assertEqual(list(root.glob(".homebrew-release-*")), [])
            self._assert_sentinel(sentinel)

    def test_fetch_failed_download_and_changed_bytes_clean_owned_staging(self) -> None:
        with tempfile.TemporaryDirectory(prefix="cv-homebrew-release-") as temporary:
            root = Path(temporary)
            sentinel = _sentinel(root)
            payloads = _payloads()
            snapshot = _snapshot(payloads)
            changed = dict(payloads)
            changed[ASSET_NAMES[0]] += b"changed"
            cases = (
                (
                    "changed-bytes",
                    StubSource([snapshot, snapshot], changed),
                    ReleaseLaneError,
                ),
                (
                    "download-failure",
                    StubSource([snapshot, snapshot], payloads, fail_on=ASSET_NAMES[-1]),
                    OSError,
                ),
            )
            for name, source, error_type in cases:
                with self.subTest(case=name):
                    destination = root / f"destination-{name}"
                    with self.assertRaises(error_type):
                        fetch_release(TAG, destination, source)
                    self.assertFalse(destination.exists())
                    self.assertEqual(list(root.glob(".homebrew-release-*")), [])
                    self._assert_sentinel(sentinel)

    def test_fetch_refuses_existing_destination_and_invalid_tag_before_source(
        self,
    ) -> None:
        with tempfile.TemporaryDirectory(prefix="cv-homebrew-release-") as temporary:
            root = Path(temporary)
            sentinel = _sentinel(root)
            existing = root / "existing"
            existing.mkdir()
            owned = existing / "owned.txt"
            owned.write_bytes(b"existing\n")
            owned.chmod(0o600)
            with self.assertRaises(ReleaseLaneError):
                fetch_release(TAG, existing, StubSource([], None))
            self.assertEqual(owned.read_bytes(), b"existing\n")
            self.assertEqual(stat.S_IMODE(owned.stat().st_mode), 0o600)
            self.assertEqual([path.name for path in existing.iterdir()], ["owned.txt"])
            self._assert_sentinel(sentinel)
            destination = root / "new-destination"
            with self.assertRaises(ReleaseLaneError):
                fetch_release("0.1.0", destination, StubSource([], None))
            self.assertFalse(destination.exists())
            self.assertEqual(list(root.glob(".homebrew-release-*")), [])

    def test_refresh_refuses_remote_drift_and_local_tamper_without_rewriting(self) -> None:
        with tempfile.TemporaryDirectory(prefix="cv-homebrew-release-") as temporary:
            root = Path(temporary)
            sentinel = _sentinel(root)
            destination = root / "destination"
            payloads = _payloads()
            snapshot = _snapshot(payloads)
            fetch_release(TAG, destination, StubSource([snapshot, snapshot], payloads))
            receipt_path = destination / "receipt.json"
            before_tree = _tree(destination)
            drifted_assets = (
                replace(snapshot.assets[0], digest="sha256:" + "0" * 64),
                *snapshot.assets[1:],
            )
            drifted = replace(snapshot, assets=drifted_assets)
            with self.assertRaises(ReleaseLaneError):
                refresh_release(receipt_path, StubSource([drifted], None))
            self.assertEqual(_tree(destination), before_tree)
            self._assert_sentinel(sentinel)
            bundle_file = destination / "bundle" / "SHA256SUMS"
            bundle_file.write_bytes(b"tampered\n")
            tampered_tree = _tree(destination)
            with self.assertRaises(ReleaseLaneError):
                refresh_release(receipt_path, StubSource([], None))
            self.assertEqual(_tree(destination), tampered_tree)
            self._assert_sentinel(sentinel)
            self.assertEqual(list(root.glob(".homebrew-release-*")), [])

    def test_refresh_rejects_damaged_receipt_without_rewriting_retained_files(self) -> None:
        with tempfile.TemporaryDirectory(prefix="cv-homebrew-release-") as temporary:
            root = Path(temporary)
            sentinel = _sentinel(root)
            destination = root / "destination"
            payloads = _payloads()
            snapshot = _snapshot(payloads)
            fetch_release(TAG, destination, StubSource([snapshot, snapshot], payloads))
            receipt_path = destination / "receipt.json"
            receipt_path.write_bytes(
                receipt_path.read_bytes().replace(
                    b"chameleon-homebrew-release-receipt-v1", b"damaged-receipt"
                )
            )
            before_tree = _tree(destination)
            with self.assertRaises(ReleaseLaneError):
                refresh_release(receipt_path, StubSource([], None))
            self.assertEqual(_tree(destination), before_tree)
            self._assert_sentinel(sentinel)


if __name__ == "__main__":
    unittest.main()
