"""Public release-lane capture tests for staged attachment, retry, and publication."""

from __future__ import annotations

import unittest
from pathlib import Path

from test_lane_capture_fixtures import (
    asset_capture_payload,
    commit_capture_payload,
    lane_asset_payloads,
    ref_capture_payload,
    release_capture_payload,
    write_publish_captures,
)
from test_lane_fixtures import (
    OTHER_SHA,
    RELEASE_ID,
    SIGNED_FILES,
    TAG,
    create_signed_artifact,
    create_workspace,
)
from test_lane_helpers import cleanup_workspace, run_publish

PUBLISHED_AT = "2026-12-21T00:00:00Z"


def _snapshot(directory: Path) -> dict[str, bytes]:
    return {path.name: path.read_bytes() for path in sorted(directory.iterdir())}


def _uploaded_payloads(
    before: list[dict[str, object]],
    missing: list[str],
    *,
    start_id: int = 900,
) -> list[dict[str, object]]:
    return [
        *before,
        *(
            asset_capture_payload(name, asset_id=start_id + index)
            for index, name in enumerate(missing)
        ),
    ]


class TransitionSetup(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)
        self.signed_dir, _ = create_signed_artifact(self.workspace)
        self.all_assets = lane_asset_payloads()
        self.sorted_names = sorted(SIGNED_FILES)

    def _captures(self, name: str) -> Path:
        return self.workspace.root / name

    def _assert_outputs(self, outputs: dict[str, str], action: str) -> None:
        self.assertEqual(outputs["action"], action)
        self.assertEqual(outputs["release_id"], str(RELEASE_ID))
        self.assertEqual(outputs["signed_artifact_id"], "500")
        self.assertEqual(outputs["source_run_id"], "9001")


class AttachAndRetryTests(TransitionSetup):
    def test_plan_identifies_missing_assets_and_staged_upload_preserves_existing(self) -> None:
        existing = lane_asset_payloads(names=self.sorted_names[:2])
        before = self._captures("before")
        write_publish_captures(before, assets=existing)
        before_bytes = _snapshot(before)
        planned, outputs = run_publish(self.workspace, self.signed_dir, "before", before)
        self.assertEqual(planned.returncode, 0, planned.stderr)
        self._assert_outputs(outputs, "publish")
        self.assertEqual(outputs["published"], "false")
        self.assertEqual(outputs["missing_assets"], " ".join(self.sorted_names[2:]))
        self.assertEqual(outputs["missing_checksum"], "false")
        self.assertEqual(outputs["missing_signature"], "false")
        for slug in ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64"):
            self.assertEqual(outputs[f"missing_{slug}"], "true")
        self.assertEqual(_snapshot(before), before_bytes)

        attached_assets = _uploaded_payloads(existing, self.sorted_names[2:])
        attached = self._captures("attached")
        write_publish_captures(attached, assets=attached_assets)
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "attached", attached, previous=before
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self._assert_outputs(outputs, "attached")

        pre = self._captures("pre")
        write_publish_captures(pre, assets=attached_assets)
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "pre", pre, previous=attached
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self._assert_outputs(outputs, "prepublish")

        published = self._captures("published")
        write_publish_captures(
            published, assets=attached_assets, draft=False, published_at=PUBLISHED_AT
        )
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "published", published, previous=pre
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self._assert_outputs(outputs, "published")
        self.assertEqual((outputs["published"], outputs["noop"]), ("true", "false"))

    def test_partial_upload_failure_retains_draft_and_retry_skips_existing(self) -> None:
        first_name = self.sorted_names[0]
        first_asset = asset_capture_payload(first_name, asset_id=800)
        before = self._captures("before")
        write_publish_captures(before, assets=[first_asset])
        result, outputs = run_publish(self.workspace, self.signed_dir, "before", before)
        self.assertEqual(result.returncode, 0, result.stderr)
        remaining = self.sorted_names[1:]
        self.assertEqual(outputs["missing_assets"], " ".join(remaining))

        incomplete = self._captures("incomplete")
        write_publish_captures(incomplete, assets=[first_asset])
        incomplete_bytes = _snapshot(incomplete)
        failed, failed_outputs = run_publish(
            self.workspace, self.signed_dir, "attached", incomplete, previous=before
        )
        self.assertNotEqual(failed.returncode, 0)
        self.assertTrue(failed.stderr.strip())
        self.assertNotIn("Traceback", failed.stderr)
        self.assertIn(f"release_id={RELEASE_ID}", failed.stderr)
        self.assertIn("signed_artifact_id=500", failed.stderr)
        self.assertEqual(failed_outputs, {})
        self.assertEqual(_snapshot(incomplete), incomplete_bytes)

        attached_assets = [
            first_asset,
            *(
                asset_capture_payload(name, asset_id=900 + index)
                for index, name in enumerate(remaining)
            ),
        ]
        attached = self._captures("retry-attached")
        write_publish_captures(attached, assets=attached_assets)
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "attached", attached, previous=before
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        pre = self._captures("retry-pre")
        write_publish_captures(pre, assets=attached_assets)
        result, _ = run_publish(self.workspace, self.signed_dir, "pre", pre, previous=attached)
        self.assertEqual(result.returncode, 0, result.stderr)
        published = self._captures("retry-published")
        write_publish_captures(
            published, assets=attached_assets, draft=False, published_at=PUBLISHED_AT
        )
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "published", published, previous=pre
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((outputs["published"], outputs["noop"]), ("true", "false"))
        assets = {item["name"]: item for item in attached_assets}
        self.assertEqual(assets[first_name]["id"], 800)
        self.assertEqual(assets[first_name]["digest"], first_asset["digest"])

    def test_draft_with_exact_existing_assets_publishes_without_uploads(self) -> None:
        before = self._captures("before-full")
        write_publish_captures(before, assets=self.all_assets)
        result, outputs = run_publish(self.workspace, self.signed_dir, "before", before)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["action"], "publish")
        self.assertEqual(outputs["missing_assets"], "")
        for key, value in outputs.items():
            if key.startswith("missing_") and key != "missing_assets":
                self.assertEqual(value, "false", key)
        pre = self._captures("pre-full")
        write_publish_captures(pre, assets=self.all_assets)
        result, outputs = run_publish(self.workspace, self.signed_dir, "pre", pre, previous=before)
        self.assertEqual(result.returncode, 0, result.stderr)
        self._assert_outputs(outputs, "prepublish")
        published = self._captures("published-full")
        write_publish_captures(
            published, assets=self.all_assets, draft=False, published_at=PUBLISHED_AT
        )
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "published", published, previous=pre
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual((outputs["published"], outputs["noop"]), ("true", "false"))


