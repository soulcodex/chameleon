"""Adapter outcome tests for canonical lightweight-tag source identity."""

from __future__ import annotations

import hashlib
import json
import unittest
from unittest import mock

import homebrew_github
from homebrew_github import SourceReleaseClient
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


def _json_bytes(value: object) -> bytes:
    return json.dumps(value).encode("utf-8")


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


def _asset_payloads() -> list[dict[str, object]]:
    return [
        {
            "id": asset.asset_id,
            "name": asset.name,
            "state": "uploaded",
            "size": asset.size,
            "digest": asset.digest,
        }
        for asset in _published_assets()
    ]


def _release(target_commitish: str) -> dict[str, object]:
    return {
        "id": RELEASE_ID,
        "tag_name": TAG,
        "target_commitish": target_commitish,
        "draft": False,
        "prerelease": False,
        "immutable": True,
        "published_at": PUBLISHED_AT,
    }


def _responses(
    *,
    target_commitish: str = "main",
    tag_type: str = "commit",
    tag_sha: str = SOURCE_SHA,
    commit_sha: str = SOURCE_SHA,
) -> dict[str, bytes]:
    release = _release(target_commitish)
    return {
        f"repos/{REPOSITORY}": _json_bytes({"id": REPOSITORY_ID, "full_name": REPOSITORY}),
        f"repos/{REPOSITORY}/git/ref/tags/{TAG}": _json_bytes(
            {
                "ref": f"refs/tags/{TAG}",
                "object": {"type": tag_type, "sha": tag_sha},
            }
        ),
        f"repos/{REPOSITORY}/commits/{tag_sha}": _json_bytes({"sha": commit_sha}),
        f"repos/{REPOSITORY}/releases/tags/{TAG}": _json_bytes(release),
        f"repos/{REPOSITORY}/releases/{RELEASE_ID}": _json_bytes(release),
        f"repos/{REPOSITORY}/releases/{RELEASE_ID}/assets?per_page=100&page=1": _json_bytes(
            _asset_payloads()
        ),
        f"repos/{REPOSITORY}/releases?per_page=100&page=1": _json_bytes([release]),
    }


def _expected_snapshot() -> ReleaseSnapshot:
    release = PublishedRelease(
        RELEASE_ID, TAG, VERSION, SOURCE_SHA, False, False, True, PUBLISHED_AT
    )
    return ReleaseSnapshot(REPOSITORY_ID, REPOSITORY, release, _published_assets())


class FixedTransport:
    def __init__(self, responses: dict[str, bytes]) -> None:
        self._responses = responses

    def read_json(self, method: str, endpoint: str, extra: tuple[str, ...] = ()) -> bytes:
        del method, extra
        return self._responses[endpoint]


class TransportFactory:
    def __init__(self, transport: FixedTransport) -> None:
        self._transport = transport

    def from_environment(self, *, auth_variable: str) -> FixedTransport:
        del auth_variable
        return self._transport


class SourceReleaseClientTests(unittest.TestCase):
    def _read_snapshot(self, responses: dict[str, bytes]) -> ReleaseSnapshot:
        transport = FixedTransport(responses)
        with mock.patch.object(homebrew_github, "NativeGhTransport", TransportFactory(transport)):
            return SourceReleaseClient().read_snapshot(TAG)

    def test_read_snapshot_uses_lightweight_tag_sha_not_target_commitish(self) -> None:
        expected = _expected_snapshot()
        for name, target in (("branch", "main"), ("different-sha", OTHER_SHA)):
            with self.subTest(case=name):
                snapshot = self._read_snapshot(_responses(target_commitish=target))
                self.assertEqual(snapshot, expected)
                self.assertEqual(snapshot.release.source_sha, SOURCE_SHA)

    def test_read_snapshot_refuses_annotated_tag(self) -> None:
        with self.assertRaises(ReleaseLaneError) as caught:
            self._read_snapshot(_responses(tag_type="tag"))
        self.assertIn("lightweight commit tag", str(caught.exception))

    def test_read_snapshot_refuses_commit_lookup_mismatch(self) -> None:
        with self.assertRaises(ReleaseLaneError) as caught:
            self._read_snapshot(_responses(commit_sha=OTHER_SHA))
        self.assertIn("commit", str(caught.exception))


if __name__ == "__main__":
    unittest.main()
