"""Public CLI tests for staged artifact metadata and producer-attempt captures."""

from __future__ import annotations

import unittest

from test_artifact_capture_fixtures import (
    ARTIFACT_DIGEST,
    ARTIFACT_ID,
    OTHER_SHA,
    RUN_ATTEMPT,
    RUN_ID,
    SOURCE_SHA,
    ArtifactCaptureWorkspace,
    artifact_payload,
    create_workspace,
    lane_artifact_name,
    run_payload,
    workflow_run_payload,
)


def _select_artifact_args(
    workspace: ArtifactCaptureWorkspace,
    *,
    metadata_only: bool = False,
    **overrides: str,
) -> list[str]:
    values = {
        "stage": "signed",
        "artifact-id": str(ARTIFACT_ID),
        "source-run-id": str(RUN_ID),
        "source-sha": SOURCE_SHA,
        "expected-digest": ARTIFACT_DIGEST,
        "captures": str(workspace.captures),
    }
    values.update(overrides)
    arguments = ["select-artifact"]
    if metadata_only:
        arguments.append("--metadata-only")
    for key, value in values.items():
        arguments.extend([f"--{key}", value])
    return arguments


class ArtifactMetadataTests(unittest.TestCase):
    def setUp(self) -> None:
        workspace = create_workspace()
        self.addCleanup(workspace.cleanup)
        workspace.write_artifact()
        self.workspace = workspace

    def test_metadata_only_accepts_exact_artifact_capture(self) -> None:
        artifact_path = self.workspace.captures / "artifact.json"
        artifact_bytes = artifact_path.read_bytes()
        self.assertFalse((self.workspace.captures / "run-attempt.json").exists())
        result, outputs = self.workspace.invoke(
            _select_artifact_args(self.workspace, metadata_only=True)
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            outputs,
            {
                "producer_run_attempt": str(RUN_ATTEMPT),
                "source_run_id": str(RUN_ID),
            },
        )
        self.assertEqual(artifact_path.read_bytes(), artifact_bytes)

    def test_metadata_only_refuses_wrong_artifact_metadata(self) -> None:
        cases: dict[str, tuple[dict[str, object], dict[str, str]]] = {
            "expired": (artifact_payload(expired=True), {}),
            "missing-digest": (artifact_payload(digest=None), {}),
            "expected-digest": (
                artifact_payload(),
                {"expected-digest": "sha256:" + "f" * 64},
            ),
            "wrong-source-name": (
                artifact_payload(name=lane_artifact_name("signed", source_sha=OTHER_SHA)),
                {},
            ),
            "wrong-stage-name": (
                artifact_payload(name=lane_artifact_name("unsigned")),
                {},
            ),
            "wrong-run-id": (
                artifact_payload(name=lane_artifact_name("signed", run_id=99)),
                {},
            ),
            "wrong-workflow-run": (
                {**artifact_payload(), "workflow_run": workflow_run_payload(run_id=99)},
                {},
            ),
            "wrong-repository": (
                {**artifact_payload(), "workflow_run": workflow_run_payload(repository_id=42)},
                {},
            ),
            "wrong-branch": (
                {**artifact_payload(), "workflow_run": workflow_run_payload(head_branch="dev")},
                {},
            ),
            "wrong-head-sha": (
                {**artifact_payload(), "workflow_run": workflow_run_payload(head_sha=OTHER_SHA)},
                {},
            ),
            "wrong-artifact-id": (artifact_payload(), {"artifact-id": "501"}),
            "noncanonical-artifact-id": (artifact_payload(), {"artifact-id": "0500"}),
        }
        for name, (artifact, overrides) in cases.items():
            with self.subTest(case=name):
                self.workspace.write_artifact(artifact)
                artifact_path = self.workspace.captures / "artifact.json"
                artifact_bytes = artifact_path.read_bytes()
                result, outputs = self.workspace.invoke(
                    _select_artifact_args(self.workspace, metadata_only=True, **overrides)
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
                self.assertEqual(artifact_path.read_bytes(), artifact_bytes)


class SelectArtifactTests(unittest.TestCase):
    def setUp(self) -> None:
        workspace = create_workspace()
        self.addCleanup(workspace.cleanup)
        workspace.write_artifact()
        self.workspace = workspace

    def test_select_artifact_accepts_exact_retained_producer(self) -> None:
        self.workspace.write_run()
        before = self.workspace.snapshot()
        result, outputs = self.workspace.invoke(_select_artifact_args(self.workspace))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            outputs,
            {
                "artifact_name": lane_artifact_name("signed"),
                "artifact_digest": ARTIFACT_DIGEST,
                "producer_run_attempt": str(RUN_ATTEMPT),
                "source_run_id": str(RUN_ID),
            },
        )
        self.assertEqual(self.workspace.snapshot(), before)

    def test_select_artifact_refuses_wrong_producer_run_context(self) -> None:
        cases = {
            "attempt": run_payload(run_attempt=3),
            "manual-event": run_payload(event="workflow_dispatch"),
            "path": run_payload(path=".github/workflows/other.yml"),
            "old-validate-path": run_payload(path=".github/workflows/validate.yml"),
            "old-release-lane-path": run_payload(path=".github/workflows/shared.release-lane.yml"),
            "branch": run_payload(head_branch="dev"),
            "sha": run_payload(head_sha=OTHER_SHA),
            "repository": run_payload(repository={"id": 42}),
        }
        for name, run in cases.items():
            with self.subTest(case=name):
                self.workspace.write_run(run)
                result, outputs = self.workspace.invoke(_select_artifact_args(self.workspace))
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})

    def test_select_artifact_requires_run_capture(self) -> None:
        self.assertFalse((self.workspace.captures / "run-attempt.json").exists())
        result, outputs = self.workspace.invoke(_select_artifact_args(self.workspace))
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
