"""Public release-lane tests for capture-based refusal before publication."""

from __future__ import annotations

import json
import unittest
from pathlib import Path

from test_lane_capture_fixtures import (
    asset_capture_payload,
    commit_capture_payload,
    lane_asset_payloads,
    ref_capture_payload,
    release_capture_payload,
    repository_capture_payload,
    write_publish_captures,
)
from test_lane_fixtures import (
    OTHER_SHA,
    RELEASE_ID,
    REPOSITORY_ID,
    TAG,
    create_signed_artifact,
    create_workspace,
)
from test_lane_helpers import cleanup_workspace, run_publish


def _snapshot(directory: Path) -> dict[str, bytes]:
    return {path.name: path.read_bytes() for path in sorted(directory.iterdir())}


class TransitionRefusalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)
        self.signed_dir, _ = create_signed_artifact(self.workspace)
        self.all_assets = lane_asset_payloads()
        self.base_overrides: dict[str, object] = {}

    def assert_refused_without_writes(
        self,
        name: str,
        diagnostic: str,
        *,
        assets: list[dict[str, object]] | None = None,
        overrides: dict[str, object] | None = None,
    ) -> None:
        captures = self.workspace.root / f"captures-{name}"
        documents = self.base_overrides if overrides is None else overrides
        write_publish_captures(captures, assets=assets, overrides=documents)
        before = _snapshot(captures)
        result, outputs = run_publish(
            self.workspace,
            self.signed_dir,
            "before",
            captures,
            output_name=f"{name}.txt",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertIn(diagnostic, result.stderr)
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        self.assertEqual(_snapshot(captures), before)

    def test_asset_conflicts_refuse_before_writes(self) -> None:
        first = self.all_assets[0]
        extra = asset_capture_payload("extra.txt", asset_id=998, content=b"extra")
        first_size = first["size"]
        if not isinstance(first_size, int):
            raise TypeError("fixture asset size must be an integer")
        cases: dict[str, tuple[list[dict[str, object]], str]] = {
            "extra": (
                [*self.all_assets, extra],
                "release has more assets than the exact signed bundle",
            ),
            "duplicate": (
                [first, {**first, "id": 999}, *self.all_assets[2:]],
                "release contains a duplicate asset",
            ),
            "starter": (
                [{**first, "state": "open"}, *self.all_assets[1:]],
                "release asset is not uploaded or is a starter",
            ),
            "missing-digest": (
                [{**first, "digest": None}, *self.all_assets[1:]],
                "release asset is missing its server digest",
            ),
            "different-digest": (
                [{**first, "digest": "sha256:" + "d" * 64}, *self.all_assets[1:]],
                "release asset bytes do not match the signed bundle",
            ),
            "different-size": (
                [{**first, "size": first_size + 1}, *self.all_assets[1:]],
                "release asset size does not match the signed bundle",
            ),
        }
        for name, (assets, diagnostic) in cases.items():
            with self.subTest(case=name):
                self.assert_refused_without_writes(f"asset-{name}", diagnostic, assets=assets)

    def test_tag_source_release_and_commit_drift_refuse_before_writes(self) -> None:
        cases: dict[str, tuple[dict[str, object], str]] = {
            "main-sha": (
                {"main-ref.json": ref_capture_payload("refs/heads/main", sha=OTHER_SHA)},
                "current main ref does not match the validated source SHA",
            ),
            "annotated-tag": (
                {"tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}", object_type="tag")},
                "release tag must be a lightweight commit tag",
            ),
            "tag-sha": (
                {"tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}", sha=OTHER_SHA)},
                "release tag does not point at the validated source",
            ),
            "commit-sha": (
                {"commit.json": commit_capture_payload(sha=OTHER_SHA)},
                "captured commit SHA does not match the validated source",
            ),
            "repository": (
                {"repository.json": repository_capture_payload(repository_id=REPOSITORY_ID + 1)},
                "GitHub repository identity does not match the fixed repository",
            ),
            "release-tag": (
                {"release.json": release_capture_payload(tag="v0.2.0")},
                "GitHub release tag does not match",
            ),
            "prerelease": (
                {"release.json": release_capture_payload(prerelease=True)},
                "GitHub release is a prerelease",
            ),
            "draft-published-at": (
                {"release.json": release_capture_payload(published_at="2026-12-21T00:00:00Z")},
                "draft release has published_at set",
            ),
            "release-id": (
                {"release.json": release_capture_payload(release_id=RELEASE_ID + 1)},
                "GitHub release ID does not match",
            ),
        }
        for name, (overrides, diagnostic) in cases.items():
            with self.subTest(case=name):
                self.assert_refused_without_writes(f"drift-{name}", diagnostic, overrides=overrides)

    def test_local_bundle_tamper_refuses_before_any_capture_read(self) -> None:
        (self.signed_dir / "bundle" / "SHA256SUMS").write_bytes(b"tampered\n")
        self.assert_refused_without_writes(
            "tampered",
            "artifact bundle files do not match the identity size and SHA256 records",
        )

    def test_identity_drift_refuses_before_any_capture_read(self) -> None:
        identity_path = self.signed_dir / "identity.json"
        identity = json.loads(identity_path.read_text(encoding="utf-8"))
        identity["producer_run_attempt"] = 9
        identity_path.write_text(json.dumps(identity), encoding="utf-8")
        self.assert_refused_without_writes(
            "identity-attempt",
            "identity artifact name does not match identity fields",
        )


if __name__ == "__main__":
    unittest.main()
