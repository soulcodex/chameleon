"""Public CLI tests for retained upload record validation."""

from __future__ import annotations

import unittest

from test_lane_fixtures import (
    ARTIFACT_DIGEST,
    ARTIFACT_ID,
    create_workspace,
)
from test_lane_helpers import cleanup_workspace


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
