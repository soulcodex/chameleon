"""Shared filesystem and process fixtures for quality-gate behavior tests."""

from __future__ import annotations

import hashlib
import os
import platform
import shlex
import shutil
import subprocess
import tempfile
from dataclasses import dataclass
from pathlib import Path

REPO_ROOT = Path(__file__).resolve().parents[2]
GO_VERSION = "1.27.5"
JUST_VERSION = "1.59.0"
DEADCODE_VERSION = "v0.54.0"
DEADCODE_PROVENANCE = (
    "source:golang.org/x/tools@v0.54.0:h1:tT+OZzQ57B3lzu8qJEP7Wuw9EENlPGHJp/r5wQk2JYY="
)
GO_ARCHIVE_SHA = {
    "linux-arm64": "6646f0fca41f88090aef3ebbfc2b93a80b33c329f16f8a140302809eea0ebbdb",
    "linux-amd64": "174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91",
    "darwin-arm64": "fc3e42ad253316ca380b8c79650e5949a2070035240bcba14020400eef19d2b0",
    "darwin-amd64": "830cfc7aa9cac957f03908131bee2a0e0e5d5b22f1596e2b5dcdd8740e1ee597",
}
JUST_ARCHIVE_SHA = {
    "linux-arm64": "23871b1702bfd550fb5f901778fd4290ecf2ee034a45a889fbe96d89b188086d",
    "linux-amd64": "409044617b6f06517c1035e55ca38c8c856ff8b650e41bc2aa1ef82d5903a23e",
    "darwin-arm64": "6574cea774ed4cae12e24b6aa11857de33e80dab4667cf628fd5840df96a2a9d",
    "darwin-amd64": "036ead9df9bc31dbae9934ae3b4236ed124d0bafcffd33439460ae084d5c9cb7",
}


@dataclass(frozen=True)
class FixtureRoot:
    root: Path
    owner_home: Path
    tmp: Path


def create_root(prefix: str) -> FixtureRoot:
    root = Path(tempfile.mkdtemp(prefix=prefix))
    owner_home = root / "owner-home"
    tmp = root / "tmp"
    for directory in (owner_home, tmp):
        directory.mkdir(mode=0o700)
    return FixtureRoot(root=root, owner_home=owner_home, tmp=tmp)


def cleanup_root(root: FixtureRoot) -> None:
    shutil.rmtree(root.root, ignore_errors=True)


def require_tool(name: str) -> str:
    binary = shutil.which(name)
    if binary is None:
        raise RuntimeError(f"required fixture tool is missing from PATH: {name}")
    return binary


def current_host_id() -> str:
    system = platform.system()
    machine = platform.machine()
    if system == "Linux" and machine in ("aarch64", "arm64"):
        return "linux-arm64"
    if system == "Linux" and machine == "x86_64":
        return "linux-amd64"
    if system == "Darwin" and machine == "arm64":
        return "darwin-arm64"
    if system == "Darwin" and machine == "x86_64":
        return "darwin-amd64"
    raise RuntimeError(f"unsupported fixture platform: {system}/{machine}")


def deadcode_binary() -> Path:
    override = os.environ.get("CHAMELEON_TEST_DEADCODE_BIN")
    candidate = Path(override) if override else REPO_ROOT / ".tools" / "bin" / "deadcode"
    if not candidate.is_file() or not os.access(candidate, os.X_OK):
        raise RuntimeError(f"prepared deadcode fixture binary is missing: {candidate}")
    return candidate


def module_proxy_dir() -> Path:
    override = os.environ.get("CHAMELEON_TEST_MODULE_PROXY")
    candidate = (
        Path(override)
        if override
        else REPO_ROOT / ".tools" / "go-state" / "gomodcache" / "cache" / "download"
    )
    if not candidate.is_dir():
        raise RuntimeError(f"prepared module proxy input is missing: {candidate}")
    return candidate


def clean_env(root: FixtureRoot, path: str, extra: dict[str, str] | None = None) -> dict[str, str]:
    env = {
        "PATH": path,
        "HOME": str(root.owner_home),
        "TMPDIR": str(root.tmp),
        "LC_ALL": "C",
        "LANG": "C",
    }
    if extra:
        env.update(extra)
    return env


def run_process(
    command: list[str], cwd: Path, env: dict[str, str]
) -> subprocess.CompletedProcess[str]:
    return subprocess.run(  # noqa: S603
        command,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=env,
        cwd=str(cwd),
        check=False,
    )


def sha256_file(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        for chunk in iter(lambda: handle.read(1024 * 1024), b""):
            digest.update(chunk)
    return digest.hexdigest()


def tree_snapshot(root: Path) -> dict[str, str]:
    snapshot: dict[str, str] = {}
    for path in sorted(root.rglob("*")):
        rel = str(path.relative_to(root))
        if path.is_symlink():
            snapshot[rel] = f"link:{os.readlink(path)}"
        elif path.is_dir():
            snapshot[rel] = "dir"
        elif path.is_file():
            snapshot[rel] = f"file:{sha256_file(path)}"
    return snapshot


def write_executable(path: Path, content: str) -> None:
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(content, encoding="utf-8")
    path.chmod(0o755)


def write_version_tool(fake_bin: Path, name: str, output: str) -> None:
    script = f"#!/bin/sh\nprintf '%s\\n' {shlex.quote(output)}\n"
    write_executable(fake_bin / name, script)


def write_fake_curl(fake_bin: Path, marker: Path) -> None:
    target = shlex.quote(str(marker))
    script = f"#!/bin/sh\nprintf '%s\\n' curl > {target}\nexit 99\n"
    write_executable(fake_bin / "curl", script)


def write_fake_uname(fake_bin: Path, system_name: str, machine: str) -> None:
    script = f"""#!/bin/sh
case ${{1:-}} in
  -s) printf '%s\\n' {shlex.quote(system_name)} ;;
  -m) printf '%s\\n' {shlex.quote(machine)} ;;
  *) exit 1 ;;
esac
"""
    write_executable(fake_bin / "uname", script)


def write_fake_sw_vers(fake_bin: Path, version: str) -> None:
    script = f"""#!/bin/sh
if [ "${{1:-}}" = "-productVersion" ]; then
  printf '%s\\n' {shlex.quote(version)}
  exit 0
fi
exit 1
"""
    write_executable(fake_bin / "sw_vers", script)


def copy_repo_file(source_rel: str, destination_root: Path, target_rel: str) -> Path:
    source = REPO_ROOT / source_rel
    destination = destination_root / target_rel
    destination.parent.mkdir(parents=True, exist_ok=True)
    shutil.copyfile(source, destination)
    return destination
