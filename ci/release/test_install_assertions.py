"""Shared observable-state assertions for installer command tests."""

from __future__ import annotations

import stat
import unittest
from pathlib import Path

from test_install_fixtures import (
    BINARY_NAME,
    LOCK_DIR_NAME,
    RECEIPT_NAME,
    STATE_DIR_NAME,
    InstallWorkspace,
    installer_gpg_temp_directories,
    receipt_content,
    sha256_bytes,
    sha256_file,
)


def assert_owned_install(
    case: unittest.TestCase,
    bin_dir: Path,
    version: str,
    binary_bytes: bytes,
) -> None:
    destination = bin_dir / BINARY_NAME
    case.assertTrue(destination.is_file())
    case.assertFalse(destination.is_symlink())
    case.assertEqual(destination.read_bytes(), binary_bytes)
    case.assertEqual(stat.S_IMODE(destination.stat().st_mode), 0o755)
    case.assertEqual(destination.stat().st_nlink, 1)
    state_dir = bin_dir / STATE_DIR_NAME
    case.assertTrue(state_dir.is_dir())
    case.assertFalse(state_dir.is_symlink())
    case.assertEqual(stat.S_IMODE(state_dir.stat().st_mode), 0o700)
    receipt = state_dir / RECEIPT_NAME
    case.assertTrue(receipt.is_file())
    case.assertFalse(receipt.is_symlink())
    case.assertEqual(receipt.stat().st_nlink, 1)
    case.assertEqual(
        receipt.read_bytes(),
        receipt_content(version, sha256_bytes(binary_bytes)),
    )
    case.assertEqual(stat.S_IMODE(receipt.stat().st_mode), 0o600)


def assert_no_installer_leftovers(
    case: unittest.TestCase,
    workspace: InstallWorkspace,
    bin_dir: Path,
) -> None:
    case.assertEqual(list(workspace.tmp_dir.iterdir()), [])
    if bin_dir.exists():
        case.assertEqual(list(bin_dir.glob(".chameleon-stage.*")), [])
        case.assertFalse((bin_dir / LOCK_DIR_NAME).exists())
    case.assertEqual(installer_gpg_temp_directories(), [])


def tree_hashes(root: Path) -> dict[str, str]:
    hashes: dict[str, str] = {}
    for path in sorted(root.rglob("*")):
        if path.is_file() and not path.is_symlink():
            hashes[str(path.relative_to(root))] = sha256_file(path)
    return hashes
