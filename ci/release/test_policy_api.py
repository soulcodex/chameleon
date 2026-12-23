"""Consumed GitHub API boundary integrity and pagination cases."""

from __future__ import annotations

import base64
import unittest
from collections.abc import Mapping

from release_policy_github import GitHubAPI
from release_policy_types import ReleasePolicyError
from test_policy_fixtures import (
    AUTH_VALUE,
    FIXTURE_OVERSIZED_BLOB_SIZE,
    FIXTURE_REPOSITORY_ID,
    FakeTransport,
    ResponseValue,
    blob_sha,
    blob_url,
    commit_url,
    file_record,
    files_url,
    json_response,
    pull_url,
    raw_response,
    tree_url,
)


def _file_records(count: int, start: int = 0) -> list[dict[str, object]]:
    return [
        file_record(f"src/{index}.go", "added", f"file-{index}".encode())
        for index in range(start, start + count)
    ]


def _link(url: str) -> str:
    return f'<{url}>; rel="next"'


def _blob_payload(sha: str, content: bytes) -> dict[str, object]:
    return {
        "sha": sha,
        "size": len(content),
        "encoding": "base64",
        "content": base64.b64encode(content).decode("ascii") + "\n",
    }


class ReleasePolicyApiTests(unittest.TestCase):
    def _api(self, responses: Mapping[str, ResponseValue]) -> GitHubAPI:
        return GitHubAPI(AUTH_VALUE, FakeTransport(responses))

    def test_http_json_and_pull_shape_fail_closed(self) -> None:
        with self.assertRaises(ReleasePolicyError):
            GitHubAPI("")
        api = self._api({pull_url(7): raw_response(b"{}", status=500)})
        with self.assertRaises(ReleasePolicyError):
            api.get_pull(7)
        duplicate = b'{"number":7,"number":7}'
        api = self._api({pull_url(7): raw_response(duplicate)})
        with self.assertRaises(ReleasePolicyError):
            api.get_pull(7)
        missing = json_response({"number": 7})
        api = self._api({pull_url(7): missing})
        with self.assertRaises(ReleasePolicyError):
            api.get_pull(7)

    def test_commit_and_tree_lookup_and_integrity_rejections(self) -> None:
        commit = "a" * 40
        tree = "b" * 40
        path = tree_url(tree)
        valid = {
            commit_url(commit): json_response({"sha": commit, "tree": {"sha": tree}}),
            path: json_response(
                {
                    "sha": tree,
                    "truncated": False,
                    "tree": [
                        {
                            "path": "install.sh",
                            "mode": "100644",
                            "type": "blob",
                            "sha": blob_sha(b"x"),
                            "size": 1,
                        }
                    ],
                }
            ),
        }
        snapshot = self._api(valid).get_commit_tree(commit)
        self.assertEqual(snapshot.sha, tree)
        self.assertEqual(snapshot.entries[0].path, "install.sh")
        bad_commit = {commit_url(commit): json_response({"sha": "c" * 40, "tree": {"sha": tree}})}
        with self.assertRaises(ReleasePolicyError):
            self._api(bad_commit).get_commit_tree(commit)
        cases: tuple[dict[str, object], ...] = (
            {"sha": tree, "truncated": True, "tree": []},
            {"sha": "d" * 40, "truncated": False, "tree": []},
            {
                "sha": tree,
                "truncated": False,
                "tree": [
                    {"path": "a", "mode": "100644", "type": "blob", "sha": "e" * 40},
                    {"path": "a", "mode": "100644", "type": "blob", "sha": "f" * 40},
                ],
            },
            {
                "sha": tree,
                "truncated": False,
                "tree": [
                    {
                        "path": "install.sh",
                        "mode": "100644",
                        "type": "blob",
                        "sha": blob_sha(b"oversized"),
                        "size": FIXTURE_OVERSIZED_BLOB_SIZE,
                    }
                ],
            },
            {
                "sha": tree,
                "truncated": False,
                "tree": [{"path": "window", "mode": "100644", "type": "blob", "sha": "bad"}],
            },
        )
        for payload in cases:
            with self.subTest(payload=payload):
                responses = {
                    commit_url(commit): json_response({"sha": commit, "tree": {"sha": tree}}),
                    path: json_response(payload),
                }
                with self.assertRaises(ReleasePolicyError):
                    self._api(responses).get_commit_tree(commit)

    def test_blob_decoding_and_integrity_rejections(self) -> None:
        content = b"#!/bin/sh\n"
        sha = blob_sha(content)
        api = self._api({blob_url(sha): json_response(_blob_payload(sha, content))})
        self.assertEqual(api.get_blob(sha), content)
        base_payload = _blob_payload(sha, content)
        cases: tuple[dict[str, object], ...] = (
            {**base_payload, "size": FIXTURE_OVERSIZED_BLOB_SIZE},
            {**base_payload, "encoding": "utf-8"},
            {**base_payload, "content": "not-base64!"},
            {**base_payload, "size": len(content) + 1},
            {**base_payload, "sha": "f" * 40},
        )
        for payload in cases:
            with self.subTest(payload=payload):
                api = self._api({blob_url(sha): json_response(payload)})
                with self.assertRaises(ReleasePolicyError):
                    api.get_blob(sha)

    def test_pull_files_follows_validated_numeric_repository_next_link(self) -> None:
        page1 = _file_records(100)
        page2 = _file_records(1, start=100)
        next_url = f"https://api.github.com/repositories/{FIXTURE_REPOSITORY_ID}/pulls/7/files?per_page=100&page=2"
        responses: dict[str, ResponseValue] = {
            files_url(7, 1): json_response(page1, {"Link": f'<{next_url}>; rel="next"'}),
            next_url: json_response(page2),
        }
        files = self._api(responses).list_pull_files(7, FIXTURE_REPOSITORY_ID)
        self.assertEqual(len(files), 101)
        self.assertEqual(files[-1].filename, "src/100.go")

    def test_pull_files_rejects_malformed_or_unsafe_links(self) -> None:
        page1 = _file_records(100)
        files_path = "/repos/soulcodex/chameleon/pulls/7/files"
        origin = "https://api.github.com"
        good_query = "?per_page=100&page=2"
        bad_links = (
            _link("https://evil.example" + files_path + good_query),
            _link(origin + "/repos/soulcodex/chameleon/pulls/7/commits" + good_query),
            _link(files_url(7, 3)),
            _link(origin + files_path + "?per_page=50&page=2"),
            _link(origin + files_path + "?page=2&page=2"),
            _link(origin + files_path + good_query + "&extra=1"),
            "<https://api.github.com/broken",
            f'<{files_url(7, 2)}>; rel="next", <{files_url(7, 2)}>; rel="next"',
            _link(files_url(7, 2) + "#fragment"),
        )
        for link in bad_links:
            with self.subTest(link=link):
                responses: dict[str, ResponseValue] = {
                    files_url(7, 1): json_response(page1, {"Link": link})
                }
                with self.assertRaises(ReleasePolicyError):
                    self._api(responses).list_pull_files(7, FIXTURE_REPOSITORY_ID)

    def test_pull_files_rejects_incomplete_and_oversized_pages(self) -> None:
        next_url = files_url(7, 2)
        link = {"Link": f'<{next_url}>; rel="next"'}
        responses: dict[str, ResponseValue] = {
            files_url(7, 1): json_response(_file_records(1), link)
        }
        with self.assertRaises(ReleasePolicyError):
            self._api(responses).list_pull_files(7, FIXTURE_REPOSITORY_ID)
        oversized: dict[str, ResponseValue] = {files_url(7, 1): json_response(_file_records(101))}
        with self.assertRaises(ReleasePolicyError):
            self._api(oversized).list_pull_files(7, FIXTURE_REPOSITORY_ID)


if __name__ == "__main__":
    unittest.main()
