"""Public fixed-tap HomebrewTapClient request and admission tests."""

from __future__ import annotations

import base64
import json
import unittest
from dataclasses import dataclass
from pathlib import Path
from typing import cast
from unittest import mock

import homebrew_tap_github
from homebrew_tap_github import HomebrewTapClient
from release_lane_records import ReleaseLaneError

TAP_REPOSITORY = "soulcodex/homebrew-tap"
BASE_TREE = "a" * 40
PARENT = "b" * 40
BLOB_SHA = "c" * 40
TREE_SHA = "d" * 40
COMMIT_SHA = "e" * 40
OTHER_COMMIT_SHA = "2" * 40
MERGE_SHA = "f" * 40
HEAD_SHA = "4" * 40
MESSAGE = "chore(formula): fixture candidate"
BRANCH = "chameleon-fixture-0.1.0"
CONTENT = b'class Chameleon < Formula\n  desc "fixture bytes"\nend\n'


def _json(value: object) -> bytes:
    return json.dumps(value).encode("utf-8")


def _read_payload(path: Path) -> dict[str, object]:
    parsed = json.loads(path.read_text(encoding="utf-8"))
    return cast("dict[str, object]", parsed)


@dataclass(frozen=True)
class TapCall:
    method: str
    endpoint: str
    payload: dict[str, object] | None


class RecordingTransport:
    def __init__(self, responses: list[bytes]) -> None:
        self.responses = list(responses)
        self.calls: list[TapCall] = []

    def read_json(self, method: str, endpoint: str, extra: tuple[str, ...] = ()) -> bytes:
        payload: dict[str, object] | None = None
        if "--input" in extra:
            payload = _read_payload(Path(extra[extra.index("--input") + 1]))
        self.calls.append(TapCall(method, endpoint, payload))
        return self.responses.pop(0)


class TransportFactory:
    def __init__(self, transport: RecordingTransport) -> None:
        self._transport = transport
        self.auth_variable: str | None = None

    def from_environment(self, *, auth_variable: str) -> RecordingTransport:
        self.auth_variable = auth_variable
        return self._transport


def _client(
    responses: list[bytes],
) -> tuple[HomebrewTapClient, RecordingTransport, TransportFactory]:
    transport = RecordingTransport(responses)
    factory = TransportFactory(transport)
    with mock.patch.object(homebrew_tap_github, "NativeGhTransport", factory):
        client = HomebrewTapClient()
    return client, transport, factory


def _requests(transport: RecordingTransport) -> list[tuple[str, str, dict[str, object] | None]]:
    return [(call.method, call.endpoint, call.payload) for call in transport.calls]


class HomebrewTapClientTests(unittest.TestCase):
    def test_create_commit_emits_single_0644_formula_blob_with_parent(self) -> None:
        client, transport, factory = _client(
            [_json({"sha": BLOB_SHA}), _json({"sha": TREE_SHA}), _json({"sha": COMMIT_SHA})]
        )
        self.assertEqual(factory.auth_variable, "GH_TOKEN")
        expected_content = base64.b64encode(CONTENT).decode("ascii")
        self.assertEqual(
            client.create_commit(BASE_TREE, PARENT, CONTENT, MESSAGE),
            COMMIT_SHA,
        )
        self.assertEqual(
            _requests(transport),
            [
                (
                    "POST",
                    f"repos/{TAP_REPOSITORY}/git/blobs",
                    {"content": expected_content, "encoding": "base64"},
                ),
                (
                    "POST",
                    f"repos/{TAP_REPOSITORY}/git/trees",
                    {
                        "base_tree": BASE_TREE,
                        "tree": [
                            {
                                "path": "Formula/chameleon.rb",
                                "mode": "100644",
                                "type": "blob",
                                "sha": BLOB_SHA,
                            }
                        ],
                    },
                ),
                (
                    "POST",
                    f"repos/{TAP_REPOSITORY}/git/commits",
                    {"message": MESSAGE, "tree": TREE_SHA, "parents": [PARENT]},
                ),
            ],
        )

    def test_create_branch_ref_wrong_readback_refuses(self) -> None:
        response = _json(
            {
                "ref": f"refs/heads/{BRANCH}",
                "object": {"type": "commit", "sha": OTHER_COMMIT_SHA},
            }
        )
        client, transport, _ = _client([response])
        with self.assertRaises(ReleaseLaneError) as caught:
            client.create_branch_ref(BRANCH, COMMIT_SHA)
        self.assertIn(
            "created tap branch ref does not match the candidate commit",
            str(caught.exception),
        )
        self.assertEqual(
            _requests(transport),
            [
                (
                    "POST",
                    f"repos/{TAP_REPOSITORY}/git/refs",
                    {"ref": f"refs/heads/{BRANCH}", "sha": COMMIT_SHA},
                )
            ],
        )

    def test_merge_pull_request_binds_admitted_head_and_returns_parsed_result(self) -> None:
        response = _json({"merged": True, "sha": MERGE_SHA, "message": "squash merged"})
        client, transport, _ = _client([response])
        result = client.merge_pull_request(12, HEAD_SHA)
        self.assertEqual(
            (result.merged, result.sha, result.message),
            (True, MERGE_SHA, "squash merged"),
        )
        self.assertEqual(
            _requests(transport),
            [
                (
                    "PUT",
                    f"repos/{TAP_REPOSITORY}/pulls/12/merge",
                    {"merge_method": "squash", "sha": HEAD_SHA},
                )
            ],
        )


if __name__ == "__main__":
    unittest.main()
