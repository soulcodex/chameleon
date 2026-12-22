"""Copied signing-helper source and synthetic GnuPG import fixtures."""

from __future__ import annotations

import os
import re
import shutil
import subprocess
from pathlib import Path

from test_gpg_fixtures import EphemeralIdentity
from test_process_fixtures import base_env, require_tool, run_bytes_process, run_text_process
from test_verifier_fixtures import RELEASE_DIR

SIGNING_MODULES = (
    "release_signing.py",
    "release_gpg.py",
    "release_gpg_records.py",
    "release_manifest.py",
)
PIN_NAMES = (
    "EXPECTED_PRIMARY_FINGERPRINT",
    "EXPECTED_SIGNING_SUBKEY_FINGERPRINT",
)


def copy_signing_source(destination: Path, primary: str, signing: str) -> Path:
    destination.mkdir(parents=True)
    module_dir = destination / "ci" / "release"
    module_dir.mkdir(parents=True)
    for name in SIGNING_MODULES:
        shutil.copyfile(RELEASE_DIR / name, module_dir / name)
    path = module_dir / "release_gpg.py"
    text = path.read_text(encoding="utf-8")
    replacements = {
        "EXPECTED_PRIMARY_FINGERPRINT": primary,
        "EXPECTED_SIGNING_SUBKEY_FINGERPRINT": signing,
    }
    for constant in PIN_NAMES:
        regex = rf'^{constant} = "[0-9A-F]{{40}}"$'
        text, count = re.subn(
            regex,
            f'{constant} = "{replacements[constant]}"',
            text,
            flags=re.MULTILINE,
        )
        if count != 1:
            raise RuntimeError(f"could not patch {constant} in copied signing source")
    path.write_text(text, encoding="utf-8")
    return destination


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


def run_signing_check(
    source_root: Path,
    workspace: Path,
    home: Path,
    primary: str,
    signing: str,
) -> subprocess.CompletedProcess[str]:
    listing = capture_secret_listing(workspace, home)
    env = _gpg_env(workspace, home)
    env["PYTHONDONTWRITEBYTECODE"] = "1"
    return run_text_process(
        [
            require_tool("python3"),
            "-B",
            str(source_root / "ci" / "release" / "release_signing.py"),
            "check-secret",
            "--secret-listing",
            str(listing),
            "--primary-fingerprint",
            primary,
            "--signing-fingerprint",
            signing,
        ],
        env,
    )


def kill_gpg_home(workspace: Path, home: Path) -> None:
    if home.is_dir():
        run_text_process(
            [require_tool("gpgconf"), "--homedir", str(home), "--kill", "all"],
            _gpg_env(workspace, home),
        )
