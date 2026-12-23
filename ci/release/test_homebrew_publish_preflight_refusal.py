"""Capture refusal tests for Homebrew tap preflight state."""

from __future__ import annotations

import shutil
import tempfile
import unittest
from pathlib import Path

from test_homebrew_publish_fixtures import (
    run_publish,
    write_branch_refs,
    write_json,
)
from test_homebrew_publish_specs import (
    BRANCH,
    BRANCH_HEAD,
    MAIN_OLD,
    RunOptions,
)


class PreflightRefusalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-preflight-"))
        self.addCleanup(shutil.rmtree, self.root, ignore_errors=True)
        self.preflight = self.root / "preflight"
        self.valid_repo = {
            "id": 1477787124,
            "full_name": "soulcodex/homebrew-tap",
            "node_id": "R_kgDOWBU99A",
            "default_branch": "main",
        }
        self._reset()

    def _reset(self) -> None:
        write_json(self.preflight / "tap-repository.json", self.valid_repo)
        write_json(
            self.preflight / "main-ref.json",
            {"ref": "refs/heads/main", "object": {"type": "commit", "sha": MAIN_OLD}},
        )
        write_branch_refs(self.preflight, BRANCH, None)
        write_json(self.preflight / "pulls.json", [[]])

    def test_preflight_refuses_repository_refs_and_pull_request_list_defects(self) -> None:
        cases: dict[str, tuple[str, object]] = {
            "repository": ("tap-repository.json", {**self.valid_repo, "id": 1}),
            "main-ref": (
                "main-ref.json",
                {"ref": "refs/heads/main", "object": {"type": "tag", "sha": MAIN_OLD}},
            ),
            "branch-refs": (
                "branch-refs.json",
                [{"ref": f"refs/heads/{BRANCH}", "object": {"type": "tag", "sha": BRANCH_HEAD}}],
            ),
            "pulls-state": ("pulls.json", [[{"number": 1, "state": "merged"}]]),
            "too-many-pages": ("pulls.json", [[] for _ in range(101)]),
        }
        for name, (filename, payload) in cases.items():
            with self.subTest(case=name):
                self._reset()
                write_json(self.preflight / filename, payload)
                result, outputs = run_publish(
                    self.root, RunOptions(mode="preflight", captures=self.preflight)
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
