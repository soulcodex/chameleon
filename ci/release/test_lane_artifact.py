"""Public CLI tests for artifact selection refusal and upload record validation."""

from __future__ import annotations

import unittest

from test_lane_fixtures import (
    ARTIFACT_DIGEST,
    ARTIFACT_ID,
    OTHER_SHA,
    REPOSITORY_ID,
    RUN_ATTEMPT,
    RUN_ID,
    SOURCE_SHA,
    base_state,
    create_workspace,
    lane_artifact_name,
)
from test_lane_helpers import cleanup_workspace, nested_obj, requests


def _select_artifact_args(**overrides: str) -> list[str]:
    values = {
        "stage": "signed",
        "artifact-id": str(ARTIFACT_ID),
        "source-run-id": str(RUN_ID),
        "source-sha": SOURCE_SHA,
        "expected-digest": ARTIFACT_DIGEST,
    }
    values.update(overrides)
    arguments = ["select-artifact"]
    for key, value in values.items():
        arguments.extend([f"--{key}", value])
    return arguments


def _workflow_run(**overrides: object) -> dict[str, object]:
    payload: dict[str, object] = {
        "id": RUN_ID,
        "repository_id": REPOSITORY_ID,
        "head_repository_id": REPOSITORY_ID,
        "head_branch": "main",
        "head_sha": SOURCE_SHA,
    }
    payload.update(overrides)
    return payload


class SelectArtifactTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)

    def test_select_artifact_accepts_exact_retained_producer(self) -> None:
        result, outputs = self.workspace.invoke(_select_artifact_args())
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
        recorded = requests(self.workspace)
        self.assertEqual(len(recorded), 2)
        self.assertTrue(all(item["method"] == "GET" for item in recorded))

    def _assert_refused(self, name: str, state: dict[str, object], arguments: list[str]) -> None:
        self.workspace.set_state(state)
        result, outputs = self.workspace.invoke(arguments, f"{name}.txt")
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        self.assertTrue(all(item["method"] == "GET" for item in requests(self.workspace)))

    def test_select_artifact_refuses_wrong_artifact_metadata(self) -> None:
        def mutate_artifact(**fields: object) -> dict[str, object]:
            state = base_state()
            nested_obj(state, "artifacts", str(ARTIFACT_ID)).update(fields)
            return state

        cases = {
            "expired": (mutate_artifact(expired=True), _select_artifact_args()),
            "missing-digest": (mutate_artifact(digest=None), _select_artifact_args()),
            "expected-digest": (
                base_state(),
                _select_artifact_args(**{"expected-digest": "sha256:" + "f" * 64}),
            ),
            "wrong-source-name": (
                mutate_artifact(name=lane_artifact_name("signed", source_sha=OTHER_SHA)),
                _select_artifact_args(),
            ),
            "wrong-stage-name": (
                mutate_artifact(name=lane_artifact_name("unsigned")),
                _select_artifact_args(),
            ),
            "wrong-run-id": (
                mutate_artifact(name=lane_artifact_name("signed", run_id=99)),
                _select_artifact_args(),
            ),
            "wrong-workflow-run": (
                mutate_artifact(workflow_run=_workflow_run(id=99)),
                _select_artifact_args(),
            ),
            "wrong-repository": (
                mutate_artifact(workflow_run=_workflow_run(repository_id=42)),
                _select_artifact_args(),
            ),
            "wrong-branch": (
                mutate_artifact(workflow_run=_workflow_run(head_branch="dev")),
                _select_artifact_args(),
            ),
            "wrong-head-sha": (
                mutate_artifact(workflow_run=_workflow_run(head_sha=OTHER_SHA)),
                _select_artifact_args(),
            ),
            "wrong-artifact-id": (
                base_state(),
                _select_artifact_args(**{"artifact-id": "501"}),
            ),
            "noncanonical-artifact-id": (
                base_state(),
                _select_artifact_args(**{"artifact-id": "0500"}),
            ),
        }
        for name, (state, arguments) in cases.items():
            with self.subTest(case=name):
                self._assert_refused(name, state, arguments)

    def test_select_artifact_refuses_wrong_producer_run_context(self) -> None:
        def mutate_run(**fields: object) -> dict[str, object]:
            state = base_state()
            nested_obj(state, "runs", str(RUN_ID), str(RUN_ATTEMPT)).update(fields)
            return state

        cases = {
            "attempt": mutate_run(run_attempt=3),
            "event": mutate_run(event="push"),
            "path": mutate_run(path=".github/workflows/other.yml"),
            "branch": mutate_run(head_branch="dev"),
            "sha": mutate_run(head_sha=OTHER_SHA),
            "repository": mutate_run(repository={"id": 42}),
        }
        for name, state in cases.items():
            with self.subTest(case=name):
                self._assert_refused(name, state, _select_artifact_args())


class RecordUploadTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)

    def test_record_upload_outputs_validated_scalar_identity(self) -> None:
        result, outputs = self.workspace.invoke(
            [
                "record-upload",
                "--artifact-id",
                str(ARTIFACT_ID),
                "--artifact-digest",
                ARTIFACT_DIGEST,
            ]
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            outputs,
            {"artifact_id": str(ARTIFACT_ID), "artifact_digest": ARTIFACT_DIGEST},
        )

    def test_record_upload_refuses_missing_or_malformed_values(self) -> None:
        cases = {
            "empty-id": ("", ARTIFACT_DIGEST),
            "zero-id": ("0", ARTIFACT_DIGEST),
            "text-id": ("abc", ARTIFACT_DIGEST),
            "empty-digest": (str(ARTIFACT_ID), ""),
            "md5-digest": (str(ARTIFACT_ID), "md5:" + "a" * 32),
            "uppercase-digest": (str(ARTIFACT_ID), "sha256:" + "A" * 64),
            "raw-native-digest": (str(ARTIFACT_ID), "a" * 64),
            "double-prefix-digest": (str(ARTIFACT_ID), "sha256:sha256:" + "a" * 64),
        }
        for name, (artifact_id, digest) in cases.items():
            with self.subTest(case=name):
                result, outputs = self.workspace.invoke(
                    [
                        "record-upload",
                        "--artifact-id",
                        artifact_id,
                        "--artifact-digest",
                        digest,
                    ],
                    f"{name}.txt",
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
