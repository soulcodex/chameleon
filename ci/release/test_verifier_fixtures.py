"""Verifier source-copy and CLI subprocess fixtures."""

from __future__ import annotations

import hashlib
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

from test_process_fixtures import run_text_process

REPO_ROOT = Path(__file__).resolve().parents[2]
RELEASE_DIR = REPO_ROOT / "ci" / "release"
PROJECT_FILES = ("LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md")
PRODUCTION_MODULES = (
    "verify.py",
    "release_bundle.py",
    "release_manifest.py",
    "release_archive.py",
    "release_buildinfo.py",
    "release_gpg.py",
    "release_gpg_records.py",
)
PIN_CONSTANTS = (
    "EXPECTED_PRIMARY_FINGERPRINT",
    "EXPECTED_SIGNING_SUBKEY_FINGERPRINT",
    "EXPECTED_PUBLIC_KEY_SHA256",
)


def _patch_pins(
    module_path: Path,
    primary: str,
    subkey: str,
    public_key: bytes,
) -> None:
    text = module_path.read_text(encoding="utf-8")
    replacements = {
        "EXPECTED_PRIMARY_FINGERPRINT": primary,
        "EXPECTED_SIGNING_SUBKEY_FINGERPRINT": subkey,
        "EXPECTED_PUBLIC_KEY_SHA256": hashlib.sha256(public_key).hexdigest(),
    }
    for constant in PIN_CONSTANTS:
        pattern = rf'^{constant} = "[0-9A-Fa-f]+"$'
        text, count = re.subn(
            pattern,
            f'{constant} = "{replacements[constant]}"',
            text,
            flags=re.MULTILINE,
        )
        if count != 1:
            raise RuntimeError(f"could not patch {constant} in copied release_gpg.py")
    module_path.write_text(text, encoding="utf-8")


def copy_verifier_source(
    destination: Path,
    *,
    public_key: bytes | None = None,
    primary: str | None = None,
    subkey: str | None = None,
    patch_pins: bool = False,
) -> Path:
    destination.mkdir(parents=True)
    for name in PROJECT_FILES:
        shutil.copyfile(REPO_ROOT / name, destination / name)
    module_dir = destination / "ci" / "release"
    module_dir.mkdir(parents=True)
    for name in PRODUCTION_MODULES:
        shutil.copyfile(RELEASE_DIR / name, module_dir / name)
    (destination / "release").mkdir()
    if public_key is None:
        cert_bytes = (REPO_ROOT / "release" / "public.asc").read_bytes()
    else:
        cert_bytes = public_key
    (destination / "release" / "public.asc").write_bytes(cert_bytes)
    if patch_pins:
        if primary is None or subkey is None:
            raise ValueError("primary and subkey are required for pin patching")
        _patch_pins(module_dir / "release_gpg.py", primary, subkey, cert_bytes)
    return destination


def _cli_env(tmp_dir: Path, extra_path: Path | None) -> dict[str, str]:
    base = tmp_dir.parent
    home = base / "cli-home"
    home.mkdir(parents=True, exist_ok=True)
    path = os.environ.get("PATH", "/usr/bin:/bin")
    if extra_path is not None:
        path = f"{extra_path}{os.pathsep}{path}"
    return {
        "PATH": path,
        "HOME": str(home),
        "TMPDIR": str(tmp_dir),
        "GNUPGHOME": str(base / "inherited-owner-gnupg"),
        "XDG_CONFIG_HOME": str(base / "cli-config"),
        "XDG_CACHE_HOME": str(base / "cli-cache"),
        "XDG_DATA_HOME": str(base / "cli-data"),
        "XDG_STATE_HOME": str(base / "cli-state"),
        "LC_ALL": "C",
        "LANG": "C",
    }


def run_verify(
    source_root: Path,
    arguments: list[str],
    *,
    tmp_dir: Path,
    extra_path: Path | None = None,
    env_extra: dict[str, str] | None = None,
) -> subprocess.CompletedProcess[str]:
    tmp_dir.mkdir(parents=True, exist_ok=True)
    env = _cli_env(tmp_dir, extra_path)
    if env_extra:
        env.update(env_extra)
    command = [sys.executable, str(source_root / "ci" / "release" / "verify.py"), *arguments]
    return run_text_process(command, env, source_root)
