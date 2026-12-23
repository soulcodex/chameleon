"""Strict-signature installer command tests with disposable GPG identities."""

from __future__ import annotations

import shutil
import tempfile
import unittest
from pathlib import Path

from test_gpg_fixtures import (
    EphemeralIdentity,
    create_ephemeral_identity,
    sign_manifest,
    write_fake_gpg,
)
from test_install_assertions import assert_no_installer_leftovers, assert_owned_install
from test_install_fixtures import (
    DEFAULT_BINARY,
    MANIFEST_NAME,
    PREVIOUS_NAME,
    PUBLIC_KEY_NAME,
    SIGNATURE_NAME,
    STATE_DIR_NAME,
    UPGRADE_BINARY,
    InstallWorkspace,
    copy_installer,
    create_workspace,
    run_installer,
    write_release,
)
from test_install_tool_fixtures import write_fake_curl, write_fake_uname
from test_process_fixtures import require_tool


class StrictInstallerTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-strict-install-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.identity = create_ephemeral_identity()
        cls.addClassCleanup(cls.identity.cleanup)
        cls.other_identity = create_ephemeral_identity()
        cls.addClassCleanup(cls.other_identity.cleanup)

    def _new_workspace(self, name: str) -> InstallWorkspace:
        return create_workspace(self.root / f"{self._testMethodName}-{name}")

    def _prepare_base(
        self,
        workspace: InstallWorkspace,
        version: str,
        binary_bytes: bytes,
    ) -> Path:
        write_fake_curl(workspace.fake_bin, workspace.fixture_dir)
        write_fake_uname(workspace.fake_bin, "Linux", "aarch64")
        write_release(workspace.fixture_dir, version, ("linux", "arm64"), binary_bytes)
        return copy_installer(workspace.root / "script")

    def _prepare_strict_upgrade(
        self,
        workspace: InstallWorkspace,
        signer: EphemeralIdentity,
        signing_fingerprint: str | None,
    ) -> Path:
        write_release(workspace.fixture_dir, "v0.2.0", ("linux", "arm64"), UPGRADE_BINARY)
        (workspace.fixture_dir / PUBLIC_KEY_NAME).write_bytes(self.identity.public_key)
        sign_manifest(
            signer,
            workspace.fixture_dir / MANIFEST_NAME,
            workspace.fixture_dir / SIGNATURE_NAME,
            signing_fingerprint,
        )
        return copy_installer(workspace.root / "strict-script", self.identity)

    def _owned_base(self, name: str) -> InstallWorkspace:
        workspace = self._new_workspace(name)
        script = self._prepare_base(workspace, "v0.1.0", DEFAULT_BINARY)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        return workspace

    def _assert_base_unchanged(self, workspace: InstallWorkspace) -> None:
        assert_owned_install(self, workspace.bin_dir, "v0.1.0", DEFAULT_BINARY)
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME / PREVIOUS_NAME).exists())
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_strict_signature_succeeds(self) -> None:
        workspace = self._new_workspace("success")
        self._prepare_base(workspace, "v0.1.0", DEFAULT_BINARY)
        (workspace.fixture_dir / PUBLIC_KEY_NAME).write_bytes(self.identity.public_key)
        sign_manifest(
            self.identity,
            workspace.fixture_dir / MANIFEST_NAME,
            workspace.fixture_dir / SIGNATURE_NAME,
        )
        strict_script = copy_installer(workspace.root / "strict-script", self.identity)
        result = run_installer(
            workspace,
            strict_script,
            ["--strict-signature", "--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("detached OpenPGP signature verified", result.stdout)
        assert_owned_install(self, workspace.bin_dir, "v0.1.0", DEFAULT_BINARY)
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_strict_rejects_bad_or_altered_inputs_before_replacement(self) -> None:
        workspace = self._owned_base("bad-signature")
        strict_script = self._prepare_strict_upgrade(workspace, self.identity, None)
        manifest = workspace.fixture_dir / MANIFEST_NAME
        lines = manifest.read_text(encoding="ascii").splitlines()
        digest, name = lines[0].split("  ", 1)
        replacement = "0" if digest[0] != "0" else "1"
        lines[0] = f"{replacement}{digest[1:]}  {name}"
        manifest.write_text("\n".join(lines) + "\n", encoding="ascii")
        result = run_installer(
            workspace,
            strict_script,
            ["--strict-signature", "--version", "v0.2.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self._assert_base_unchanged(workspace)

        workspace = self._owned_base("altered-archive")
        strict_script = self._prepare_strict_upgrade(workspace, self.identity, None)
        archive = next(workspace.fixture_dir.glob("*0.2.0*.tar.gz"))
        with archive.open("ab") as handle:
            handle.write(b"x")
        result = run_installer(
            workspace,
            strict_script,
            ["--strict-signature", "--version", "v0.2.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self._assert_base_unchanged(workspace)

        workspace = self._owned_base("wrong-certificate")
        strict_script = self._prepare_strict_upgrade(workspace, self.identity, None)
        certificate = workspace.fixture_dir / PUBLIC_KEY_NAME
        certificate.write_bytes(certificate.read_bytes() + b"\n")
        result = run_installer(
            workspace,
            strict_script,
            ["--strict-signature", "--version", "v0.2.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self.assertIn("pinned digest", result.stderr)
        self._assert_base_unchanged(workspace)

    def test_strict_rejects_unrelated_and_primary_signers(self) -> None:
        workspace = self._owned_base("unrelated")
        strict_script = self._prepare_strict_upgrade(workspace, self.other_identity, None)
        result = run_installer(
            workspace,
            strict_script,
            ["--strict-signature", "--version", "v0.2.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self._assert_base_unchanged(workspace)

        workspace = self._owned_base("primary")
        strict_script = self._prepare_strict_upgrade(
            workspace,
            self.identity,
            self.identity.primary,
        )
        result = run_installer(
            workspace,
            strict_script,
            ["--strict-signature", "--version", "v0.2.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self._assert_base_unchanged(workspace)

    def test_strict_rejects_ambiguous_gpg_status(self) -> None:
        workspace = self._owned_base("ambiguous")
        strict_script = self._prepare_strict_upgrade(workspace, self.identity, None)
        fake_gpg_dir = workspace.root / "fake-gpg-bin"
        valid_status = (
            f"[GNUPG:] VALIDSIG {self.identity.subkey} 2026-01-01 1767225600 "
            f"0 4 0 22 8 00 {self.identity.primary}"
        )
        write_fake_gpg(
            fake_gpg_dir,
            real_gpg=require_tool("gpg"),
            verify_lines=[valid_status, valid_status],
            exit_code=0,
        )
        result = run_installer(
            workspace,
            strict_script,
            ["--strict-signature", "--version", "v0.2.0", "--bin-dir", str(workspace.bin_dir)],
            extra_path=fake_gpg_dir,
        )
        self.assertEqual(result.returncode, 1)
        self._assert_base_unchanged(workspace)


if __name__ == "__main__":
    unittest.main()
