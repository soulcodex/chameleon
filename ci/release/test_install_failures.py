"""Installer replacement, receipt-commit, and interruption fail-stop tests."""

from __future__ import annotations

import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

from test_install_assertions import assert_no_installer_leftovers, assert_owned_install
from test_install_fixtures import (
    BINARY_NAME,
    DEFAULT_BINARY,
    PREVIOUS_NAME,
    PREVIOUS_RECEIPT_NAME,
    RECEIPT_NAME,
    STATE_DIR_NAME,
    UPGRADE_BINARY,
    InstallWorkspace,
    copy_installer,
    create_workspace,
    receipt_content,
    run_installer,
    sha256_bytes,
    write_release,
)
from test_install_tool_fixtures import (
    write_failing_cp,
    write_failing_mv,
    write_fake_curl,
    write_fake_uname,
)


class InstallerFailureTests(unittest.TestCase):
    def _new_workspace(self, name: str) -> InstallWorkspace:
        root = Path(tempfile.mkdtemp(prefix=f"cv-failure-{name}-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        return create_workspace(root / "workspace")

    def _prepare(
        self,
        workspace: InstallWorkspace,
        version: str,
        binary_bytes: bytes,
    ) -> Path:
        write_fake_curl(workspace.fake_bin, workspace.fixture_dir)
        write_fake_uname(workspace.fake_bin, "Linux", "aarch64")
        write_release(workspace.fixture_dir, version, ("linux", "arm64"), binary_bytes)
        return copy_installer(workspace.root / "script")

    def _install(
        self,
        workspace: InstallWorkspace,
        script: Path,
        version: str = "v0.1.0",
    ) -> subprocess.CompletedProcess[str]:
        return run_installer(
            workspace,
            script,
            ["--version", version, "--bin-dir", str(workspace.bin_dir)],
        )

    def _owned_v01(self, name: str) -> tuple[InstallWorkspace, Path]:
        workspace = self._new_workspace(name)
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 0, result.stderr)
        return workspace, script

    def _prepare_v02(self, workspace: InstallWorkspace) -> None:
        write_release(workspace.fixture_dir, "v0.2.0", ("linux", "arm64"), UPGRADE_BINARY)

    def _assert_previous_retained(self, workspace: InstallWorkspace) -> None:
        state_dir = workspace.bin_dir / STATE_DIR_NAME
        self.assertEqual((state_dir / PREVIOUS_NAME).read_bytes(), DEFAULT_BINARY)
        self.assertEqual(
            (state_dir / PREVIOUS_RECEIPT_NAME).read_bytes(),
            receipt_content("v0.1.0", sha256_bytes(DEFAULT_BINARY)),
        )

    def test_upgrade_copy_failure_leaves_install_unchanged(self) -> None:
        workspace, script = self._owned_v01("copy-failure")
        self._prepare_v02(workspace)
        write_failing_cp(workspace.fake_bin, PREVIOUS_NAME)
        result = self._install(workspace, script, "v0.2.0")
        self.assertEqual(result.returncode, 1)
        self.assertIn("destination unchanged", result.stderr)
        assert_owned_install(self, workspace.bin_dir, "v0.1.0", DEFAULT_BINARY)
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME / PREVIOUS_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_binary_commit_failure_leaves_prior_usable_and_retained(self) -> None:
        workspace, script = self._owned_v01("binary-failure")
        self._prepare_v02(workspace)
        destination = workspace.bin_dir / BINARY_NAME
        write_failing_mv(workspace.fake_bin, str(destination))
        result = self._install(workspace, script, "v0.2.0")
        self.assertEqual(result.returncode, 1)
        self.assertIn("destination binary and receipt were not changed", result.stderr)
        self.assertIn("retained previous location", result.stderr)
        self.assertIn("automatic rollback was not performed", result.stderr)
        assert_owned_install(self, workspace.bin_dir, "v0.1.0", DEFAULT_BINARY)
        self._assert_previous_retained(workspace)
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_receipt_commit_failure_reports_partial_state(self) -> None:
        workspace, script = self._owned_v01("receipt-failure")
        self._prepare_v02(workspace)
        destination = workspace.bin_dir / BINARY_NAME
        state_dir = workspace.bin_dir / STATE_DIR_NAME
        receipt = state_dir / RECEIPT_NAME
        write_failing_mv(workspace.fake_bin, str(receipt))
        result = self._install(workspace, script, "v0.2.0")
        self.assertEqual(result.returncode, 1)
        self.assertIn("binary changed at", result.stderr)
        self.assertIn(str(destination), result.stderr)
        self.assertIn("receipt was not committed", result.stderr)
        self.assertIn("retained previous location", result.stderr)
        self.assertIn(str(state_dir), result.stderr)
        self.assertIn("automatic rollback was not performed", result.stderr)
        self.assertEqual(destination.read_bytes(), UPGRADE_BINARY)
        self.assertEqual(
            receipt.read_bytes(),
            receipt_content("v0.1.0", sha256_bytes(DEFAULT_BINARY)),
        )
        self._assert_previous_retained(workspace)
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)
        result = run_installer(
            workspace,
            script,
            ["--uninstall", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self.assertEqual(destination.read_bytes(), UPGRADE_BINARY)
        self.assertEqual(
            receipt.read_bytes(),
            receipt_content("v0.1.0", sha256_bytes(DEFAULT_BINARY)),
        )

    def test_interrupted_download_cleans_temporary_state(self) -> None:
        workspace = self._new_workspace("interrupted")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        interrupting_curl = workspace.fake_bin / "curl"
        interrupting_curl.write_text(
            """#!/bin/sh
output=
while [ "$#" -gt 0 ]; do
  if [ "$1" = "--output" ]; then
    shift
    output=$1
  fi
  shift
done
[ -n "$output" ] && : >"$output"
kill -TERM "$PPID"
exit 1
""",
            encoding="utf-8",
        )
        interrupting_curl.chmod(0o755)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertFalse((workspace.bin_dir / BINARY_NAME).exists())
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME).exists())
        self.assertEqual(list(workspace.tmp_dir.iterdir()), [])
        self.assertFalse((workspace.bin_dir / ".chameleon-install.lock").exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)


if __name__ == "__main__":
    unittest.main()
