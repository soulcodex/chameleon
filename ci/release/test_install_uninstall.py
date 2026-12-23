"""Public offline uninstall and personal-data preservation command tests."""

from __future__ import annotations

import shutil
import tempfile
import unittest
from pathlib import Path

from test_install_assertions import (
    assert_no_installer_leftovers,
    assert_owned_install,
    tree_hashes,
)
from test_install_fixtures import (
    BINARY_NAME,
    DEFAULT_BINARY,
    LOCK_DIR_NAME,
    RECEIPT_NAME,
    STATE_DIR_NAME,
    UPGRADE_BINARY,
    InstallWorkspace,
    copy_installer,
    create_workspace,
    run_installer,
    write_release,
)
from test_install_tool_fixtures import (
    write_fake_curl,
    write_fake_uname,
    write_marker_tool,
)


class InstallerUninstallTests(unittest.TestCase):
    def _new_workspace(self, name: str) -> InstallWorkspace:
        root = Path(tempfile.mkdtemp(prefix=f"cv-uninstall-{name}-"))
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

    def _offline_bin(self, workspace: InstallWorkspace) -> Path:
        offline_bin = workspace.root / "offline-bin"
        offline_bin.mkdir()
        for tool_name in ("curl", "gpg", "tar"):
            write_marker_tool(
                offline_bin,
                tool_name,
                workspace.root / f"{tool_name}-invoked",
            )
        return offline_bin

    def test_uninstall_removes_owned_files_and_preserves_personal_data(self) -> None:
        workspace = self._new_workspace("personal")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        assert_owned_install(self, workspace.bin_dir, "v0.1.0", DEFAULT_BINARY)

        neighbor = workspace.bin_dir / "other-tool"
        neighbor.write_bytes(b"unmanaged neighbor\n")
        personal_files = (
            workspace.home / "harness" / "AGENTS.md",
            workspace.home / ".config" / "chameleon" / "chameleon.yaml",
        )
        personal_files[0].parent.mkdir(parents=True)
        personal_files[1].parent.mkdir(parents=True)
        personal_files[0].write_bytes(b"personal harness\n")
        personal_files[1].write_bytes(b"personal config\n")
        before = tree_hashes(workspace.home)
        offline_bin = self._offline_bin(workspace)

        result = run_installer(
            workspace,
            script,
            ["--uninstall", "--bin-dir", str(workspace.bin_dir)],
            extra_path=offline_bin,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Uninstalled chameleon", result.stdout)
        self.assertFalse((workspace.bin_dir / BINARY_NAME).exists())
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME).exists())
        self.assertEqual(neighbor.read_bytes(), b"unmanaged neighbor\n")
        self.assertEqual(tree_hashes(workspace.home), before)
        for tool_name in ("curl", "gpg", "tar"):
            self.assertFalse((workspace.root / f"{tool_name}-invoked").exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_uninstall_removes_retained_previous_after_upgrade(self) -> None:
        workspace = self._new_workspace("previous")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        write_release(workspace.fixture_dir, "v0.2.0", ("linux", "arm64"), UPGRADE_BINARY)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.2.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((workspace.bin_dir / STATE_DIR_NAME / "previous").is_file())
        offline_bin = self._offline_bin(workspace)
        result = run_installer(
            workspace,
            script,
            ["--uninstall", "--bin-dir", str(workspace.bin_dir)],
            extra_path=offline_bin,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(list(workspace.bin_dir.iterdir()), [])
        self.assertFalse((workspace.root / "curl-invoked").exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_uninstall_without_installation_is_noop(self) -> None:
        workspace = self._new_workspace("noop")
        script = copy_installer(workspace.root / "script")
        offline_bin = self._offline_bin(workspace)
        result = run_installer(
            workspace,
            script,
            ["--uninstall", "--bin-dir", str(workspace.bin_dir)],
            extra_path=offline_bin,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Nothing to uninstall", result.stdout)
        self.assertEqual(list(workspace.bin_dir.iterdir()), [])
        self.assertFalse((workspace.root / "curl-invoked").exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_uninstall_preserves_unknown_state_and_reports_incomplete(self) -> None:
        workspace = self._new_workspace("unknown-state")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        state_dir = workspace.bin_dir / STATE_DIR_NAME
        unknown = state_dir / "personal.txt"
        unknown.write_bytes(b"personal state\n")
        offline_bin = self._offline_bin(workspace)
        result = run_installer(
            workspace,
            script,
            ["--uninstall", "--bin-dir", str(workspace.bin_dir)],
            extra_path=offline_bin,
        )
        self.assertEqual(result.returncode, 1)
        self.assertIn("preserved unknown", result.stderr)
        self.assertIn("incomplete cleanup", result.stderr)
        self.assertFalse((workspace.bin_dir / BINARY_NAME).exists())
        self.assertFalse((state_dir / RECEIPT_NAME).exists())
        self.assertEqual(unknown.read_bytes(), b"personal state\n")
        self.assertTrue(state_dir.is_dir())
        self.assertFalse((workspace.bin_dir / LOCK_DIR_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_uninstall_refuses_unmanaged_or_modified_state(self) -> None:
        workspace = self._new_workspace("refuse-unmanaged")
        script = copy_installer(workspace.root / "script")
        destination = workspace.bin_dir / BINARY_NAME
        destination.write_bytes(b"unmanaged binary\n")
        offline_bin = self._offline_bin(workspace)
        result = run_installer(
            workspace,
            script,
            ["--uninstall", "--bin-dir", str(workspace.bin_dir)],
            extra_path=offline_bin,
        )
        self.assertEqual(result.returncode, 1)
        self.assertEqual(destination.read_bytes(), b"unmanaged binary\n")
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME).exists())
        self.assertFalse((workspace.root / "curl-invoked").exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

        workspace = self._new_workspace("refuse-modified")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        destination = workspace.bin_dir / BINARY_NAME
        destination.write_bytes(b"modified binary\n")
        receipt = workspace.bin_dir / STATE_DIR_NAME / RECEIPT_NAME
        receipt_before = receipt.read_bytes()
        offline_bin = self._offline_bin(workspace)
        result = run_installer(
            workspace,
            script,
            ["--uninstall", "--bin-dir", str(workspace.bin_dir)],
            extra_path=offline_bin,
        )
        self.assertEqual(result.returncode, 1)
        self.assertEqual(destination.read_bytes(), b"modified binary\n")
        self.assertEqual(receipt.read_bytes(), receipt_before)
        self.assertFalse((workspace.root / "curl-invoked").exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)


if __name__ == "__main__":
    unittest.main()