class PublishedNoopTests(TransitionSetup):
    def test_published_same_identity_is_noop_and_requires_complete_assets(self) -> None:
        published = self._captures("published")
        write_publish_captures(
            published, assets=self.all_assets, draft=False, published_at=PUBLISHED_AT
        )
        before = _snapshot(published)
        result, outputs = run_publish(self.workspace, self.signed_dir, "before", published)
        self.assertEqual(result.returncode, 0, result.stderr)
        self._assert_outputs(outputs, "noop")
        self.assertEqual((outputs["published"], outputs["noop"]), ("true", "true"))
        self.assertEqual(outputs["missing_assets"], "")
        self.assertEqual(_snapshot(published), before)

        extra = asset_capture_payload("extra.txt", asset_id=999, content=b"extra")
        changed = ({**self.all_assets[0], "digest": "sha256:" + "e" * 64}, *self.all_assets[1:])
        cases: dict[str, tuple[list[dict[str, object]], dict[str, object], str]] = {
            "missing-asset": (
                self.all_assets[:-1],
                {"release.json": release_capture_payload(draft=False, published_at=PUBLISHED_AT)},
                "published release is missing signed assets",
            ),
            "extra-asset": (
                [*self.all_assets, extra],
                {"release.json": release_capture_payload(draft=False, published_at=PUBLISHED_AT)},
                "release has more assets than the exact signed bundle",
            ),
            "changed-digest": (
                list(changed),
                {"release.json": release_capture_payload(draft=False, published_at=PUBLISHED_AT)},
                "release asset bytes do not match the signed bundle",
            ),
            "missing-published-at": (
                self.all_assets,
                {"release.json": release_capture_payload(draft=False)},
                "release publication is incomplete or drifted",
            ),
            "tag-sha": (
                self.all_assets,
                {
                    "tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}", sha=OTHER_SHA),
                    "release.json": release_capture_payload(draft=False, published_at=PUBLISHED_AT),
                },
                "release tag does not point at the validated source",
            ),
            "commit-sha": (
                self.all_assets,
                {
                    "commit.json": commit_capture_payload(sha=OTHER_SHA),
                    "release.json": release_capture_payload(draft=False, published_at=PUBLISHED_AT),
                },
                "captured commit SHA does not match the validated source",
            ),
        }
        for name, (assets, overrides, diagnostic) in cases.items():
            with self.subTest(case=name):
                directory = self._captures(f"drift-{name}")
                write_publish_captures(directory, assets=assets, overrides=overrides)
                state_before = _snapshot(directory)
                result, outputs = run_publish(
                    self.workspace,
                    self.signed_dir,
                    "before",
                    directory,
                    output_name=f"{name}.txt",
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertIn(diagnostic, result.stderr)
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
                self.assertEqual(_snapshot(directory), state_before)

    def test_asset_id_drift_before_and_during_publication_refuses(self) -> None:
        attached_assets = self.all_assets
        attached = self._captures("attached")
        write_publish_captures(attached, assets=attached_assets)
        drifted_assets = [{**attached_assets[0], "id": 950}, *attached_assets[1:]]
        drifted_pre = self._captures("drifted-pre")
        write_publish_captures(drifted_pre, assets=drifted_assets)
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "pre", drifted_pre, previous=attached
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("release asset IDs drifted immediately before publication", result.stderr)
        self.assertEqual(outputs, {})

        pre = self._captures("pre")
        write_publish_captures(pre, assets=attached_assets)
        drifted_published = self._captures("drifted-published")
        write_publish_captures(
            drifted_published,
            assets=drifted_assets,
            draft=False,
            published_at=PUBLISHED_AT,
        )
        result, outputs = run_publish(
            self.workspace, self.signed_dir, "published", drifted_published, previous=pre
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("release asset IDs drifted during publication", result.stderr)
        self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
