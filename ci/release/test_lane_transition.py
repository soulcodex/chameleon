"""Public release-lane tests for ID-bound attachment, retry, and publication."""

from __future__ import annotations

import hashlib
import unittest
from dataclasses import replace

from release_lane_api_records import AssetRecord
from test_lane_fixtures import (
    OTHER_SHA,
    RELEASE_ID,
    RUN_ID,
    SIGNED_FILES,
    create_signed_artifact,
    create_workspace,
)
from test_lane_helpers import cleanup_workspace, run_publish
from test_lane_stub_gh import PUBLISHED_AT, LaneState, StubGhClient, lane_assets, lane_state


class TransitionSetup(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)
        self.signed_dir, _ = create_signed_artifact(self.workspace)
        self.all_assets = lane_assets(SIGNED_FILES)
        self.sorted_names = sorted(SIGNED_FILES)


class AttachAndRetryTests(TransitionSetup):
    def test_prepare_attaches_only_missing_assets_and_stays_draft(self) -> None:
        existing = lane_assets(SIGNED_FILES, self.sorted_names[:2])
        stub = StubGhClient(lane_state(existing))
        result, outputs = run_publish(self.workspace, self.signed_dir, False, "outputs.txt", stub)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            outputs,
            {
                "published": "false",
                "noop": "false",
                "release_id": str(RELEASE_ID),
                "signed_artifact_id": "500",
                "source_run_id": str(RUN_ID),
            },
        )
        self.assertTrue(stub.release.draft)
        self.assertIsNone(stub.release.published_at)
        assets = {asset.name: asset for asset in stub.assets}
        self.assertEqual(set(assets), set(self.sorted_names))
        for prior in existing:
            self.assertEqual(assets[prior.name].asset_id, prior.asset_id)
            self.assertEqual(assets[prior.name].digest, prior.digest)
        uploads = stub.uploads
        self.assertEqual(sorted(upload.name for upload in uploads), self.sorted_names[2:])
        self.assertEqual(stub.patches, [])
        for upload in uploads:
            data = SIGNED_FILES[upload.name]
            self.assertEqual(upload.release_id, RELEASE_ID)
            self.assertGreater(upload.asset_id, 0)
            self.assertEqual(upload.size, len(data))
            self.assertEqual(upload.sha256, hashlib.sha256(data).hexdigest())

    def test_partial_upload_failure_retains_draft_and_retry_skips_existing(self) -> None:
        failed_name = self.sorted_names[1]
        stub = StubGhClient(lane_state(fail_upload=failed_name))
        failed, outputs = run_publish(self.workspace, self.signed_dir, True, "failed.txt", stub)
        self.assertNotEqual(failed.returncode, 0)
        self.assertEqual(outputs, {})
        self.assertNotIn("Traceback", failed.stderr)
        for expected in (
            f"release_id={RELEASE_ID}",
            "signed_artifact_id=500",
            f"source_run_id={RUN_ID}",
            f"asset={failed_name}",
        ):
            self.assertIn(expected, failed.stderr)
        self.assertTrue(stub.release.draft)
        self.assertIsNone(stub.release.published_at)
        self.assertEqual({asset.name for asset in stub.assets}, {self.sorted_names[0]})
        self.assertEqual(stub.patches, [])
        first_asset = stub.assets[0]

        retry_stub = StubGhClient(stub.snapshot())
        retried, outputs = run_publish(
            self.workspace, self.signed_dir, True, "retry.txt", retry_stub
        )
        self.assertEqual(retried.returncode, 0, retried.stderr)
        self.assertEqual((outputs["published"], outputs["noop"]), ("true", "false"))
        self.assertFalse(retry_stub.release.draft)
        self.assertIsNotNone(retry_stub.release.published_at)
        assets = {asset.name: asset for asset in retry_stub.assets}
        self.assertEqual(set(assets), set(self.sorted_names))
        self.assertEqual(assets[self.sorted_names[0]].asset_id, first_asset.asset_id)
        self.assertEqual(assets[self.sorted_names[0]].digest, first_asset.digest)
        self.assertEqual(
            sorted(upload.name for upload in retry_stub.uploads), self.sorted_names[1:]
        )
        self.assertTrue(
            all(upload.asset_id > first_asset.asset_id for upload in retry_stub.uploads)
        )
        self.assertEqual(retry_stub.patches, [RELEASE_ID])

    def test_publish_with_exact_existing_assets_patches_same_id_only(self) -> None:
        stub = StubGhClient(lane_state(self.all_assets))
        result, outputs = run_publish(self.workspace, self.signed_dir, True, "outputs.txt", stub)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((outputs["published"], outputs["noop"]), ("true", "false"))
        self.assertEqual((stub.release.release_id, stub.release.tag), (RELEASE_ID, "v0.1.0"))
        self.assertFalse(stub.release.draft)
        self.assertIsNotNone(stub.release.published_at)
        self.assertEqual(stub.assets, self.all_assets)
        self.assertEqual(stub.uploads, [])
        self.assertEqual(stub.patches, [RELEASE_ID])


class PublishedNoopTests(TransitionSetup):
    def test_published_same_identity_is_noop_and_drift_stops(self) -> None:
        base = lane_state(self.all_assets)
        published = replace(
            base,
            release=replace(base.release, draft=False, published_at=PUBLISHED_AT),
        )
        stub = StubGhClient(published)
        result, outputs = run_publish(self.workspace, self.signed_dir, True, "outputs.txt", stub)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            (outputs["published"], outputs["noop"], outputs["release_id"]),
            ("true", "true", str(RELEASE_ID)),
        )
        self.assertEqual((stub.uploads, stub.patches), ([], []))
        self.assertEqual((stub.release, stub.assets), (published.release, published.assets))

        extra = AssetRecord(999, "extra.txt", "uploaded", 1, "sha256:" + "d" * 64)
        changed = (replace(self.all_assets[0], digest="sha256:" + "e" * 64), *self.all_assets[1:])
        cases: dict[str, LaneState] = {
            "missing-asset": replace(published, assets=self.all_assets[:-1]),
            "extra-asset": replace(published, assets=(*self.all_assets, extra)),
            "changed-digest": replace(published, assets=changed),
            "missing-published-at": replace(
                published, release=replace(published.release, published_at=None)
            ),
            "tag-sha": replace(published, tag_ref=replace(published.tag_ref, sha=OTHER_SHA)),
            "main-sha": replace(published, main_ref=replace(published.main_ref, sha=OTHER_SHA)),
        }
        for name, state in cases.items():
            with self.subTest(case=name):
                stub = StubGhClient(state)
                result, outputs = run_publish(
                    self.workspace, self.signed_dir, True, f"{name}.txt", stub
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
                self.assertEqual((stub.uploads, stub.patches), ([], []))
                self.assertEqual((stub.release, stub.assets), (state.release, state.assets))


if __name__ == "__main__":
    unittest.main()
