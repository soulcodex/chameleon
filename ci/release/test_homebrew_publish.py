"""Public capture tests for owned Homebrew tap PR admission and exact-head merge."""

from __future__ import annotations

import shutil
import subprocess
import tempfile
import unittest
from dataclasses import replace
from pathlib import Path

from test_homebrew_publish_fixtures import (
    run_publish,
    write_admit_capture,
    write_branch_capture,
    write_branch_refs,
    write_candidate_tap,
    write_json,
    write_readback_capture,
    write_snapshot_captures,
)
from test_homebrew_publish_specs import (
    BRANCH,
    BRANCH_HEAD,
    CREATED_HEAD,
    MAIN_ADV,
    MAIN_EMPTY,
    MAIN_OLD,
    MERGED,
    MERGED_ADV,
    NEW_FORMULA,
    OLD_FORMULA,
    RUN,
    SNAP,
    TAG,
    AdmitSpec,
    HeadSpec,
    PullSpec,
    ReadbackSpec,
    RunOptions,
)


class PublishCaptureSetup(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-publish-"))
        self.addCleanup(shutil.rmtree, self.root, ignore_errors=True)
        self.snapshot_captures = self.root / "snapshot"
        write_snapshot_captures(self.snapshot_captures, SNAP)
        self.candidate_tap = self.root / "candidate"
        write_candidate_tap(self.candidate_tap)
        self.tap_main = self.root / "tap-main"

    def _options(self, mode: str, captures: Path) -> RunOptions:
        return RunOptions(
            mode=mode,
            captures=captures,
            snapshot_captures=self.snapshot_captures,
            candidate_tap=self.candidate_tap,
            tap_main=self.tap_main,
        )

    def _run(
        self,
        options: RunOptions,
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        return run_publish(self.root, options)

    def _assert_failed(
        self,
        result: subprocess.CompletedProcess[str],
        outputs: dict[str, str],
    ) -> None:
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})


class PreflightAndMutationResponseTests(PublishCaptureSetup):
    def test_preflight_classifies_create_branch_and_inspect_and_refuses_duplicates(self) -> None:
        preflight = self.root / "preflight"
        write_json(
            preflight / "tap-repository.json",
            {
                "id": 1477787124,
                "full_name": "soulcodex/homebrew-tap",
                "node_id": "R_kgDOWBU99A",
                "default_branch": "main",
            },
        )
        write_json(
            preflight / "main-ref.json",
            {"ref": "refs/heads/main", "object": {"type": "commit", "sha": MAIN_OLD}},
        )
        write_branch_refs(preflight, BRANCH, None)
        write_json(preflight / "pulls.json", [[]])
        result, outputs = self._run(self._options("preflight", preflight))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs, {"action": "create"})

        write_branch_refs(preflight, BRANCH, BRANCH_HEAD)
        result, outputs = self._run(self._options("preflight", preflight))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs, {"action": "branch", "head_sha": BRANCH_HEAD})

        write_branch_refs(preflight, BRANCH, CREATED_HEAD)
        write_json(preflight / "pulls.json", [[{"number": 12, "state": "open"}]])
        result, outputs = self._run(self._options("preflight", preflight))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs, {"action": "inspect", "pr_number": "12"})

        write_json(
            preflight / "pulls.json",
            [[{"number": 12, "state": "open"}, {"number": 13, "state": "closed"}]],
        )
        result, outputs = self._run(self._options("preflight", preflight))
        self._assert_failed(result, outputs)

    def test_creation_and_merge_response_validate_scalar_outputs(self) -> None:
        captures = self.root / "responses"
        captures.mkdir()
        write_json(captures / "create.json", {"number": 9})
        result, outputs = self._run(self._options("creation", captures))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs, {"pr_number": "9"})
        write_json(captures / "merge.json", {"merged": True, "sha": MERGED, "message": "ok"})
        result, outputs = self._run(self._options("merge-response", captures))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs, {"merge_sha": MERGED})
        write_json(captures / "merge.json", {"merged": False, "sha": None, "message": "conflict"})
        result, outputs = self._run(self._options("merge-response", captures))
        self._assert_failed(result, outputs)
        write_json(captures / "create.json", {"number": 0})
        result, outputs = self._run(self._options("creation", captures))
        self._assert_failed(result, outputs)


