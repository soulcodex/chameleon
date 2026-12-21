"""Copied-source, signed-bundle, and isolated CLI fixtures for formula tests."""

from __future__ import annotations

import os
import shutil
import subprocess
import sys
from pathlib import Path

from test_archive_fixtures import write_bundle
from test_go_fixtures import TinyProject, file_sha256
from test_gpg_fixtures import EphemeralIdentity, sign_manifest
from test_process_fixtures import base_env, run_text_process
from test_verifier_fixtures import copy_verifier_source

HOMEBREW_SOURCE_DIR = Path(__file__).resolve().parent
HOMEBREW_FILES = (
    "homebrew_tap.py",
    "homebrew_formula.py",
    "homebrew_formula.rb.tmpl",
)
PRIVATE_DIRS = ("config", "cache", "data", "state", "gnupg")
OS_PLATFORMS = (
    ("macos", "darwin_arm64", "darwin_amd64"),
    ("linux", "linux_arm64", "linux_amd64"),
)
SENTINEL_BYTES = b"keep sentinel\n"
SENTINEL_MODE = 0o640
FIXED_MTIME_NS = 1_700_000_000_000_000_000


def copy_homebrew_source(destination: Path, *, identity: EphemeralIdentity) -> Path:
    copy_verifier_source(
        destination,
        public_key=identity.public_key,
        primary=identity.primary,
        subkey=identity.subkey,
        patch_pins=True,
    )
    release_dir = destination / "ci" / "release"
    for name in HOMEBREW_FILES:
        shutil.copyfile(HOMEBREW_SOURCE_DIR / name, release_dir / name)
    return destination


def create_signed_bundle(
    bundle: Path,
    project: TinyProject,
    identity: EphemeralIdentity,
    version: str,
    *,
    source_root: Path,
) -> Path:
    write_bundle(bundle, project, version, source_root=source_root)
    sign_manifest(identity, bundle / "SHA256SUMS", bundle / "SHA256SUMS.sig")
    return bundle


def run_homebrew_tap(
    source_root: Path,
    arguments: list[str],
    *,
    runtime: Path,
) -> subprocess.CompletedProcess[str]:
    runtime.mkdir(parents=True, exist_ok=True)
    env = base_env(runtime)
    for name in PRIVATE_DIRS:
        directory = runtime / name
        directory.mkdir(mode=0o700, exist_ok=True)
        if name == "gnupg":
            env["GNUPGHOME"] = str(directory)
        else:
            env[f"XDG_{name.upper()}_HOME"] = str(directory)
    env["PYTHONDONTWRITEBYTECODE"] = "1"
    command = [
        sys.executable,
        "-B",
        str(source_root / "ci" / "release" / "homebrew_tap.py"),
        *arguments,
    ]
    return run_text_process(command, env, runtime)


def read_outputs(path: Path) -> dict[str, str]:
    if not path.exists():
        return {}
    values: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        key, separator, value = line.partition("=")
        if separator:
            values[key] = value
    return values


def write_sentinel(path: Path) -> None:
    path.write_bytes(SENTINEL_BYTES)
    path.chmod(SENTINEL_MODE)


def write_file(path: Path, data: bytes, mode: int = SENTINEL_MODE) -> None:
    path.write_bytes(data)
    path.chmod(mode)


def freeze_mtime(path: Path) -> None:
    os.utime(path, ns=(FIXED_MTIME_NS, FIXED_MTIME_NS))


def create_tap(root: Path) -> tuple[Path, Path]:
    root.mkdir()
    sentinel = root / "sentinel.txt"
    write_sentinel(sentinel)
    return root, sentinel


def expected_formula_lines(version: str, bundle: Path) -> tuple[str, ...]:
    lines = [
        "class Chameleon < Formula",
        'desc "Portable personal agent-harness manager"',
        'homepage "https://github.com/soulcodex/chameleon"',
        'license "Apache-2.0"',
        'bin.install "chameleon"',
        'doc.install "LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md"',
        '(pkgshare/"third_party").install "third_party/licenses"',
        'shell_output("#{bin}/chameleon --version")',
        'system bin/"chameleon", "init", repository',
        'assert_predicate repository/"chameleon.yaml", :file?',
        'system bin/"chameleon", "check", "--root", repository',
    ]
    return tuple(lines)


def _expected_condition_block(
    base: str, version: str, bundle: Path, condition: str, slug: str
) -> str:
    archive = f"chameleon_{version}_{slug}.tar.gz"
    digest = file_sha256(bundle / archive)
    return f'    {condition} do\n      url "{base}/{archive}"\n      sha256 "{digest}"\n    end'


def expected_platform_blocks(version: str, bundle: Path) -> tuple[str, ...]:
    base = f"https://github.com/soulcodex/chameleon/releases/download/v{version}"
    blocks: list[str] = []
    for os_name, arm_slug, intel_slug in OS_PLATFORMS:
        arm = _expected_condition_block(base, version, bundle, "on_arm", arm_slug)
        intel = _expected_condition_block(base, version, bundle, "on_intel", intel_slug)
        blocks.append(f"  on_{os_name} do\n{arm}\n\n{intel}\n  end")
    return tuple(blocks)


class HomebrewFixture:
    def __init__(
        self,
        root: Path,
        source: Path,
        project: TinyProject,
        identity: EphemeralIdentity,
    ) -> None:
        self.root = root
        self.source = source
        self.project = project
        self.identity = identity

    def work(self, name: str) -> Path:
        work = self.root / name
        work.mkdir()
        return work

    def bundle(self, destination: Path, version: str) -> Path:
        return create_signed_bundle(
            destination, self.project, self.identity, version, source_root=self.source
        )

    def invoke(
        self,
        work: Path,
        bundle: Path,
        tag: str,
        tap_root: Path,
        outputs: Path,
    ) -> subprocess.CompletedProcess[str]:
        arguments = [
            "--bundle",
            str(bundle),
            "--tag",
            tag,
            "--sha",
            self.project.commit,
            "--tap-root",
            str(tap_root),
            "--outputs",
            str(outputs),
        ]
        return run_homebrew_tap(self.source, arguments, runtime=work / "runtime")

    def expected_outputs(self, action: str, version: str, tag: str) -> dict[str, str]:
        return {
            "action": action,
            "version": version,
            "tag": tag,
            "source_sha": self.project.commit,
            "formula": "Formula/chameleon.rb",
        }
