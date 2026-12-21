"""Pinned release trust-anchor loading and isolated GnuPG execution."""

from __future__ import annotations

import hashlib
import os
import shutil
import subprocess
import tempfile
from collections.abc import Generator
from contextlib import contextmanager
from pathlib import Path

from release_gpg_records import parse_gpg_status, verify_public_key_binding
from release_manifest import fail

EXPECTED_PRIMARY_FINGERPRINT = "1781C33D55EEC979A3C5594E2F60D57F220DA3DC"
EXPECTED_SIGNING_SUBKEY_FINGERPRINT = "30E189024E33B36CA07F2A1D7B89A1C55F72C69D"
EXPECTED_PUBLIC_KEY_SHA256 = "731c598b853e73a5c7f13d9e965f8f711717810d9aa648c7d65372f6fcc46c03"

SOURCE_ROOT = Path(__file__).resolve().parents[2]
TRUST_ANCHOR_PATH = SOURCE_ROOT / "release" / "public.asc"
GPG_COMMON_ARGS = (
    "--no-options",
    "--batch",
    "--no-tty",
    "--no-autostart",
    "--no-auto-key-retrieve",
    "--auto-key-locate",
    "clear",
)
DIAGNOSTIC_LIMIT = 500


def load_pinned_public_key() -> bytes:
    """Read the release certificate after checking its pinned SHA256 digest."""
    path = TRUST_ANCHOR_PATH
    if path.is_symlink() or not path.is_file():
        fail(f"release public certificate is missing, not regular, or a symlink: {path}")
    data = path.read_bytes()
    actual = hashlib.sha256(data).hexdigest()
    if actual != EXPECTED_PUBLIC_KEY_SHA256:
        fail(
            f"release public certificate SHA256 {actual} does not match the repository trust anchor"
        )
    return data


def _gpg_env(private_root: Path, home: Path) -> dict[str, str]:
    owner_home = private_root / "home"
    temp_dir = private_root / "tmp"
    owner_home.mkdir(mode=0o700, exist_ok=True)
    temp_dir.mkdir(mode=0o700, exist_ok=True)
    return {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "HOME": str(owner_home),
        "GNUPGHOME": str(home),
        "TMPDIR": str(temp_dir),
        "LC_ALL": "C",
        "LANG": "C",
    }


def _run_gpg(args: list[str], env: dict[str, str]) -> subprocess.CompletedProcess[str]:
    binary = shutil.which("gpg")
    if binary is None:
        fail("could not run gpg: gpg is not available on PATH")
    try:
        return subprocess.run(  # noqa: S603
            [binary, *args],
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            env=env,
            check=False,
        )
    except OSError as error:
        fail(f"could not run gpg: {error}")


def _failure_detail(result: subprocess.CompletedProcess[str]) -> str:
    text = (result.stderr or result.stdout or "").strip()
    if not text:
        return f"exit status {result.returncode}"
    return text[-DIAGNOSTIC_LIMIT:]


def _import_public_key(
    home: Path,
    env: dict[str, str],
    public_key: bytes,
    private_root: Path,
) -> None:
    cert_path = private_root / "public.asc"
    cert_path.write_bytes(public_key)
    result = _run_gpg(
        [*GPG_COMMON_ARGS, "--homedir", str(home), "--import", str(cert_path)],
        env,
    )
    if result.returncode != 0:
        fail(f"gpg could not import the release public certificate: {_failure_detail(result)}")


def _check_public_key_binding(home: Path, env: dict[str, str]) -> None:
    result = _run_gpg(
        [
            *GPG_COMMON_ARGS,
            "--homedir",
            str(home),
            "--with-colons",
            "--with-fingerprint",
            "--with-subkey-fingerprint",
            "--check-sigs",
        ],
        env,
    )
    if result.returncode != 0:
        fail(f"gpg could not inspect the release public certificate: {_failure_detail(result)}")
    verify_public_key_binding(
        result.stdout,
        EXPECTED_PRIMARY_FINGERPRINT,
        EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
    )


def _verify_detached_in_home(
    home: Path,
    env: dict[str, str],
    manifest: Path,
    signature: Path,
) -> None:
    result = _run_gpg(
        [
            *GPG_COMMON_ARGS,
            "--homedir",
            str(home),
            "--status-fd=1",
            "--verify",
            str(signature),
            str(manifest),
        ],
        env,
    )
    parse_gpg_status(
        result.stdout,
        EXPECTED_PRIMARY_FINGERPRINT,
        EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
    )
    if result.returncode != 0:
        fail(f"GPG rejected the checksum signature: {_failure_detail(result)}")


@contextmanager
def _isolated_trusted_keyring() -> Generator[tuple[Path, dict[str, str]], None, None]:
    public_key = load_pinned_public_key()
    with tempfile.TemporaryDirectory(prefix="cv-gpg-", dir="/tmp") as temporary:
        private_root = Path(temporary)
        owner_home = private_root / "home"
        owner_home.mkdir(mode=0o700)
        home = owner_home / "gnupg"
        home.mkdir(mode=0o700)
        env = _gpg_env(private_root, home)
        _import_public_key(home, env, public_key, private_root)
        _check_public_key_binding(home, env)
        yield home, env


def validate_trust_anchor() -> None:
    """Validate the pinned public certificate using an isolated temporary GNUPGHOME."""
    with _isolated_trusted_keyring():
        pass


def verify_detached_signature(manifest: Path, signature: Path) -> None:
    """Verify a detached signature on a manifest under the fixed release trust anchor."""
    with _isolated_trusted_keyring() as (home, env):
        _verify_detached_in_home(home, env, manifest, signature)