class OwnedPullRequestAdmissionTests(PublishCaptureSetup):
    def test_branch_recovery_merges_exact_head_and_reads_back(self) -> None:
        branch_captures = self.root / "branch"
        write_branch_capture(branch_captures, self.tap_main)
        result, outputs = self._run(self._options("branch", branch_captures))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs, {"run_url": RUN, "head_sha": BRANCH_HEAD})

        admit_captures = self.root / "admit"
        write_admit_capture(
            admit_captures,
            self.tap_main,
            AdmitSpec(
                main_sha=MAIN_OLD,
                main_formula=OLD_FORMULA,
                head=HeadSpec(BRANCH_HEAD, base_present=True),
                branch_ref_sha=BRANCH_HEAD,
            ),
        )
        result, outputs = self._run(replace(self._options("admit", admit_captures), pr_number=1))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            (outputs["action"], outputs["pr_number"], outputs["head_sha"]),
            ("merge", "1", BRANCH_HEAD),
        )
        self.assertEqual(outputs["run_url"], RUN)

        readback_captures = self.root / "readback"
        write_readback_capture(
            readback_captures,
            self.tap_main,
            ReadbackSpec(head_sha=BRANCH_HEAD, merge_sha=MERGED),
        )
        result, outputs = self._run(
            replace(
                self._options("readback", readback_captures),
                pr_number=1,
                expected_head=BRANCH_HEAD,
                merge_sha=MERGED,
                run_url=RUN,
            )
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["result"], "merged")
        self.assertEqual(
            (outputs["pr_number"], outputs["head_sha"], outputs["merge_sha"]),
            ("1", BRANCH_HEAD, MERGED),
        )
        self.assertEqual(
            (outputs["tag"], outputs["source_sha"], outputs["branch"]),
            (TAG, SNAP.release.source_sha, BRANCH),
        )

    def test_open_pull_request_with_unrelated_main_advance_merges(self) -> None:
        admit_captures = self.root / "admit-unrelated"
        write_admit_capture(
            admit_captures,
            self.tap_main,
            AdmitSpec(
                main_sha=MAIN_ADV,
                main_formula=OLD_FORMULA,
                head=HeadSpec(CREATED_HEAD, base_present=True),
                pr=PullSpec(1, head_sha=CREATED_HEAD),
            ),
        )
        result, outputs = self._run(replace(self._options("admit", admit_captures), pr_number=1))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            (outputs["action"], outputs["pr_number"], outputs["head_sha"]),
            ("merge", "1", CREATED_HEAD),
        )
        self.assertEqual(outputs["run_url"], RUN)

        readback_captures = self.root / "readback-advance"
        write_readback_capture(
            readback_captures,
            self.tap_main,
            ReadbackSpec(
                head_sha=CREATED_HEAD,
                merge_sha=MERGED_ADV,
                main_sha=MERGED_ADV,
            ),
        )
        result, outputs = self._run(
            replace(
                self._options("readback", readback_captures),
                pr_number=1,
                expected_head=CREATED_HEAD,
                merge_sha=MERGED_ADV,
                run_url=RUN,
            )
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["merge_sha"], MERGED_ADV)

    def test_closed_merged_pull_request_is_verified_noop(self) -> None:
        admit_captures = self.root / "admit-merged"
        write_admit_capture(
            admit_captures,
            self.tap_main,
            AdmitSpec(
                main_sha=MERGED,
                main_formula=NEW_FORMULA,
                head=HeadSpec(CREATED_HEAD),
                branch_ref_sha=None,
                pr=PullSpec(
                    1, state="closed", merged=True, head_sha=CREATED_HEAD, merge_commit_sha=MERGED
                ),
                merge_formula=NEW_FORMULA,
            ),
        )
        before = {path.name: path.read_bytes() for path in sorted(admit_captures.iterdir())}
        result, outputs = self._run(replace(self._options("admit", admit_captures), pr_number=1))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            (outputs["action"], outputs["pr_number"], outputs["head_sha"], outputs["merge_sha"]),
            ("noop", "1", CREATED_HEAD, MERGED),
        )
        self.assertEqual(
            {path.name: path.read_bytes() for path in sorted(admit_captures.iterdir())}, before
        )

    def test_first_release_open_pull_request_base_absent_admits(self) -> None:
        admit_captures = self.root / "admit-first"
        write_admit_capture(
            admit_captures,
            self.tap_main,
            AdmitSpec(
                main_sha=MAIN_EMPTY,
                main_formula=None,
                head=HeadSpec(CREATED_HEAD),
            ),
        )
        result, outputs = self._run(replace(self._options("admit", admit_captures), pr_number=1))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["action"], "merge")
        self.assertEqual(outputs["head_sha"], CREATED_HEAD)


if __name__ == "__main__":
    unittest.main()
