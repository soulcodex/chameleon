"""Disposable ephemeral GnuPG identities and signatures for verifier tests."""

from __future__ import annotations

import os
import shlex
import shutil
import tempfile
from dataclasses import dataclass
from pathlib import Path

from test_process_fixtures import base_env, require_tool, run_bytes_process, run_text_process

SIGNING_KEY_ALGORITHM = "ed25519"
SIGNING_KEY_USAGE = "sign"
SIGNING_KEY_EXPIRY = "1y"
TEST_USER_ID = "Chameleon Test Signer <test@example.invalid>"
FPR_FIELD_INDEX = 9
MIN_FINGERPRINT_LINES = 2


@dataclass
class EphemeralIdentity:
    workspace: Path
    home: Path
    primary: str
    subkey: str
    public_key: bytes
    env: dict[str, str]

    def cleanup(self) -> None:
        gpgconf = require_tool("gpgconf")
        run_text_process(
            [gpgconf, "--homedir", str(self.home), "--kill", "all"],
            self.env,
        )
        shutil.rmtree(self.workspace, ignore_errors=True)


def _fixture_gpg_env(workspace: Path, home: Path) -> dict[str, str]:
    env = base_env(workspace)
    env["GNUPGHOME"] = str(home)
    env["HOME"] = str(workspace / "home")
    return env


def _run_gpg_text(args: list[str], env: dict[str, str]) -> str:
    gpg = require_tool("gpg")
    result = run_text_process([gpg, *args], env)
    if result.returncode != 0:
        raise RuntimeError(f"fixture gpg failed ({result.returncode}): {result.stderr}")
    return result.stdout


def _fingerprints(output: str) -> list[str]:
    fingerprints: list[str] = []
    for line in output.splitlines():
        fields = line.split(":")
        if fields[0] == "fpr":
            fingerprints.append(fields[FPR_FIELD_INDEX].upper())
    return fingerprints


def _generate_primary(env: dict[str, str]) -> str:
    _run_gpg_text(
        [
            "--batch",
            "--no-tty",
            "--pinentry-mode",
            "loopback",
            "--passphrase",
            "",
            "--quick-generate-key",
            TEST_USER_ID,
            SIGNING_KEY_ALGORITHM,
            SIGNING_KEY_USAGE,
            SIGNING_KEY_EXPIRY,
        ],
        env,
    )
    listing = _run_gpg_text(["--batch", "--with-colons", "--list-keys"], env)
    fingerprints = _fingerprints(listing)
    if not fingerprints:
        raise RuntimeError("fixture primary fingerprint was not found")
    return fingerprints[0]


def _add_signing_subkey(primary: str, env: dict[str, str]) -> str:
    _run_gpg_text(
        [
            "--batch",
            "--no-tty",
            "--pinentry-mode",
            "loopback",
            "--passphrase",
            "",
            "--quick-add-key",
            primary,
            SIGNING_KEY_ALGORITHM,
            SIGNING_KEY_USAGE,
            SIGNING_KEY_EXPIRY,
        ],
        env,
    )
    listing = _run_gpg_text(
        [
            "--batch",
            "--with-colons",
            "--with-fingerprint",
            "--with-subkey-fingerprint",
            "--list-keys",
            primary,
        ],
        env,
    )
    fingerprints = _fingerprints(listing)
    subkeys = [fingerprint for fingerprint in fingerprints if fingerprint != primary]
    if len(fingerprints) != MIN_FINGERPRINT_LINES or len(subkeys) != len(fingerprints) - 1:
        raise RuntimeError("fixture signing subkey fingerprint was not found")
    return subkeys[0]


def _export_public_key(home: Path, primary: str, env: dict[str, str]) -> bytes:
    gpg = require_tool("gpg")
    result = run_bytes_process(
        [gpg, "--batch", "--homedir", str(home), "--armor", "--export", primary],
        env,
    )
    if result.returncode != 0 or not result.stdout.strip():
        raise RuntimeError("fixture public certificate export failed")
    return result.stdout


def create_ephemeral_identity() -> EphemeralIdentity:
    workspace = Path(tempfile.mkdtemp(prefix="cv-id-"))
    home = workspace / "g"
    home.mkdir(mode=0o700)
    os.chmod(home, 0o700)
    env = _fixture_gpg_env(workspace, home)
    primary = _generate_primary(env)
    subkey = _add_signing_subkey(primary, env)
    public_key = _export_public_key(home, primary, env)
    return EphemeralIdentity(
        workspace=workspace,
        home=home,
        primary=primary,
        subkey=subkey,
        public_key=public_key,
        env=env,
    )


def sign_manifest(
    identity: EphemeralIdentity,
    manifest: Path,
    signature: Path,
    signing_fingerprint: str | None = None,
) -> None:
    fingerprint = signing_fingerprint or identity.subkey
    gpg = require_tool("gpg")
    result = run_text_process(
        [
            gpg,
            "--batch",
            "--no-tty",
            "--yes",
            "--pinentry-mode",
            "loopback",
            "--passphrase",
            "",
            "--homedir",
            str(identity.home),
            "--local-user",
            f"{fingerprint}!",
            "--output",
            str(signature),
            "--detach-sign",
            str(manifest),
        ],
        identity.env,
    )
    if result.returncode != 0:
        raise RuntimeError(f"fixture gpg signing failed: {result.stderr}")


def write_fake_gpg(
    directory: Path,
    *,
    real_gpg: str,
    verify_lines: list[str],
    exit_code: int,
) -> None:
    directory.mkdir(parents=True)
    script = directory / "gpg"
    commands = "\n".join(f"    printf '%s\\n' {shlex.quote(line)}" for line in verify_lines)
    contents = f"""#!/bin/sh
for arg in "$@"; do
  if [ "$arg" = "--verify" ]; then
{commands}
    printf '%s\\n' 'simulated gpg verification failure' >&2
    exit {exit_code}
  fi
done
exec {shlex.quote(real_gpg)} "$@"
"""
    script.write_text(contents, encoding="utf-8")
    script.chmod(0o755)


def write_marker_gpg(directory: Path, marker: Path) -> None:
    directory.mkdir(parents=True)
    script = directory / "gpg"
    script.write_text(
        f"""#!/bin/sh
printf '%s\\n' invoked > {shlex.quote(str(marker))}
exit 97
""",
        encoding="utf-8",
    )
    script.chmod(0o755)


def gpg_temp_directories() -> list[Path]:
    return sorted(Path(tempfile.gettempdir()).glob("cv-gpg-*"))
