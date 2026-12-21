"""Policy and receipt tests for published source release state."""

from __future__ import annotations

import hashlib
import json
import unittest
from dataclasses import replace

from homebrew_release_state import (
    ListedRelease,
    PublishedAsset,
    PublishedRelease,
    ReleaseSnapshot,
    parse_receipt,
    receipt_to_bytes,
    require_snapshot_agreement,
    validate_published_release,
    validate_release_assets,
    validate_release_currency,
)
from release_lane_api_records import AssetRecord
from release_lane_records import ReleaseLaneError

TAG = "v0.1.0"
VERSION = "0.1.0"
RELEASE_ID = 77
REPOSITORY = "soulcodex/chameleon"
REPOSITORY_ID = 1169489663
SOURCE_SHA = "1" * 40
OTHER_SHA = "2" * 40
PUBLISHED_AT = "2026-12-21T00:00:00Z"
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


def _published_assets() -> tuple[PublishedAsset, ...]:
    return tuple(
        PublishedAsset(
            1001 + index,
            name,
            len(name) + 1,
            "sha256:" + hashlib.sha256(name.encode("ascii")).hexdigest(),
        )
        for index, name in enumerate(ASSET_NAMES)
    )


def _assets() -> tuple[AssetRecord, ...]:
    return tuple(
        AssetRecord(asset.asset_id, asset.name, "uploaded", asset.size, asset.digest)
        for asset in _published_assets()
    )


VALID_RELEASE = PublishedRelease(
    RELEASE_ID, TAG, VERSION, SOURCE_SHA, False, False, True, PUBLISHED_AT
)
VALID_LISTED = ListedRelease(RELEASE_ID, TAG, False, False, True, PUBLISHED_AT)
VALID_SNAPSHOT = ReleaseSnapshot(REPOSITORY_ID, REPOSITORY, VALID_RELEASE, _published_assets())


class ReleaseStatePolicyTests(unittest.TestCase):
    def test_published_release_policy_requires_immutable_published_canonical_state(
        self,
    ) -> None:
        validate_published_release(VALID_RELEASE)
        invalid = {
            "noncanonical-tag": replace(VALID_RELEASE, tag="0.1.0"),
            "version-mismatch": replace(VALID_RELEASE, version="0.1.1"),
            "source-sha": replace(VALID_RELEASE, source_sha="abc"),
            "release-id": replace(VALID_RELEASE, release_id=0),
            "draft": replace(VALID_RELEASE, draft=True),
            "prerelease": replace(VALID_RELEASE, prerelease=True),
            "immutable": replace(VALID_RELEASE, immutable=False),
            "published-at": replace(VALID_RELEASE, published_at=None),
            "empty-published-at": replace(VALID_RELEASE, published_at=""),
        }
        for name, release in invalid.items():
            with self.subTest(case=name):
                with self.assertRaises(ReleaseLaneError):
                    validate_published_release(release)

    def test_release_currency_policy_requires_current_unique_stable_identity(self) -> None:
        older = replace(VALID_LISTED, release_id=60, tag="v0.0.9")
        draft = replace(
            VALID_LISTED,
            release_id=90,
            tag="v0.9.0",
            draft=True,
            immutable=False,
            published_at=None,
        )
        prerelease = replace(
            VALID_LISTED,
            release_id=91,
            tag="v0.8.0",
            prerelease=True,
            immutable=False,
            published_at=None,
        )
        validate_release_currency(VALID_RELEASE, (draft, prerelease, older, VALID_LISTED))
        newer = replace(VALID_LISTED, release_id=88, tag="v0.2.0")
        invalid = {
            "missing-candidate": (older,),
            "wrong-candidate-id": (replace(VALID_LISTED, release_id=78), older),
            "ambiguous-version": (VALID_LISTED, newer, replace(newer, release_id=89)),
            "ambiguous-release-id": (VALID_LISTED, replace(VALID_LISTED, tag="v0.0.9")),
            "superseded": (VALID_LISTED, newer),
            "non-immutable-newer": (VALID_LISTED, replace(newer, immutable=False)),
            "unpublished-newer": (VALID_LISTED, replace(newer, published_at=None)),
            "noncanonical-newer": (VALID_LISTED, replace(newer, tag="latest")),
        }
        for name, entries in invalid.items():
            with self.subTest(case=name):
                with self.assertRaises(ReleaseLaneError):
                    validate_release_currency(VALID_RELEASE, entries)

    def test_asset_policy_requires_exact_uploaded_sha256_assets(self) -> None:
        assets = _assets()
        self.assertEqual(validate_release_assets(assets, VERSION), _published_assets())
        invalid = {
            "missing": assets[:-1],
            "extra": (
                *assets,
                AssetRecord(1999, "extra.bin", "uploaded", 1, "sha256:" + "0" * 64),
            ),
            "unexpected-name": (replace(assets[0], name="unexpected.bin"), *assets[1:]),
            "duplicate-name": (assets[0], assets[0], *assets[2:]),
            "duplicate-id": (
                assets[0],
                replace(assets[1], asset_id=assets[0].asset_id),
                *assets[2:],
            ),
            "not-uploaded": (replace(assets[0], state="starter"), *assets[1:]),
            "missing-digest": (replace(assets[0], digest=None), *assets[1:]),
            "malformed-digest": (
                replace(assets[0], digest="sha256:" + "A" * 64),
                *assets[1:],
            ),
            "zero-size": (replace(assets[0], size=0), *assets[1:]),
        }
        for name, invalid_assets in invalid.items():
            with self.subTest(case=name):
                with self.assertRaises(ReleaseLaneError):
                    validate_release_assets(invalid_assets, VERSION)

    def test_snapshot_agreement_rejects_repository_release_and_asset_drift(self) -> None:
        require_snapshot_agreement(VALID_SNAPSHOT, VALID_SNAPSHOT)
        drifted_assets = (
            replace(VALID_SNAPSHOT.assets[0], digest="sha256:" + "0" * 64),
            *VALID_SNAPSHOT.assets[1:],
        )
        drifted = {
            "repository-id": replace(VALID_SNAPSHOT, repository_id=42),
            "repository-name": replace(VALID_SNAPSHOT, repository="other/repo"),
            "release": replace(
                VALID_SNAPSHOT, release=replace(VALID_RELEASE, source_sha=OTHER_SHA)
            ),
            "asset": replace(VALID_SNAPSHOT, assets=drifted_assets),
        }
        for name, snapshot in drifted.items():
            with self.subTest(case=name):
                with self.assertRaises(ReleaseLaneError):
                    require_snapshot_agreement(VALID_SNAPSHOT, snapshot)

    def test_receipt_round_trip_preserves_identity_and_rejects_tampering(self) -> None:
        data = receipt_to_bytes(VALID_SNAPSHOT)
        self.assertEqual(parse_receipt(data), VALID_SNAPSHOT)
        payload = json.loads(data.decode("utf-8"))
        self.assertEqual(payload["format"], "chameleon-homebrew-release-receipt-v1")
        damaged_cases = {
            "format": data.replace(
                b"chameleon-homebrew-release-receipt-v1", b"unsupported-receipt"
            ),
            "field": data.replace(b'"source_sha"', b'"unexpected_sha"'),
            "asset": data.replace(b'"SHA256SUMS"', b'"MISSING"'),
        }
        for name, damaged in damaged_cases.items():
            with self.subTest(case=name):
                self.assertNotEqual(damaged, data)
                with self.assertRaises(ReleaseLaneError):
                    parse_receipt(damaged)


if __name__ == "__main__":
    unittest.main()
