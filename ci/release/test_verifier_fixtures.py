"""Real verifier trust-input fixtures and repository CLI subprocess runner."""

from __future__ import annotations

import hashlib
import os
import shutil
import subprocess
import sys
import tempfile
from collections.abc import Generator
from contextlib import contextmanager
from pathlib import Path
from unittest import mock

import release_archive
import release_gpg
from test_go_fixtures import TinyProject
from test_gpg_fixtures import EphemeralIdentity
from test_process_fixtures import base_env, require_tool, run_text_process

REPO_ROOT = Path(__file__).resolve().parents[2]
RELEASE_DIR = REPO_ROOT / "ci" / "release"
PROJECT_FILES = ("LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md")
GPG_CHECK_CAPTURE = "public-key-check-sigs.txt"
GPG_STATUS_CAPTURE = "SHA256SUMS.status.txt"
GPG_STDERR_CAPTURE = "SHA256SUMS.stderr.txt"
GPG_RETURNCODE_CAPTURE = "SHA256SUMS.returncode.txt"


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


def write_build_info_captures(directory: Path, project: TinyProject) -> Path:
    go_binary = require_tool("go")
    directory.mkdir(parents=True, exist_ok=True)
    env = {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "LC_ALL": "C",
        "LANG": "C",
        "GOENV": "off",
        "GOTOOLCHAIN": "local",
        "GOPROXY": "off",
        "GOSUMDB": "off",
        "GOTELEMETRY": "off",
        "GOWORK": "off",
    }
    for (os_name, arch), binary in project.binaries.items():
        result = run_text_process([go_binary, "version", "-m", str(binary)], env)
        if result.returncode != 0:
            raise RuntimeError(f"fixture go version -m failed: {result.stderr}")
        (directory / f"{os_name}_{arch}.buildinfo.txt").write_text(result.stdout, encoding="utf-8")
        digest = hashlib.sha256(binary.read_bytes()).hexdigest()
        (directory / f"{os_name}_{arch}.sha256.txt").write_text(
            f"{digest}  {binary.name}\n", encoding="ascii"
        )
    return directory


def write_gpg_capture_files(
    directory: Path,
    *,
    public_key_check: str,
    status: str,
    returncode: str,
    stderr: str = "",
) -> Path:
    directory.mkdir(parents=True, exist_ok=True)
    (directory / GPG_CHECK_CAPTURE).write_text(public_key_check, encoding="utf-8")
    (directory / GPG_STATUS_CAPTURE).write_text(status, encoding="utf-8")
    (directory / GPG_STDERR_CAPTURE).write_text(stderr, encoding="utf-8")
    (directory / GPG_RETURNCODE_CAPTURE).write_text(returncode, encoding="utf-8")
    return directory


def write_gpg_captures(
    directory: Path,
    identity: EphemeralIdentity,
    manifest: Path,
    signature: Path,
) -> dict[str, str]:
    gpg = require_tool("gpg")
    gpgconf = require_tool("gpgconf")
    public_key = identity.public_key
    with tempfile.TemporaryDirectory(prefix="cv-gpgcapture-") as temporary:
        root = Path(temporary)
        home = root / "home"
        home.mkdir(mode=0o700)
        os.chmod(home, 0o700)
        env = base_env(root)
        env["GNUPGHOME"] = str(home)
        env["HOME"] = str(root / "owner-home")
        public_path = root / "public.asc"
        public_path.write_bytes(public_key)
        imported = run_text_process(
            [gpg, "--batch", "--no-tty", "--homedir", str(home), "--import", str(public_path)],
            env,
        )
        if imported.returncode != 0:
            raise RuntimeError(f"fixture public import failed: {imported.stderr}")
        check = run_text_process(
            [
                gpg,
                "--homedir",
                str(home),
                "--batch",
                "--with-colons",
                "--with-fingerprint",
                "--with-subkey-fingerprint",
                "--check-sigs",
            ],
            env,
        )
        if check.returncode != 0:
            raise RuntimeError(f"fixture public key check failed: {check.stderr}")
        verified = run_text_process(
            [
                gpg,
                "--homedir",
                str(home),
                "--batch",
                "--no-tty",
                "--no-auto-key-retrieve",
                "--status-fd",
                "1",
                "--verify",
                str(signature),
                str(manifest),
            ],
            env,
        )
        run_text_process([gpgconf, "--homedir", str(home), "--kill", "all"], env)
    texts = {
        "public_key_check": check.stdout,
        "status": verified.stdout,
        "stderr": verified.stderr,
        "returncode": f"{verified.returncode}\n",
    }
    write_gpg_capture_files(
        directory,
        public_key_check=texts["public_key_check"],
        status=texts["status"],
        returncode=texts["returncode"],
        stderr=texts["stderr"],
    )
    return texts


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
