"""Synthetic GnuPG import and secret-listing fixtures."""

from __future__ import annotations

import os
from pathlib import Path

from test_gpg_fixtures import EphemeralIdentity
from test_process_fixtures import base_env, require_tool, run_bytes_process, run_text_process


def _gpg_env(workspace: Path, home: Path) -> dict[str, str]:
    env = base_env(workspace)
    env["GNUPGHOME"] = str(home)
    env["HOME"] = str(workspace / "home")
    return env


def export_secret(identity: EphemeralIdentity, workspace: Path, *, subkeys_only: bool) -> bytes:
    gpg = require_tool("gpg")
    mode = "--export-secret-subkeys" if subkeys_only else "--export-secret-keys"
    result = run_bytes_process(
        [
            gpg,
            "--batch",
            "--no-tty",
            "--pinentry-mode",
            "loopback",
            "--passphrase",
            "",
            "--homedir",
            str(identity.home),
            mode,
            identity.primary,
        ],
        identity.env,
    )
    if result.returncode != 0 or not result.stdout.strip():
        raise RuntimeError("fixture secret export failed")
    export_path = workspace / "secret-export.gpg"
    export_path.write_bytes(result.stdout)
    return result.stdout


def import_secret(workspace: Path, home: Path, export_path: Path) -> dict[str, str]:
    home.mkdir(mode=0o700, parents=True, exist_ok=True)
    os.chmod(home, 0o700)
    env = _gpg_env(workspace, home)
    result = run_text_process(
        [
            require_tool("gpg"),
            "--batch",
            "--yes",
            "--homedir",
            str(home),
            "--import",
            str(export_path),
        ],
        env,
    )
    if result.returncode != 0:
        raise RuntimeError(f"fixture secret import failed: {result.stderr}")
    return env


def capture_secret_listing(workspace: Path, home: Path) -> Path:
    result = run_text_process(
        [
            require_tool("gpg"),
            "--no-options",
            "--batch",
            "--no-tty",
            "--no-autostart",
            "--no-auto-key-retrieve",
            "--auto-key-locate",
            "clear",
            "--with-colons",
            "--with-fingerprint",
            "--with-subkey-fingerprint",
            "--list-secret-keys",
            "--homedir",
            str(home),
        ],
        _gpg_env(workspace, home),
    )
    if result.returncode != 0:
        raise RuntimeError(f"fixture secret listing failed: {result.stderr}")
    path = workspace / "secret-listing.colon"
    path.write_text(result.stdout, encoding="utf-8")
    return path


def kill_gpg_home(workspace: Path, home: Path) -> None:
    if home.is_dir():
        run_text_process(
            [require_tool("gpgconf"), "--homedir", str(home), "--kill", "all"],
            _gpg_env(workspace, home),
        )
