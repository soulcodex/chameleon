"""Ownership refusal, owned upgrade, and fail-stop installer command tests."""

from __future__ import annotations

import os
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
from test_install_tool_fixtures import write_fake_curl, write_fake_uname


class InstallerOwnershipTests(unittest.TestCase):
    def _new_workspace(self, name: str) -> InstallWorkspace:
        root = Path(tempfile.mkdtemp(prefix=f"cv-owner-{name}-"))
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

    def test_unmanaged_regular_file_is_preserved(self) -> None:
        workspace = self._new_workspace("regular")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        destination = workspace.bin_dir / BINARY_NAME
        destination.write_bytes(b"unmanaged file\n")
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 1)
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME).exists())
        self.assertEqual(destination.read_bytes(), b"unmanaged file\n")
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_unmanaged_directory_is_preserved(self) -> None:
        workspace = self._new_workspace("directory")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        destination = workspace.bin_dir / BINARY_NAME
        destination.mkdir()
        (destination / "inside").write_bytes(b"inside\n")
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 1)
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME).exists())
        self.assertTrue(destination.is_dir())
        self.assertEqual((destination / "inside").read_bytes(), b"inside\n")
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_unmanaged_symlink_is_preserved(self) -> None:
        workspace = self._new_workspace("symlink")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        destination = workspace.bin_dir / BINARY_NAME
        outside = workspace.root / "outside"
        outside.write_bytes(DEFAULT_BINARY)
        os.symlink(outside, destination)
        state_dir = workspace.bin_dir / STATE_DIR_NAME
        state_dir.mkdir(mode=0o700)
        os.chmod(state_dir, 0o700)
        receipt = state_dir / RECEIPT_NAME
        receipt.write_bytes(receipt_content("v0.1.0", sha256_bytes(DEFAULT_BINARY)))
        os.chmod(receipt, 0o600)
        receipt_before = receipt.read_bytes()
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 1)
        self.assertTrue(destination.is_symlink())
        self.assertEqual(outside.read_bytes(), DEFAULT_BINARY)
        self.assertEqual(receipt.read_bytes(), receipt_before)
        self.assertFalse((state_dir / PREVIOUS_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_unmanaged_hardlink_is_preserved(self) -> None:
        workspace = self._new_workspace("hardlink")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        destination = workspace.bin_dir / BINARY_NAME
        outside = workspace.root / "outside"
        outside.write_bytes(DEFAULT_BINARY)
        os.link(outside, destination)
        state_dir = workspace.bin_dir / STATE_DIR_NAME
        state_dir.mkdir(mode=0o700)
        os.chmod(state_dir, 0o700)
        receipt = state_dir / RECEIPT_NAME
        receipt.write_bytes(receipt_content("v0.1.0", sha256_bytes(DEFAULT_BINARY)))
        os.chmod(receipt, 0o600)
        receipt_before = receipt.read_bytes()
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 1)
        self.assertEqual(destination.stat().st_nlink, 2)
        self.assertEqual(outside.read_bytes(), DEFAULT_BINARY)
        self.assertEqual(receipt.read_bytes(), receipt_before)
        self.assertFalse((state_dir / PREVIOUS_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_homebrew_cellar_and_unknown_state_symlink_are_refused(self) -> None:
        workspace = self._new_workspace("cellar")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        cellar_bin = workspace.root / "opt" / "homebrew" / "Cellar" / "chameleon" / "0.1.0" / "bin"
        cellar_bin.mkdir(parents=True)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(cellar_bin)],
        )
        self.assertEqual(result.returncode, 1)
        self.assertIn("Homebrew Cellar", result.stderr)
        self.assertEqual(list(cellar_bin.iterdir()), [])
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

        workspace = self._new_workspace("state-symlink")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        external = workspace.root / "external-state"
        external.mkdir()
        state_dir = workspace.bin_dir / STATE_DIR_NAME
        os.symlink(external, state_dir)
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 1)
        self.assertTrue(state_dir.is_symlink())
        self.assertEqual(list(external.iterdir()), [])
        self.assertFalse((workspace.bin_dir / BINARY_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_invalid_receipts_are_refused_unchanged(self) -> None:
        receipts = (
            b"not a receipt\n",
            receipt_content("v0.1.0", "0" * 64),
            b"format=chameleon-install-receipt-v1\nversion=v0.1.0\nsha256=short\n",
            b"format=chameleon-install-receipt-v1\nversion=v01.0.0\nsha256=" + b"0" * 64 + b"\n",
            b"format=chameleon-install-receipt-v1\nversion=v0.1.0\nsha256="
            + b"0" * 64
            + b"\nextra=1\n",
        )
        for index, receipt_bytes in enumerate(receipts):
            with self.subTest(case=index):
                workspace = self._new_workspace(f"receipt-{index}")
                script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
                destination = workspace.bin_dir / BINARY_NAME
                destination.write_bytes(b"current binary\n")
                state_dir = workspace.bin_dir / STATE_DIR_NAME
                state_dir.mkdir(mode=0o700)
                os.chmod(state_dir, 0o700)
                receipt = state_dir / RECEIPT_NAME
                receipt.write_bytes(receipt_bytes)
                os.chmod(receipt, 0o600)
                result = self._install(workspace, script)
                self.assertEqual(result.returncode, 1)
                self.assertEqual(destination.read_bytes(), b"current binary\n")
                self.assertEqual(receipt.read_bytes(), receipt_bytes)
                self.assertFalse((state_dir / PREVIOUS_NAME).exists())
                assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_modified_binary_or_receipt_is_refused(self) -> None:
        workspace = self._new_workspace("modified-binary")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 0, result.stderr)
        destination = workspace.bin_dir / BINARY_NAME
        destination.write_bytes(b"modified binary\n")
        receipt = workspace.bin_dir / STATE_DIR_NAME / RECEIPT_NAME
        receipt_before = receipt.read_bytes()
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 1)
        self.assertIn("do not agree", result.stderr)
        self.assertEqual(destination.read_bytes(), b"modified binary\n")
        self.assertEqual(receipt.read_bytes(), receipt_before)
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME / PREVIOUS_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

        workspace = self._new_workspace("modified-receipt")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 0, result.stderr)
        destination = workspace.bin_dir / BINARY_NAME
        destination_before = destination.read_bytes()
        receipt = workspace.bin_dir / STATE_DIR_NAME / RECEIPT_NAME
        receipt.write_bytes(b"tampered receipt\n")
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 1)
        self.assertIn("receipt is invalid or modified", result.stderr)
        self.assertEqual(destination.read_bytes(), destination_before)
        self.assertEqual(receipt.read_bytes(), b"tampered receipt\n")
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME / PREVIOUS_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_owned_upgrade_noop_and_retained_previous(self) -> None:
        workspace = self._new_workspace("upgrade")
        script = self._prepare(workspace, "v0.1.0", DEFAULT_BINARY)
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 0, result.stderr)
        assert_owned_install(self, workspace.bin_dir, "v0.1.0", DEFAULT_BINARY)
        result = self._install(workspace, script)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("already installed", result.stdout)
        self.assertIn("no changes made", result.stdout)
        self.assertIn("do not authenticate the publisher", result.stdout)
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME / PREVIOUS_NAME).exists())

        write_release(workspace.fixture_dir, "v0.2.0", ("linux", "arm64"), UPGRADE_BINARY)
        result = self._install(workspace, script, "v0.2.0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Retained previous binary and receipt", result.stdout)
        assert_owned_install(self, workspace.bin_dir, "v0.2.0", UPGRADE_BINARY)
        state_dir = workspace.bin_dir / STATE_DIR_NAME
        previous = state_dir / PREVIOUS_NAME
        previous_receipt = state_dir / PREVIOUS_RECEIPT_NAME
        self.assertEqual(previous.read_bytes(), DEFAULT_BINARY)
        self.assertEqual(previous.stat().st_mode & 0o777, 0o755)
        self.assertEqual(
            previous_receipt.read_bytes(),
            receipt_content("v0.1.0", sha256_bytes(DEFAULT_BINARY)),
        )
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

        result = self._install(workspace, script, "v0.2.0")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(previous.read_bytes(), DEFAULT_BINARY)
        self.assertEqual(
            previous_receipt.read_bytes(),
            receipt_content("v0.1.0", sha256_bytes(DEFAULT_BINARY)),
        )
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)


if __name__ == "__main__":
    unittest.main()
