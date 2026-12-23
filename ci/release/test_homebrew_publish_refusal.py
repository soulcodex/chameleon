"""Public capture refusal tests for Homebrew tap admission and readback."""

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
    write_candidate_tap,
    write_json,
    write_snapshot_captures,
)
from test_homebrew_publish_specs import (
    BRANCH,
    BRANCH_HEAD,
    CREATED_HEAD,
    MAIN_ADV,
    MAIN_OLD,
    MERGED,
    NEW_FORMULA,
    OLD_FORMULA,
    OTHER_SHA,
    RUN2,
    SNAP,
    AdmitSpec,
    BranchSpec,
    HeadSpec,
    PullSpec,
    RunOptions,
    blob_sha,
    snapshot,
)


class PublishRefusalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-refusal-"))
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

    def _branch(
        self, spec: BranchSpec | None = None
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        directory = self.root / f"branch-{len(list(self.root.glob('branch-*')))}"
        write_branch_capture(directory, self.tap_main, spec)
        return self._run(self._options("branch", directory))

    def test_context_refuses_candidate_and_snapshot_defects(self) -> None:
        write_candidate_tap(self.candidate_tap, mode=0o600)
        result, outputs = self._branch()
        self._assert_failed(result, outputs)
        write_candidate_tap(self.candidate_tap)
        write_candidate_tap(self.candidate_tap, content=NEW_FORMULA + b"# tamper\n")
        result, outputs = self._branch()
        self._assert_failed(result, outputs)
        write_candidate_tap(self.candidate_tap)

        bad_snapshot = self.root / "bad-snapshot"
        write_snapshot_captures(bad_snapshot, snapshot())
        payload = {
            "id": 77,
            "tag_name": "v0.1.0",
            "draft": False,
            "prerelease": False,
            "immutable": False,
            "published_at": "2026-12-21T00:00:00Z",
        }
        write_json(bad_snapshot / "release.json", payload)
        write_json(bad_snapshot / "release-by-tag.json", payload)
        directory = self.root / "branch-bad-snapshot"
        write_branch_capture(directory, self.tap_main)
        result, outputs = self._run(
            replace(self._options("branch", directory), snapshot_captures=bad_snapshot)
        )
        self._assert_failed(result, outputs)

    def test_branch_refuses_commit_formula_ancestry_and_main_action_defects(self) -> None:
        base = BranchSpec()
        head = base.head
        cases: dict[str, BranchSpec] = {
            "commit-message": replace(base, head=replace(head, commit_message="wrong message")),
            "commit-extra-file": replace(
                base,
                head=replace(
                    head,
                    commit_files=[
                        {
                            "filename": "Formula/chameleon.rb",
                            "status": "modified",
                            "sha": blob_sha(NEW_FORMULA),
                            "previous_filename": None,
                        },
                        {
                            "filename": "README.md",
                            "status": "modified",
                            "sha": "b" * 40,
                            "previous_filename": None,
                        },
                    ],
                ),
            ),
            "commit-wrong-blob": replace(
                base,
                head=replace(
                    head,
                    commit_files=[
                        {
                            "filename": "Formula/chameleon.rb",
                            "status": "modified",
                            "sha": "b" * 40,
                            "previous_filename": None,
                        }
                    ],
                ),
            ),
            "formula-bytes": replace(base, head=replace(head, formula_bytes=OLD_FORMULA)),
            "no-parent": replace(base, head=replace(head, parents=[])),
            "two-parents": replace(base, head=replace(head, parents=[MAIN_OLD, MAIN_ADV])),
            "diverged": replace(base, head=replace(head, compare_status="diverged")),
            "main-unchanged": replace(
                base,
                main_formula=NEW_FORMULA,
                head=replace(head, base_present=False),
            ),
            "branch-ref-wrong": replace(base, branch_ref_sha=OTHER_SHA),
        }
        for name, spec in cases.items():
            with self.subTest(case=name):
                result, outputs = self._branch(spec)
                self._assert_failed(result, outputs)
        directory = self.root / "branch-annotated"
        write_branch_capture(directory, self.tap_main)
        write_json(
            directory / "branch-refs.json",
            [{"ref": f"refs/heads/{BRANCH}", "object": {"type": "tag", "sha": BRANCH_HEAD}}],
        )
        result, outputs = self._run(self._options("branch", directory))
        self._assert_failed(result, outputs)

    def _admit(self, spec: AdmitSpec) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        directory = self.root / f"admit-{len(list(self.root.glob('admit-*')))}"
        write_admit_capture(directory, self.tap_main, spec)
        return self._run(replace(self._options("admit", directory), pr_number=spec.pr_number))

    def test_admit_refuses_pull_request_identity_files_and_state_defects(self) -> None:
        open_pr = PullSpec(1, head_sha=CREATED_HEAD)
        base = AdmitSpec(head=HeadSpec(CREATED_HEAD), pr=open_pr)
        merged_pr = PullSpec(
            1, state="closed", merged=True, head_sha=CREATED_HEAD, merge_commit_sha=MERGED
        )
        merged_base = replace(
            base,
            main_sha=MERGED,
            main_formula=NEW_FORMULA,
            branch_ref_sha=None,
            pr=merged_pr,
            merge_formula=NEW_FORMULA,
        )
        cases: dict[str, AdmitSpec] = {
            "author-id": replace(base, pr=replace(open_pr, user=(1, open_pr.user[1], "Bot"))),
            "author-login": replace(
                base, pr=replace(open_pr, user=(open_pr.user[0], "human", "Bot"))
            ),
            "base-ref": replace(base, pr=replace(open_pr, base_ref="dev")),
            "head-ref": replace(base, pr=replace(open_pr, head_ref="other")),
            "title": replace(base, pr=replace(open_pr, title="other")),
            "body": replace(base, pr=replace(open_pr, run_url=RUN2)),
            "draft": replace(base, pr=replace(open_pr, draft=True)),
            "files-extra": replace(
                base,
                pr_files=[
                    {
                        "filename": "Formula/chameleon.rb",
                        "status": "added",
                        "sha": blob_sha(NEW_FORMULA),
                        "previous_filename": None,
                    },
                    {
                        "filename": "README.md",
                        "status": "added",
                        "sha": "b" * 40,
                        "previous_filename": None,
                    },
                ],
            ),
            "files-status": replace(
                base,
                pr_files=[
                    {
                        "filename": "Formula/chameleon.rb",
                        "status": "modified",
                        "sha": blob_sha(NEW_FORMULA),
                        "previous_filename": None,
                    }
                ],
            ),
            "files-sha": replace(
                base,
                pr_files=[
                    {
                        "filename": "Formula/chameleon.rb",
                        "status": "added",
                        "sha": "b" * 40,
                        "previous_filename": None,
                    }
                ],
            ),
            "branch-absent": replace(base, branch_ref_sha=None),
            "branch-wrong": replace(base, branch_ref_sha=OTHER_SHA),
            "closed-unmerged": replace(base, pr=replace(open_pr, state="closed")),
            "merged-missing-sha": replace(
                merged_base, pr=replace(merged_pr, merge_commit_sha=None)
            ),
            "merged-branch-wrong": replace(merged_base, branch_ref_sha=OTHER_SHA),
            "merged-main-drift": replace(merged_base, main_formula=OLD_FORMULA),
            "merged-formula-drift": replace(merged_base, merge_formula=OLD_FORMULA),
        }
        for name, spec in cases.items():
            with self.subTest(case=name):
                result, outputs = self._admit(spec)
                self._assert_failed(result, outputs)
        directory = self.root / "admit-number"
        write_admit_capture(directory, self.tap_main, base)
        result, outputs = self._run(replace(self._options("admit", directory), pr_number=2))
        self._assert_failed(result, outputs)


if __name__ == "__main__":
    unittest.main()
