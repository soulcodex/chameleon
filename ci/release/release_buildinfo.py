"""Go tool discovery and non-executing binary build-info validation."""

from __future__ import annotations

import os
import shutil
import subprocess
from dataclasses import dataclass, field
from pathlib import Path

from release_manifest import ArchiveTarget, fail

MAIN_PACKAGE_PATH = "github.com/soulcodex/chameleon/cmd/chameleon"
MAIN_MODULE_PATH = "github.com/soulcodex/chameleon"
GO_RESOLUTION_FAILURE = "could not resolve Go toolchain"
DIAGNOSTIC_LIMIT = 500
MIN_BUILD_FIELD_COUNT = 2
TAB = "\t"


@dataclass(frozen=True)
class GoTool:
    binary: str
    goroot: Path
    env: dict[str, str]


@dataclass
class BuildInfo:
    paths: list[str] = field(default_factory=list[str])
    modules: list[str] = field(default_factory=list[str])
    settings: dict[str, list[str]] = field(default_factory=dict[str, list[str]])


def _go_env(private_root: Path) -> dict[str, str]:
    owner_home = private_root / "go-home"
    temp_dir = private_root / "tmp"
    owner_home.mkdir(mode=0o700, exist_ok=True)
    temp_dir.mkdir(mode=0o700, exist_ok=True)
    return {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "HOME": str(owner_home),
        "TMPDIR": str(temp_dir),
        "GOENV": "off",
        "GOTOOLCHAIN": "local",
        "GOPROXY": "off",
        "GOSUMDB": "off",
        "GOTELEMETRY": "off",
        "GOWORK": "off",
        "GOCACHE": str(private_root / "gocache"),
        "GOPATH": str(private_root / "gopath"),
    }


def _run_go(
    binary: str,
    args: list[str],
    env: dict[str, str],
    cwd: Path,
) -> subprocess.CompletedProcess[str]:
    try:
        return subprocess.run(  # noqa: S603
            [binary, *args],
            capture_output=True,
            text=True,
            encoding="utf-8",
            errors="replace",
            env=env,
            cwd=str(cwd),
            check=False,
        )
    except OSError as error:
        fail(f"{GO_RESOLUTION_FAILURE}: {error}")


def resolve_go_tool(private_root: Path) -> GoTool:
    binary = shutil.which("go")
    if binary is None:
        fail(f"{GO_RESOLUTION_FAILURE}: go is not available on PATH")
    env = _go_env(private_root)
    result = _run_go(binary, ["env", "GOROOT"], env, private_root)
    if result.returncode != 0:
        fail(f"{GO_RESOLUTION_FAILURE}: go env GOROOT failed")
    goroot = Path(result.stdout.strip())
    if not goroot.is_dir():
        fail(f"{GO_RESOLUTION_FAILURE}: GOROOT is not a directory: {goroot}")
    return GoTool(binary=binary, goroot=goroot, env=env)


def _record_build_field(info: BuildInfo, kind: str, value: str) -> None:
    if kind == "path":
        info.paths.append(value)
    elif kind == "mod":
        info.modules.append(value)
    elif kind == "build":
        key, separator, setting_value = value.partition("=")
        if separator:
            info.settings.setdefault(key, []).append(setting_value)


def _parse_build_info(output: str) -> BuildInfo:
    info = BuildInfo()
    for line in output.splitlines():
        if not line.startswith(TAB):
            continue
        fields = line.strip().split(TAB)
        if len(fields) < MIN_BUILD_FIELD_COUNT:
            continue
        _record_build_field(info, fields[0], fields[1])
    return info


def _expected_settings(target: ArchiveTarget, expected_sha: str) -> dict[str, str]:
    return {
        "GOOS": target.os_name,
        "GOARCH": target.arch,
        "CGO_ENABLED": "0",
        "vcs": "git",
        "vcs.revision": expected_sha,
        "vcs.modified": "false",
    }


def _validate_build_info(info: BuildInfo, target: ArchiveTarget, expected_sha: str) -> None:
    if info.paths != [MAIN_PACKAGE_PATH]:
        fail(f"archive binary has an unexpected main package for {target.os_name}_{target.arch}")
    if info.modules != [MAIN_MODULE_PATH]:
        fail(f"archive binary has an unexpected main module for {target.os_name}_{target.arch}")
    for key, expected in _expected_settings(target, expected_sha).items():
        values = info.settings.get(key, [])
        if values != [expected]:
            fail(
                f"archive binary build setting {key} is {values!r}, "
                f"expected {expected!r} for {target.os_name}_{target.arch}"
            )


def verify_binary_metadata(
    binary_path: Path,
    tool: GoTool,
    target: ArchiveTarget,
    expected_sha: str,
) -> None:
    result = _run_go(
        tool.binary,
        ["version", "-m", str(binary_path)],
        tool.env,
        binary_path.parent,
    )
    if result.returncode != 0:
        detail = (result.stderr or result.stdout or "").strip()[-DIAGNOSTIC_LIMIT:]
        fail(f"go version -m failed for {target.os_name}_{target.arch}: {detail}")
    info = _parse_build_info(result.stdout)
    _validate_build_info(info, target, expected_sha)
