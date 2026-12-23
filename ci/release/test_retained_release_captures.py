"""Public CLI tests for captured retained-release binding."""

from __future__ import annotations

import json
import unittest

from test_artifact_capture_fixtures import create_workspace
from test_lane_capture_fixtures import (
    commit_capture_payload,
    ref_capture_payload,
    release_capture_payload,
    repository_capture_payload,
    write_retained_release_captures,
)
from test_lane_fixtures import (
    OTHER_SHA,
    RELEASE_ID,
    REPOSITORY_ID,
    SIGNED_FILES,
    SOURCE_SHA,
    TAG,
    write_bundle_files,
)
from test_lane_helpers import (
    bind_signed_args,
    bind_unsigned_args,
    dist_files,
    verify_artifact_args,
)


class RetainedReleaseCaptureTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(self.workspace.cleanup)
        dist = self.workspace.root / "dist"
        write_bundle_files(dist, dist_files())
        unsigned_dir = self.workspace.root / "unsigned-artifact"
        result, _ = self.workspace.invoke(bind_unsigned_args(dist, unsigned_dir))
        if result.returncode != 0:
            raise RuntimeError(result.stderr)
        signature = self.workspace.root / "SHA256SUMS.sig"
        signature.write_bytes(SIGNED_FILES["SHA256SUMS.sig"])
        self.signed_dir = self.workspace.root / "signed-artifact"
        result, outputs = self.workspace.invoke(
            bind_signed_args(unsigned_dir, signature, self.signed_dir)
        )
        if result.returncode != 0:
            raise RuntimeError(result.stderr)
        self.artifact_name = outputs["artifact_name"]

    def test_verify_is_local_only_absent_and_binds_draft_or_published_captures(self) -> None:
        local, local_outputs = self.workspace.invoke(
            verify_artifact_args(self.signed_dir, self.artifact_name, "signed")
        )
        self.assertEqual(local.returncode, 0, local.stderr)
        expected = {
            "tag": TAG,
            "release_id": str(RELEASE_ID),
            "version": "0.1.0",
            "source_sha": SOURCE_SHA,
        }
        self.assertEqual(local_outputs, expected)
        write_retained_release_captures(self.workspace.captures)
        before = self.workspace.snapshot()
        draft, draft_outputs = self.workspace.invoke(
            verify_artifact_args(
                self.signed_dir,
                self.artifact_name,
                "signed",
                release_captures=self.workspace.captures,
            )
        )
        self.assertEqual(draft.returncode, 0, draft.stderr)
        self.assertEqual(draft_outputs, expected)
        self.assertEqual(self.workspace.snapshot(), before)
        write_retained_release_captures(
            self.workspace.captures,
            {
                "release.json": release_capture_payload(
                    draft=False, published_at="2026-12-21T00:00:00Z"
                )
            },
        )
        before = self.workspace.snapshot()
        published, published_outputs = self.workspace.invoke(
            verify_artifact_args(
                self.signed_dir,
                self.artifact_name,
                "signed",
                release_captures=self.workspace.captures,
            )
        )
        self.assertEqual(published.returncode, 0, published.stderr)
        self.assertEqual(published_outputs, expected)
        self.assertEqual(self.workspace.snapshot(), before)

    def test_verify_refuses_captured_release_predicates(self) -> None:
        published_at = "2026-12-21T00:00:00Z"
        cases: dict[str, dict[str, dict[str, object]]] = {
            "repository": {
                "repository.json": repository_capture_payload(repository_id=REPOSITORY_ID + 1)
            },
            "annotated-tag": {
                "tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}", object_type="tag")
            },
            "tag-source": {"tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}", sha=OTHER_SHA)},
            "commit-source": {"commit.json": commit_capture_payload(sha=OTHER_SHA)},
            "release-id": {"release.json": release_capture_payload(release_id=RELEASE_ID + 1)},
            "release-tag": {"release.json": release_capture_payload(tag="v0.9.0")},
            "prerelease": {"release.json": release_capture_payload(prerelease=True)},
            "draft-publication-time": {
                "release.json": release_capture_payload(published_at=published_at)
            },
            "published-missing-time": {"release.json": release_capture_payload(draft=False)},
        }
        for name, overrides in cases.items():
            with self.subTest(case=name):
                write_retained_release_captures(self.workspace.captures, overrides)
                before = self.workspace.snapshot()
                result, outputs = self.workspace.invoke(
                    verify_artifact_args(
                        self.signed_dir,
                        self.artifact_name,
                        "signed",
                        release_captures=self.workspace.captures,
                    )
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
                self.assertEqual(self.workspace.snapshot(), before)

    def test_verify_refuses_local_identity_capture_disagreement(self) -> None:
        write_retained_release_captures(self.workspace.captures)
        identity_path = self.signed_dir / "identity.json"
        payload = json.loads(identity_path.read_text(encoding="utf-8"))
        payload["release_id"] = RELEASE_ID + 1
        identity_path.write_text(json.dumps(payload), encoding="utf-8")
        result, outputs = self.workspace.invoke(
            verify_artifact_args(
                self.signed_dir,
                self.artifact_name,
                "signed",
                release_captures=self.workspace.captures,
            )
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})

    def test_verify_requires_release_capture_path_and_files(self) -> None:
        result, outputs = self.workspace.invoke(
            verify_artifact_args(
                self.signed_dir,
                self.artifact_name,
                "signed",
                release_captures=self.workspace.root / "absent-release-captures",
            )
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        for name in ("repository.json", "tag-ref.json", "commit.json", "release.json"):
            with self.subTest(case=f"missing-{name}"):
                write_retained_release_captures(self.workspace.captures)
                (self.workspace.captures / name).unlink()
                result, outputs = self.workspace.invoke(
                    verify_artifact_args(
                        self.signed_dir,
                        self.artifact_name,
                        "signed",
                        release_captures=self.workspace.captures,
                    )
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
