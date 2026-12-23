"""Public release-lane GhClient request and response admission tests."""

from __future__ import annotations

import json
import tempfile
import unittest
from pathlib import Path
from unittest import mock

import release_lane_gh
from release_lane_api_records import AssetRecord, RefRecord, ReleaseRecord
from release_lane_gh import GhClient
from release_lane_records import ReleaseLaneError

REPOSITORY = "soulcodex/chameleon"
TAG = "v0.1.0"
SOURCE_SHA = "1" * 40
RELEASE_ID = 77
ASSET_DIGEST = "sha256:" + "a" * 64


def _json(value: object) -> bytes:
    return json.dumps(value).encode("utf-8")


class RecordingTransport:
    def __init__(self, responses: list[bytes]) -> None:
        self.responses = list(responses)
        self.calls: list[tuple[str, str, tuple[str, ...]]] = []

    def read_json(self, method: str, endpoint: str, extra: tuple[str, ...] = ()) -> bytes:
        self.calls.append((method, endpoint, extra))
        return self.responses.pop(0)

    def run_silent(self, method: str, endpoint: str, extra: tuple[str, ...] = ()) -> None:
        self.calls.append((method, endpoint, extra))


class TransportFactory:
    def __init__(self, transport: RecordingTransport) -> None:
        self._transport = transport
        self.auth_variable: str | None = None

    def from_environment(self, *, auth_variable: str) -> RecordingTransport:
        self.auth_variable = auth_variable
        return self._transport


def _client(
    responses: list[bytes],
) -> tuple[GhClient, RecordingTransport, TransportFactory]:
    transport = RecordingTransport(responses)
    factory = TransportFactory(transport)
    with mock.patch.object(release_lane_gh, "NativeGhTransport", factory):
        client = GhClient()
    return client, transport, factory


class GhClientReadTests(unittest.TestCase):
    def test_fixed_ref_release_and_asset_requests(self) -> None:
        responses = [
            _json({"ref": "refs/heads/main", "object": {"type": "commit", "sha": SOURCE_SHA}}),
            _json({"ref": f"refs/tags/{TAG}", "object": {"type": "commit", "sha": SOURCE_SHA}}),
            _json(
                {
                    "id": RELEASE_ID,
                    "tag_name": TAG,
                    "draft": True,
                    "prerelease": False,
                    "published_at": None,
                }
            ),
            _json(
                [
                    {
                        "id": 900,
                        "name": "SHA256SUMS",
                        "state": "uploaded",
                        "size": 24,
                        "digest": ASSET_DIGEST,
                    }
                ]
            ),
        ]
        client, transport, factory = _client(responses)
        self.assertEqual(factory.auth_variable, "GH_TOKEN")
        self.assertEqual(client.get_main_ref(), RefRecord("refs/heads/main", "commit", SOURCE_SHA))
        self.assertEqual(
            client.get_tag_ref(TAG), RefRecord(f"refs/tags/{TAG}", "commit", SOURCE_SHA)
        )
        self.assertEqual(
            client.get_release(RELEASE_ID), ReleaseRecord(RELEASE_ID, TAG, True, False, None)
        )
        self.assertEqual(
            client.list_release_assets(RELEASE_ID),
            (AssetRecord(900, "SHA256SUMS", "uploaded", 24, ASSET_DIGEST),),
        )
        self.assertEqual(
            transport.calls,
            [
                ("GET", f"repos/{REPOSITORY}/git/ref/heads/main", ()),
                ("GET", f"repos/{REPOSITORY}/git/ref/tags/{TAG}", ()),
                ("GET", f"repos/{REPOSITORY}/releases/{RELEASE_ID}", ()),
                (
                    "GET",
                    f"repos/{REPOSITORY}/releases/{RELEASE_ID}/assets?per_page=100&page=1",
                    (),
                ),
            ],
        )

    def test_wrong_requested_ref_response_refuses(self) -> None:
        response = _json(
            {"ref": "refs/tags/other", "object": {"type": "commit", "sha": SOURCE_SHA}}
        )
        client, transport, factory = _client([response])
        self.assertEqual(factory.auth_variable, "GH_TOKEN")
        with self.assertRaises(ReleaseLaneError) as caught:
            client.get_tag_ref(TAG)
        self.assertIn("GitHub ref name does not match the requested ref", str(caught.exception))
        self.assertEqual(
            transport.calls,
            [("GET", f"repos/{REPOSITORY}/git/ref/tags/{TAG}", ())],
        )


class GhClientWriteTests(unittest.TestCase):
    def test_patch_draft_and_upload_target_fixed_repository(self) -> None:
        client, transport, factory = _client([])
        self.assertEqual(factory.auth_variable, "GH_TOKEN")
        upload_endpoint = (
            f"https://uploads.github.com/repos/{REPOSITORY}"
            f"/releases/{RELEASE_ID}/assets?name=asset.bin"
        )
        with tempfile.TemporaryDirectory() as raw:
            path = Path(raw) / "asset.bin"
            path.write_bytes(b"\x00fixture asset bytes\xff")
            client.patch_release_draft(RELEASE_ID)
            client.upload_release_asset(RELEASE_ID, "asset.bin", path)
            self.assertEqual(path.read_bytes(), b"\x00fixture asset bytes\xff")
            self.assertEqual(
                transport.calls,
                [
                    (
                        "PATCH",
                        f"repos/{REPOSITORY}/releases/{RELEASE_ID}",
                        ("--field", "draft=false"),
                    ),
                    (
                        "POST",
                        upload_endpoint,
                        (
                            "--header",
                            "Content-Type: application/octet-stream",
                            "--input",
                            str(path),
                        ),
                    ),
                ],
            )


if __name__ == "__main__":
    unittest.main()
