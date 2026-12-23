"""Public installer workspace, release, and CLI fixtures."""

from __future__ import annotations

import hashlib
import os
import re
import shutil
import subprocess
from dataclasses import dataclass
from pathlib import Path

from test_archive_fixtures import Member, write_archive
from test_gpg_fixtures import EphemeralIdentity
from test_process_fixtures import require_tool, run_text_process

REPO_ROOT = Path(__file__).resolve().parents[2]
INSTALLER_PATH = REPO_ROOT / "install.sh"
RELEASE_TARGETS = (
    ("darwin", "amd64"),
    ("darwin", "arm64"),
    ("linux", "amd64"),
    ("linux", "arm64"),
)
BINARY_NAME = "chameleon"
MANIFEST_NAME = "SHA256SUMS"
SIGNATURE_NAME = "SHA256SUMS.sig"
PUBLIC_KEY_NAME = "public.asc"
STATE_DIR_NAME = ".chameleon-install"
LOCK_DIR_NAME = ".chameleon-install.lock"
RECEIPT_NAME = "receipt"
PREVIOUS_NAME = "previous"
PREVIOUS_RECEIPT_NAME = "previous.receipt"
DEFAULT_BINARY = b"fixture-chameleon-binary-v1\n"
UPGRADE_BINARY = b"fixture-chameleon-binary-v2\n"
PIN_PATTERNS = (
    ("EXPECTED_PRIMARY_FINGERPRINT", "[0-9A-F]{40}"),
    ("EXPECTED_SIGNING_SUBKEY_FINGERPRINT", "[0-9A-F]{40}"),
    ("EXPECTED_PUBLIC_KEY_SHA256", "[0-9a-f]{64}"),
)
HELP_DEFAULT_PATTERN = re.compile(
    r"\(default: (v(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*)\.(?:0|[1-9][0-9]*))\)"
)


@dataclass
class InstallWorkspace:
    root: Path
    home: Path
    bin_dir: Path
    tmp_dir: Path
    fixture_dir: Path
    fake_bin: Path


def sha256_bytes(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


def sha256_file(path: Path) -> str:
    return sha256_bytes(path.read_bytes())


def create_workspace(root: Path) -> InstallWorkspace:
    root.mkdir(parents=True, exist_ok=True)
    home = root / "home"
    bin_dir = root / "bin"
    tmp_dir = root / "tmp"
    fixture_dir = root / "fixture"
    fake_bin = root / "fake-bin"
    for directory in (home, bin_dir, tmp_dir, fixture_dir, fake_bin):
        directory.mkdir(mode=0o700)
    return InstallWorkspace(
        root=root,
        home=home,
        bin_dir=bin_dir,
        tmp_dir=tmp_dir,
        fixture_dir=fixture_dir,
        fake_bin=fake_bin,
    )


def receipt_content(version: str, digest: str) -> bytes:
    return (f"format=chameleon-install-receipt-v1\nversion={version}\nsha256={digest}\n").encode(
        "ascii"
    )


def write_manifest(
    fixture_dir: Path,
    version: str,
    digests: dict[str, str],
) -> Path:
    version_number = version.removeprefix("v")
    lines: list[str] = []
    for os_name, arch in RELEASE_TARGETS:
        name = f"{BINARY_NAME}_{version_number}_{os_name}_{arch}.tar.gz"
        digest = digests.get(name, "0" * 64)
        lines.append(f"{digest}  {name}\n")
    manifest = fixture_dir / MANIFEST_NAME
    manifest.write_text("".join(lines), encoding="ascii")
    return manifest


def write_release(
    fixture_dir: Path,
    version: str,
    target: tuple[str, str],
    binary_bytes: bytes,
    members: list[Member] | None = None,
) -> Path:
    os_name, arch = target
    version_number = version.removeprefix("v")
    archive = fixture_dir / f"{BINARY_NAME}_{version_number}_{os_name}_{arch}.tar.gz"
    archive_members = members
    if archive_members is None:
        archive_members = [
            (BINARY_NAME, "file", binary_bytes),
            ("LICENSE", "file", b"fixture license\n"),
            (
                "third_party/licenses/example.test/module/LICENSE",
                "file",
                b"fixture third-party license\n",
            ),
        ]
    write_archive(archive, archive_members)
    write_manifest(fixture_dir, version, {archive.name: sha256_file(archive)})
    return archive


def copy_installer(
    destination: Path,
    identity: EphemeralIdentity | None = None,
) -> Path:
    destination.mkdir(parents=True, exist_ok=True)
    script = destination / "install.sh"
    shutil.copyfile(INSTALLER_PATH, script)
    if identity is not None:
        text = script.read_text(encoding="utf-8")
        replacements = {
            "EXPECTED_PRIMARY_FINGERPRINT": identity.primary,
            "EXPECTED_SIGNING_SUBKEY_FINGERPRINT": identity.subkey,
            "EXPECTED_PUBLIC_KEY_SHA256": sha256_bytes(identity.public_key),
        }
        for constant, pattern in PIN_PATTERNS:
            regex = rf'^{constant}="{pattern}"$'
            text, count = re.subn(
                regex,
                f'{constant}="{replacements[constant]}"',
                text,
                flags=re.MULTILINE,
            )
            if count != 1:
                raise RuntimeError(f"could not patch {constant} in installer copy")
        script.write_text(text, encoding="utf-8")
    return script


def documented_default_version(workspace: InstallWorkspace, script: Path) -> str:
    result = run_installer(workspace, script, ["--help"])
    if result.returncode != 0 or result.stderr:
        raise RuntimeError(f"install.sh --help failed: {result.stderr}")
    match = HELP_DEFAULT_PATTERN.search(result.stdout)
    if match is None:
        raise RuntimeError("install.sh --help does not publish a canonical default version")
    return match.group(1)


def run_installer(
    workspace: InstallWorkspace,
    script: Path,
    arguments: list[str],
    *,
    extra_path: Path | None = None,
    env_extra: dict[str, str] | None = None,
) -> subprocess.CompletedProcess[str]:
    path = f"{workspace.fake_bin}{os.pathsep}{os.environ.get('PATH', '/usr/bin:/bin')}"
    if extra_path is not None:
        path = f"{extra_path}{os.pathsep}{path}"
    env = {
        "PATH": path,
        "HOME": str(workspace.home),
        "TMPDIR": str(workspace.tmp_dir),
        "LC_ALL": "C",
        "LANG": "C",
    }
    if env_extra:
        env.update(env_extra)
    command = [require_tool("sh"), str(script), *arguments]
    return run_text_process(command, env, workspace.root)


def installer_gpg_temp_directories() -> list[Path]:
    return sorted(Path("/tmp").glob("chameleon-gpg.*"))  # noqa: S108
