"""Real verifier trust-input fixtures and repository CLI subprocess runner."""

from __future__ import annotations

import hashlib
import os
import shutil
import subprocess
import sys
from collections.abc import Generator
from contextlib import contextmanager
from pathlib import Path
from unittest import mock

import release_archive
import release_gpg
from test_process_fixtures import run_text_process

REPO_ROOT = Path(__file__).resolve().parents[2]
RELEASE_DIR = REPO_ROOT / "ci" / "release"
PROJECT_FILES = ("LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md")


def create_attribution_source(destination: Path) -> Path:
    destination.mkdir(parents=True, exist_ok=True)
    for name in PROJECT_FILES:
        shutil.copyfile(REPO_ROOT / name, destination / name)
    return destination


@contextmanager
def patched_trust_inputs(
    *,
    primary: str,
    subkey: str,
    public_key: bytes,
    trust_anchor_path: Path,
    source_root: Path,
) -> Generator[None, None, None]:
    with (
        mock.patch.object(release_gpg, "EXPECTED_PRIMARY_FINGERPRINT", primary),
        mock.patch.object(release_gpg, "EXPECTED_SIGNING_SUBKEY_FINGERPRINT", subkey),
        mock.patch.object(
            release_gpg,
            "EXPECTED_PUBLIC_KEY_SHA256",
            hashlib.sha256(public_key).hexdigest(),
        ),
        mock.patch.object(release_gpg, "TRUST_ANCHOR_PATH", trust_anchor_path),
        mock.patch.object(release_archive, "SOURCE_ROOT", source_root),
    ):
        yield


def cli_env(tmp_dir: Path, extra_path: Path | None = None) -> dict[str, str]:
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
    env = cli_env(tmp_dir, extra_path)
    if env_extra:
        env.update(env_extra)
    command = [sys.executable, str(source_root / "ci" / "release" / "verify.py"), *arguments]
    return run_text_process(command, env, source_root)
