"""Public installer lifecycle, input, and archive-safety command tests."""

from __future__ import annotations

import shutil
import tempfile
import unittest
from pathlib import Path

from test_archive_fixtures import Member
from test_install_assertions import assert_no_installer_leftovers, assert_owned_install
from test_install_fixtures import (
    BINARY_NAME,
    DEFAULT_BINARY,
    LOCK_DIR_NAME,
    MANIFEST_NAME,
    STATE_DIR_NAME,
    UPGRADE_BINARY,
    InstallWorkspace,
    copy_installer,
    create_workspace,
    documented_default_version,
    run_installer,
    write_release,
)
from test_install_tool_fixtures import write_fake_curl, write_fake_uname, write_marker_tool


class InstallerLifecycleTests(unittest.TestCase):
    def _new_workspace(self, name: str) -> InstallWorkspace:
        root = Path(tempfile.mkdtemp(prefix=f"cv-install-{name}-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        return create_workspace(root / "workspace")

    def _prepare(
        self,
        workspace: InstallWorkspace,
        version: str,
        target: tuple[str, str],
        binary_bytes: bytes,
    ) -> Path:
        write_fake_curl(workspace.fake_bin, workspace.fixture_dir)
        write_release(workspace.fixture_dir, version, target, binary_bytes)
        return copy_installer(workspace.root / "script")

    def test_clean_install_default_version(self) -> None:
        workspace = self._new_workspace("default")
        write_fake_uname(workspace.fake_bin, "Linux", "aarch64")
        script = copy_installer(workspace.root / "script")
        default_version = documented_default_version(workspace, script)
        write_fake_curl(workspace.fake_bin, workspace.fixture_dir)
        write_release(
            workspace.fixture_dir,
            default_version,
            ("linux", "arm64"),
            DEFAULT_BINARY,
        )
        result = run_installer(workspace, script, [])
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")
        self.assertIn(f"Installed chameleon {default_version}", result.stdout)
        self.assertIn("do not authenticate the publisher", result.stdout)
        bin_dir = workspace.home / ".local" / "bin"
        assert_owned_install(self, bin_dir, default_version, DEFAULT_BINARY)
        self.assertEqual(
            sorted(path.name for path in bin_dir.iterdir()),
            [STATE_DIR_NAME, BINARY_NAME],
        )
        assert_no_installer_leftovers(self, workspace, bin_dir)

    def test_clean_install_explicit_version_target_and_bin_dir(self) -> None:
        workspace = self._new_workspace("override")
        write_fake_uname(workspace.fake_bin, "Darwin", "x86_64")
        script = self._prepare(workspace, "v0.2.3", ("darwin", "amd64"), UPGRADE_BINARY)
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.2.3", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("Installed chameleon v0.2.3", result.stdout)
        assert_owned_install(self, workspace.bin_dir, "v0.2.3", UPGRADE_BINARY)
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def test_help_and_invocation_errors_are_offline(self) -> None:
        workspace = self._new_workspace("invocation")
        write_fake_uname(workspace.fake_bin, "Linux", "aarch64")
        marker = workspace.root / "curl-invoked"
        write_marker_tool(workspace.fake_bin, "curl", marker)
        script = copy_installer(workspace.root / "script")
        help_result = run_installer(workspace, script, ["--help"])
        self.assertEqual(help_result.returncode, 0, help_result.stderr)
        self.assertIn("Usage: install.sh", help_result.stdout)
        invalid_cases = (
            ["--force"],
            ["--version", "v01.2.3"],
            ["--version", "1.2.3"],
            ["--bin-dir", "../escape"],
            ["--bin-dir", "bad\npath"],
            ["--bin-dir", ""],
            ["--uninstall", "--version", "v0.1.0"],
            ["--uninstall", "--strict-signature"],
            ["--bin-dir"],
            ["--unknown"],
        )
        for arguments in invalid_cases:
            with self.subTest(arguments=arguments):
                result = run_installer(workspace, script, arguments)
                self.assertEqual(result.returncode, 2)
                self.assertTrue(result.stderr.strip())
        write_fake_uname(workspace.fake_bin, "Plan9", "x86_64")
        result = run_installer(workspace, script, [])
        self.assertEqual(result.returncode, 2)
        self.assertIn("unsupported operating system", result.stderr)
        write_fake_uname(workspace.fake_bin, "Linux", "mips")
        result = run_installer(workspace, script, [])
        self.assertEqual(result.returncode, 2)
        self.assertIn("unsupported architecture", result.stderr)
        self.assertFalse(marker.exists())
        self.assertEqual(list(workspace.tmp_dir.iterdir()), [])
        self.assertEqual(list(workspace.home.iterdir()), [])
        self.assertEqual(list(workspace.bin_dir.iterdir()), [])

    def test_install_rejects_corrupt_manifest_and_archive(self) -> None:
        workspace = self._new_workspace("corrupt-manifest")
        write_fake_uname(workspace.fake_bin, "Linux", "aarch64")
        script = self._prepare(workspace, "v0.1.0", ("linux", "arm64"), DEFAULT_BINARY)
        manifest = workspace.fixture_dir / MANIFEST_NAME
        lines = manifest.read_text(encoding="ascii").splitlines()
        selected_index = next(
            index for index, line in enumerate(lines) if "linux_arm64.tar.gz" in line
        )
        digest, name = lines[selected_index].split("  ", 1)
        replacement = "0" if digest[0] != "0" else "1"
        lines[selected_index] = f"{replacement}{digest[1:]}  {name}"
        manifest.write_text("\n".join(lines) + "\n", encoding="ascii")
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self.assertIn("SHA-256 checksum mismatch", result.stderr)
        self.assertEqual(list(workspace.bin_dir.iterdir()), [])
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

        workspace = self._new_workspace("corrupt-archive")
        write_fake_uname(workspace.fake_bin, "Linux", "aarch64")
        script = self._prepare(workspace, "v0.1.0", ("linux", "arm64"), DEFAULT_BINARY)
        archive = next(workspace.fixture_dir.glob("*.tar.gz"))
        with archive.open("ab") as handle:
            handle.write(b"x")
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self.assertIn("SHA-256 checksum mismatch", result.stderr)
        self.assertEqual(list(workspace.bin_dir.iterdir()), [])
        assert_no_installer_leftovers(self, workspace, workspace.bin_dir)

    def _assert_unsafe_archive(
        self,
        name: str,
        members: list[Member],
    ) -> None:
        workspace = self._new_workspace(f"unsafe-{name}")
        write_fake_uname(workspace.fake_bin, "Linux", "aarch64")
        write_fake_curl(workspace.fake_bin, workspace.fixture_dir)
        sentinel = workspace.tmp_dir / "sentinel.txt"
        sentinel.write_bytes(b"protected sentinel\n")
        resolved_members = [
            (str(sentinel) if member_name == "ABSOLUTE_SENTINEL" else member_name, kind, payload)
            for member_name, kind, payload in members
        ]
        write_release(
            workspace.fixture_dir,
            "v0.1.0",
            ("linux", "arm64"),
            DEFAULT_BINARY,
            members=resolved_members,
        )
        script = copy_installer(workspace.root / "script")
        result = run_installer(
            workspace,
            script,
            ["--version", "v0.1.0", "--bin-dir", str(workspace.bin_dir)],
        )
        self.assertEqual(result.returncode, 1)
        self.assertTrue(result.stderr.strip())
        self.assertEqual(sentinel.read_bytes(), b"protected sentinel\n")
        self.assertEqual(
            sorted(path.name for path in workspace.tmp_dir.iterdir()),
            ["sentinel.txt"],
        )
        self.assertEqual(list(workspace.bin_dir.iterdir()), [])
        self.assertFalse((workspace.bin_dir / LOCK_DIR_NAME).exists())
        self.assertFalse((workspace.bin_dir / STATE_DIR_NAME).exists())

    def test_install_rejects_unsafe_archive_members(self) -> None:
        cases: tuple[tuple[str, list[Member]], ...] = (
            (
                "duplicate",
                [
                    ("chameleon", "file", b"one"),
                    ("chameleon", "file", b"two"),
                ],
            ),
            (
                "dot-alias",
                [
                    ("chameleon", "file", b"one"),
                    ("./chameleon", "file", b"two"),
                ],
            ),
            (
                "subdir-alias",
                [
                    ("chameleon", "file", b"one"),
                    ("sub/chameleon", "file", b"two"),
                ],
            ),
            (
                "traversal",
                [
                    ("chameleon", "file", b"one"),
                    ("../../sentinel.txt", "file", b"overwritten"),
                ],
            ),
            (
                "absolute",
                [
                    ("chameleon", "file", b"one"),
                    ("ABSOLUTE_SENTINEL", "file", b"overwritten"),
                ],
            ),
            ("symlink", [("chameleon", "symlink", b"/etc/passwd")]),
            ("fifo", [("chameleon", "fifo", b"")]),
        )
        for name, members in cases:
            with self.subTest(case=name):
                self._assert_unsafe_archive(name, members)


if __name__ == "__main__":
    unittest.main()
