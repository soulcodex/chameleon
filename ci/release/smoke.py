#!/usr/bin/env python3
"""Smoke the real Linux release binary's version, init, check, and schema contract."""

from __future__ import annotations

import argparse
import os
import platform
import stat
import subprocess
import sys
import tarfile
import tempfile
from pathlib import Path
from typing import NoReturn

sys.dont_write_bytecode = True

from release_manifest import (  # noqa: E402
    ReleaseVerificationError,
    expected_archives,
    resolve_release_version,
    validate_commit_sha,
)

BINARY_NAME = "chameleon"
MANIFEST_NAME = "chameleon.yaml"
SCHEMA_PREFIX = (
    "# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/"
)
CONTAINER_UID = 65534
COMMAND_TIMEOUT_SECONDS = 30
MAX_DIAGNOSTIC = 500
MACHINE_ARCHES = {
    "x86_64": "amd64",
    "amd64": "amd64",
    "aarch64": "arm64",
    "arm64": "arm64",
}


class SmokeError(ValueError):
    """Raised when the release binary fails the Linux smoke contract."""


def fail(message: str) -> NoReturn:
    raise SmokeError(message)


def _require_isolated_linux() -> None:
    if not sys.platform.startswith("linux"):
        fail("smoke.py runs only in the pinned Linux Docker environment")
    if os.geteuid() != CONTAINER_UID:
        fail(f"smoke.py requires the isolated container UID {CONTAINER_UID}")
    if Path("/var/run/docker.sock").exists():
        fail("smoke.py must not run with a Docker socket mounted")


def _linux_target(tag: str) -> str:
    machine = platform.machine().lower()
    arch = MACHINE_ARCHES.get(machine)
    if arch is None:
        fail(f"unsupported container architecture for smoke: {machine}")
    version = resolve_release_version(tag)
    archives = expected_archives(version)
    matches = [
        name
        for name, target in archives.items()
        if target.os_name == "linux" and target.arch == arch
    ]
    if len(matches) != 1:
        fail("matching Linux release archive is not uniquely defined")
    return matches[0]


def _require_regular(path: Path, label: str) -> None:
    try:
        mode = path.lstat().st_mode
    except OSError:
        fail(f"{label} is missing: {path.name}")
    if stat.S_ISLNK(mode) or not stat.S_ISREG(mode):
        fail(f"{label} is not a regular file: {path.name}")


def _read_binary(archive_path: Path) -> bytes:
    _require_regular(archive_path, "Linux release archive")
    binary: bytes | None = None
    try:
        with tarfile.open(archive_path, "r:gz") as archive:
            for member in archive:
                if member.name != BINARY_NAME:
                    continue
                if binary is not None:
                    fail("release archive contains duplicate chameleon members")
                if not member.isreg():
                    fail("release archive chameleon member is not a regular file")
                data_file = archive.extractfile(member)
                if data_file is None:
                    fail("release archive chameleon member has no readable data")
                with data_file:
                    binary = data_file.read()
    except (tarfile.TarError, OSError, EOFError) as error:
        fail(f"could not read Linux release archive: {error}")
    if not binary:
        fail("release archive is missing a nonempty chameleon binary")
    return binary


def _scrubbed_env(workspace: Path) -> dict[str, str]:
    paths = {
        "home": workspace / "home",
        "config": workspace / "config",
        "data": workspace / "data",
        "cache": workspace / "cache",
        "state": workspace / "state",
        "tmp": workspace / "tmp",
        "gnupg": workspace / "gnupg",
    }
    for directory in paths.values():
        directory.mkdir(mode=0o700, exist_ok=True)
    return {
        "PATH": "/usr/local/bin:/usr/bin:/bin",
        "HOME": str(paths["home"]),
        "XDG_CONFIG_HOME": str(paths["config"]),
        "XDG_DATA_HOME": str(paths["data"]),
        "XDG_CACHE_HOME": str(paths["cache"]),
        "XDG_STATE_HOME": str(paths["state"]),
        "TMPDIR": str(paths["tmp"]),
        "GNUPGHOME": str(paths["gnupg"]),
        "LC_ALL": "C",
        "LANG": "C",
    }


def _run_binary(
    binary: Path,
    arguments: list[str],
    env: dict[str, str],
    cwd: Path,
) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run(  # noqa: S603
            [str(binary), *arguments],
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            env=env,
            cwd=str(cwd),
            check=False,
            timeout=COMMAND_TIMEOUT_SECONDS,
        )
    except (OSError, subprocess.TimeoutExpired) as error:
        fail(f"could not execute chameleon {' '.join(arguments)}: {error}")


def _diagnostic(result: subprocess.CompletedProcess[str]) -> str:
    text = (result.stderr or result.stdout or "").strip()
    return text[-MAX_DIAGNOSTIC:] if text else f"exit status {result.returncode}"


def _verify_version(binary: Path, version: str, sha: str, env: dict[str, str], cwd: Path) -> None:
    result = _run_binary(binary, ["version"], env, cwd)
    expected = f"chameleon {version} ({sha})\n"
    if result.returncode != 0 or result.stdout != expected or result.stderr:
        fail(
            "release binary version output does not match the injected identity: "
            f"{_diagnostic(result)}"
        )


def _verify_init_and_check(
    binary: Path,
    tag: str,
    root: Path,
    env: dict[str, str],
    cwd: Path,
) -> None:
    initialized = _run_binary(binary, ["init", str(root)], env, cwd)
    if initialized.returncode != 0:
        fail(f"release binary init failed: {_diagnostic(initialized)}")
    manifest = root / MANIFEST_NAME
    _require_regular(manifest, "generated manifest")
    try:
        lines = manifest.read_text(encoding="utf-8").splitlines()
    except OSError as error:
        fail(f"cannot read generated manifest: {error}")
    expected_header = f"{SCHEMA_PREFIX}{tag}/schemas/chameleon.schema.json"
    if not lines or lines[0] != expected_header:
        fail("generated manifest schema header does not use the canonical release tag")
    checked = _run_binary(binary, ["check", "--root", str(root)], env, cwd)
    if checked.returncode != 0:
        fail(f"release binary check failed after generic init: {_diagnostic(checked)}")


def _run_smoke(bundle: Path, tag: str, sha: str) -> None:
    _require_isolated_linux()
    validate_commit_sha(sha)
    version = resolve_release_version(tag)
    archive_path = bundle / _linux_target(tag)
    binary_bytes = _read_binary(archive_path)
    with tempfile.TemporaryDirectory(prefix="cv-smoke-") as temporary:
        workspace = Path(temporary)
        binary = workspace / BINARY_NAME
        binary.write_bytes(binary_bytes)
        binary.chmod(0o755)
        env = _scrubbed_env(workspace)
        root = workspace / "harness"
        _verify_version(binary, version, sha, env, workspace)
        _verify_init_and_check(binary, tag, root, env, workspace)


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="smoke.py")
    parser.add_argument("--bundle", required=True, type=Path)
    parser.add_argument("--tag", required=True)
    parser.add_argument("--sha", required=True)
    return parser


def main(argv: list[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    try:
        _run_smoke(args.bundle, args.tag, args.sha)
    except (SmokeError, ReleaseVerificationError, OSError) as error:
        print(f"smoke.py: {error}", file=sys.stderr)
        return 1
    print(f"smoke.py: verified Linux release binary {args.tag} {args.sha}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
