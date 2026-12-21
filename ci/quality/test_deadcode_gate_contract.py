"""Contract tests for prepared tool, state and module prerequisites."""

from __future__ import annotations

import unittest

from .test_gate_fixtures import GateWorkspace, create_gate_workspace, mode_path, run_gate
from .test_quality_fixtures import cleanup_root, require_tool


class DeadcodeGateContractTests(unittest.TestCase):
    def _workspace(self, name: str) -> GateWorkspace:
        workspace = create_gate_workspace(f"cv-gate-contract-{name}-")
        self.addCleanup(cleanup_root, workspace.fixture)
        return workspace

    def test_missing_deadcode_tool_is_refused_without_writes(self) -> None:
        workspace = self._workspace("missing-tool")
        (workspace.repo / ".tools" / "bin" / "deadcode").unlink()
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("prepared deadcode is missing", result.stderr)
        tmp = workspace.repo / ".tools" / "go-state" / "tmp"
        self.assertEqual(list(tmp.iterdir()), [])

    def test_wrong_deadcode_tool_is_refused(self) -> None:
        workspace = self._workspace("wrong-tool")
        link = workspace.repo / ".tools" / "bin" / "deadcode"
        link.unlink()
        link.symlink_to(require_tool("go"))
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("prepared deadcode is not the pinned command", result.stderr)

    def test_missing_or_malformed_telemetry_mode_is_refused(self) -> None:
        workspace = self._workspace("mode")
        mode = mode_path(workspace.repo)
        mode.unlink()
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("telemetry off mode is missing", result.stderr)
        self.assertFalse(mode.exists())
        mode.write_text("local 2026-12-21", encoding="utf-8")
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("telemetry mode is not off", result.stderr)

    def test_missing_public_module_cache_is_refused(self) -> None:
        workspace = self._workspace("modules")
        cache = workspace.repo / ".tools" / "go-test" / "gomodcache"
        cache.rmdir()
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("prepared public module cache is missing", result.stderr)
        self.assertFalse(cache.exists())


if __name__ == "__main__":
    unittest.main()
