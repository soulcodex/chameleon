"""Capture refusal tests for Homebrew merged pull request readback."""

from __future__ import annotations

import shutil
import subprocess
import tempfile
import unittest
from dataclasses import replace
from pathlib import Path

from test_homebrew_publish_fixtures import (
    run_publish,
    write_candidate_tap,
    write_readback_capture,
    write_snapshot_captures,
)
from test_homebrew_publish_specs import (
    CREATED_HEAD,
    MERGED,
    OLD_FORMULA,
    OTHER_SHA,
    RUN,
    RUN2,
    SNAP,
    PullSpec,
    ReadbackSpec,
    RunOptions,
    pr_payload,
)


class ReadbackRefusalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-readback-"))
        self.addCleanup(shutil.rmtree, self.root, ignore_errors=True)
        self.snapshot_captures = self.root / "snapshot"
        write_snapshot_captures(self.snapshot_captures, SNAP)
        self.candidate_tap = self.root / "candidate"
        write_candidate_tap(self.candidate_tap)
        self.tap_main = self.root / "tap-main"

    def _run(
        self,
        captures: Path,
        *,
        expected_head: str = CREATED_HEAD,
        merge_sha: str = MERGED,
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        options = RunOptions(
            mode="readback",
            captures=captures,
            snapshot_captures=self.snapshot_captures,
            candidate_tap=self.candidate_tap,
            tap_main=self.tap_main,
            pr_number=1,
            expected_head=expected_head,
            merge_sha=merge_sha,
            run_url=RUN,
        )
        return run_publish(self.root, options)

    def test_readback_refuses_identity_head_merge_and_formula_drift(self) -> None:
        base = ReadbackSpec()
        cases: dict[str, tuple[ReadbackSpec, dict[str, str]]] = {
            "run-url": (replace(base, run_url=RUN2), {}),
            "expected-head": (base, {"expected_head": OTHER_SHA}),
            "merge-sha": (base, {"merge_sha": OTHER_SHA}),
            "main-formula": (replace(base, main_formula=OLD_FORMULA), {}),
            "merge-formula": (replace(base, merge_formula=OLD_FORMULA), {}),
            "pr-state": (
                replace(
                    base,
                    pr_payload=pr_payload(
                        PullSpec(
                            1,
                            state="open",
                            head_sha=CREATED_HEAD,
                            run_url=RUN,
                            merge_commit_sha=None,
                        )
                    ),
                ),
                {},
            ),
            "pr-author": (
                replace(
                    base,
                    pr_payload=pr_payload(
                        PullSpec(
                            1,
                            state="closed",
                            merged=True,
                            head_sha=CREATED_HEAD,
                            run_url=RUN,
                            merge_commit_sha=MERGED,
                            user=(1, "chameleon-s-automation[bot]", "Bot"),
                        )
                    ),
                ),
                {},
            ),
        }
        for name, (spec, run_overrides) in cases.items():
            with self.subTest(case=name):
                directory = self.root / f"readback-{name}"
                write_readback_capture(directory, self.tap_main, spec)
                result, outputs = self._run(
                    directory,
                    expected_head=run_overrides.get("expected_head", CREATED_HEAD),
                    merge_sha=run_overrides.get("merge_sha", MERGED),
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
