"""Behavioral tests for the shared first-party production deadcode gate."""

from __future__ import annotations

import unittest

from .test_gate_fixtures import GateWorkspace, create_gate_workspace, run_gate, write_module
from .test_quality_fixtures import cleanup_root

TARGETS = ("darwin/amd64", "darwin/arm64", "linux/amd64", "linux/arm64")


class DeadcodeGateBehaviorTests(unittest.TestCase):
    def _workspace(self, name: str) -> GateWorkspace:
        workspace = create_gate_workspace(f"cv-gate-{name}-")
        self.addCleanup(cleanup_root, workspace.fixture)
        return workspace

    def test_dead_functions_fail_with_qualified_positions_for_all_targets(self) -> None:
        workspace = self._workspace("findings")
        write_module(
            workspace.repo,
            {
                "main.go": (
                    "package main\n\n"
                    "func main() {\n"
                    "\tused()\n"
                    "}\n\n"
                    "func used() {}\n"
                    "func abandoned() {}\n"
                ),
                "extra/extra.go": "package extra\n\nfunc UnusedExtra() {}\n",
            },
        )
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(result.stdout, "")
        for target in TARGETS:
            self.assertIn(f"deadcode target={target}: ", result.stderr)
        self.assertIn("github.com/soulcodex/chameleon.abandoned", result.stderr)
        self.assertIn("github.com/soulcodex/chameleon/extra.UnusedExtra", result.stderr)
        self.assertIn("main.go:", result.stderr)

    def test_reachable_interface_implementation_passes_with_empty_output(self) -> None:
        workspace = self._workspace("interface")
        write_module(
            workspace.repo,
            {
                "main.go": (
                    "package main\n\n"
                    "type greeter interface {\n"
                    "\tGreet() string\n"
                    "}\n\n"
                    "type english struct{}\n\n"
                    'func (english) Greet() string { return "hello" }\n\n'
                    "func main() {\n"
                    "\tvar g greeter = english{}\n"
                    '\tif g.Greet() == "" {\n'
                    '\t\tpanic("empty greeting")\n'
                    "\t}\n"
                    "}\n"
                )
            },
        )
        result = run_gate(workspace)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stdout, "")
        self.assertEqual(result.stderr, "")

    def test_analyzer_failure_with_empty_stdout_is_not_success(self) -> None:
        workspace = self._workspace("failure")
        write_module(
            workspace.repo,
            {"main.go": ("package main\n\nfunc main() {\n\tthis is not valid Go\n}\n")},
        )
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual(result.stdout, "")
        self.assertIn("analyzer failed with exit status", result.stderr)
        self.assertIn("deadcode target=linux/amd64", result.stderr)

    def test_test_only_reference_remains_a_production_finding(self) -> None:
        workspace = self._workspace("test-only")
        write_module(
            workspace.repo,
            {
                "main.go": "package main\n\nfunc main() {}\n\nfunc Exported() {}\n",
                "main_test.go": (
                    "package main\n\n"
                    'import "testing"\n\n'
                    "func TestExported(t *testing.T) {\n"
                    "\tExported()\n"
                    "}\n"
                ),
            },
        )
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("github.com/soulcodex/chameleon.Exported", result.stderr)

    def test_linux_only_dead_code_is_reported_only_for_linux_targets(self) -> None:
        workspace = self._workspace("os-only")
        write_module(
            workspace.repo,
            {
                "main.go": "package main\n\nfunc main() {}\n",
                "only_linux.go": ("//go:build linux\n\npackage main\n\nfunc linuxOnlyDead() {}\n"),
            },
        )
        result = run_gate(workspace)
        self.assertNotEqual(result.returncode, 0)
        finding_lines = [line for line in result.stderr.splitlines() if "linuxOnlyDead" in line]
        self.assertTrue(finding_lines)
        for line in finding_lines:
            self.assertIn("deadcode target=linux/", line)
            self.assertNotIn("darwin/", line)
        self.assertTrue(any("deadcode target=linux/amd64:" in line for line in finding_lines))
        self.assertTrue(any("deadcode target=linux/arm64:" in line for line in finding_lines))


if __name__ == "__main__":
    unittest.main()
