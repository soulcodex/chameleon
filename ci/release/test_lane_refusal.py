"""Public release-lane tests for transition refusal before side effects."""

from __future__ import annotations

import json
import unittest
from dataclasses import replace

from release_lane_api_records import AssetRecord
from test_lane_fixtures import (
    OTHER_SHA,
    SIGNED_FILES,
    create_signed_artifact,
    create_workspace,
)
from test_lane_helpers import cleanup_workspace, run_publish
from test_lane_stub_gh import LaneState, StubGhClient, lane_assets, lane_state


class TransitionRefusalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)
        self.signed_dir, _ = create_signed_artifact(self.workspace)
        self.all_assets = lane_assets(SIGNED_FILES)

    def assert_refused_without_writes(
        self,
        name: str,
        state: LaneState,
        diagnostic: str,
        *,
        expect_reads: bool = True,
    ) -> None:
        stub = StubGhClient(state)
        result, outputs = run_publish(self.workspace, self.signed_dir, False, f"{name}.txt", stub)
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertIn(diagnostic, result.stderr)
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        self.assertEqual((stub.uploads, stub.patches), ([], []))
        self.assertEqual((stub.release, stub.assets), (state.release, state.assets))
        if expect_reads:
            self.assertTrue(stub.reads)
        else:
            self.assertEqual(stub.reads, [])

    def test_asset_conflicts_refuse_before_writes(self) -> None:
        first = self.all_assets[0]
        extra = AssetRecord(998, "extra.txt", "uploaded", 1, "sha256:" + "f" * 64)
        cases: dict[str, tuple[tuple[AssetRecord, ...], str]] = {
            "extra": (
                (*self.all_assets, extra),
                "release has more assets than the exact signed bundle",
            ),
            "duplicate": (
                (first, replace(first, asset_id=999), *self.all_assets[2:]),
                "release contains a duplicate asset",
            ),
            "starter": (
                (replace(first, state="open"), *self.all_assets[1:]),
                "release asset is not uploaded or is a starter",
            ),
            "missing-digest": (
                (replace(first, digest=None), *self.all_assets[1:]),
                "release asset is missing its server digest",
            ),
            "different-digest": (
                (replace(first, digest="sha256:" + "d" * 64), *self.all_assets[1:]),
                "release asset bytes do not match the signed bundle",
            ),
            "different-size": (
                (replace(first, size=first.size + 1), *self.all_assets[1:]),
                "release asset size does not match the signed bundle",
            ),
        }
        for name, (assets, diagnostic) in cases.items():
            with self.subTest(case=name):
                state = replace(lane_state(), assets=assets)
                self.assert_refused_without_writes(name, state, diagnostic)

    def test_tag_source_and_release_drift_refuse_before_writes(self) -> None:
        base = lane_state()
        cases: dict[str, tuple[LaneState, str]] = {
            "annotated-tag": (
                replace(base, tag_ref=replace(base.tag_ref, object_type="tag")),
                "release tag must be a lightweight commit tag",
            ),
            "tag-sha": (
                replace(base, tag_ref=replace(base.tag_ref, sha=OTHER_SHA)),
                "release tag does not point at the validated source",
            ),
            "main-sha": (
                replace(base, main_ref=replace(base.main_ref, sha=OTHER_SHA)),
                "current main ref does not match the validated source SHA",
            ),
            "release-tag": (
                replace(base, release=replace(base.release, tag="v0.2.0")),
                "GitHub release tag does not match",
            ),
            "prerelease": (
                replace(base, release=replace(base.release, prerelease=True)),
                "GitHub release is a prerelease",
            ),
            "draft-published-at": (
                replace(
                    base,
                    release=replace(base.release, published_at="2026-12-21T00:00:00Z"),
                ),
                "draft release has published_at set",
            ),
        }
        for name, (state, diagnostic) in cases.items():
            with self.subTest(case=name):
                self.assert_refused_without_writes(f"drift-{name}", state, diagnostic)

    def test_local_bundle_tamper_refuses_before_any_github_call(self) -> None:
        state = replace(lane_state(), assets=self.all_assets)
        (self.signed_dir / "bundle" / "SHA256SUMS").write_bytes(b"tampered\n")
        self.assert_refused_without_writes(
            "tampered",
            state,
            "artifact bundle files do not match the identity size and SHA256 records",
            expect_reads=False,
        )

    def test_identity_drift_refuses_before_writes(self) -> None:
        state = replace(lane_state(), assets=self.all_assets)
        identity_path = self.signed_dir / "identity.json"
        identity = json.loads(identity_path.read_text(encoding="utf-8"))
        identity["producer_run_attempt"] = 9
        identity_path.write_text(json.dumps(identity), encoding="utf-8")
        self.assert_refused_without_writes(
            "identity-attempt",
            state,
            "identity artifact name does not match identity fields",
            expect_reads=False,
        )


if __name__ == "__main__":
    unittest.main()
