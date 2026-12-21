"""Filesystem fixtures for public setup.sh boundary tests."""

from __future__ import annotations

import shlex
import subprocess
from dataclasses import dataclass
from pathlib import Path

from .test_quality_fixtures import (
    DEADCODE_PROVENANCE,
    GO_ARCHIVE_SHA,
    GO_VERSION,
    JUST_ARCHIVE_SHA,
    JUST_VERSION,
    FixtureRoot,
    clean_env,
    copy_repo_file,
    create_root,
    current_host_id,
    deadcode_binary,
    module_proxy_dir,
    require_tool,
    run_process,
    write_executable,
    write_fake_curl,
    write_version_tool,
)

STATE_SUBDIRS = (
    "home",
    "xdg-config",
    "xdg-cache",
    "xdg-data",
    "xdg-state",
    "gopath",
    "gocache",
    "gomodcache",
    "tmp",
)
DEADCODE_TOOL_VERSION = "0.54.0"


@dataclass(frozen=True)
class SetupWorkspace:
    fixture: FixtureRoot
    repo: Path
    script: Path
    fake_bin: Path
    curl_marker: Path
    host_id: str


def setup_mode_path(repo: Path, host_id: str) -> Path:
    if host_id.startswith("linux-"):
        return repo / ".tools" / "go-state" / "xdg-config" / "go" / "telemetry" / "mode"
    return (
        repo
        / ".tools"
        / "go-state"
        / "home"
        / "Library"
        / "Application Support"
        / "go"
        / "telemetry"
        / "mode"
    )


def create_setup_workspace(prefix: str, host_id: str) -> SetupWorkspace:
    fixture = create_root(prefix)
    repo = fixture.root / "repo"
    repo.mkdir()
    fake_bin = fixture.root / "fake-bin"
    fake_bin.mkdir(mode=0o700)
    script = copy_repo_file("scripts/setup.sh", repo, "scripts/setup.sh")
    marker = fixture.root / "curl-invoked"
    write_fake_curl(fake_bin, marker)
    write_version_tool(
        fake_bin,
        "golangci-lint",
        "golangci-lint has version 2.16.0 built with go1.27.5 from fixture",
    )
    write_version_tool(fake_bin, "rumdl", "rumdl 0.4.2")
    write_version_tool(
        fake_bin,
        "shellcheck",
        "ShellCheck - shell script analysis tool\nversion: 0.12.0\nlicense: GPLv3",
    )
    return SetupWorkspace(
        fixture=fixture,
        repo=repo,
        script=script,
        fake_bin=fake_bin,
        curl_marker=marker,
        host_id=host_id,
    )


def setup_path(workspace: SetupWorkspace) -> str:
    return f"{workspace.fake_bin}:/usr/bin:/bin"


def run_setup(
    workspace: SetupWorkspace, arguments: list[str], path: str | None = None
) -> subprocess.CompletedProcess[str]:
    env = clean_env(workspace.fixture, path or setup_path(workspace))
    return run_process(
        [require_tool("bash"), str(workspace.script), *arguments], workspace.repo, env
    )


def _go_wrapper_text(proxy_dir: Path) -> str:
    real_go = require_tool("go")
    proxy = proxy_dir
    return f"""#!/bin/sh
set -eu
if [ "${{1:-}}" = "install" ]; then
  export GOPROXY="file://{proxy}"
  export GOSUMDB=off
fi
exec {shlex.quote(real_go)} "$@"
"""


def write_go_wrapper(workspace: SetupWorkspace, proxy_dir: Path | None = None) -> None:
    proxy = proxy_dir or module_proxy_dir()
    wrapper = _go_wrapper_text(proxy)
    tool_dir = workspace.repo / ".tools" / "tools" / f"go-{GO_VERSION}"
    write_executable(tool_dir / "bin" / "go", wrapper)
    gofmt = require_tool("gofmt")
    (tool_dir / "bin" / "gofmt").symlink_to(gofmt)
    marker = f"{GO_VERSION} {workspace.host_id} {GO_ARCHIVE_SHA[workspace.host_id]}\n"
    (tool_dir / ".chameleon-tool").write_text(marker, encoding="utf-8")


def write_external_go_wrapper(workspace: SetupWorkspace) -> None:
    write_executable(workspace.fake_bin / "go", _go_wrapper_text(module_proxy_dir()))


def install_go_links(workspace: SetupWorkspace) -> None:
    bin_dir = workspace.repo / ".tools" / "bin"
    bin_dir.mkdir(parents=True, exist_ok=True)
    (bin_dir / "go").symlink_to(f"../tools/go-{GO_VERSION}/bin/go")
    (bin_dir / "gofmt").symlink_to(f"../tools/go-{GO_VERSION}/bin/gofmt")


def install_just_fixture(workspace: SetupWorkspace) -> None:
    tool_dir = workspace.repo / ".tools" / "tools" / f"just-{JUST_VERSION}"
    write_version_tool(tool_dir, "just", f"just {JUST_VERSION}")
    marker = f"{JUST_VERSION} {workspace.host_id} {JUST_ARCHIVE_SHA[workspace.host_id]}\n"
    (tool_dir / ".chameleon-tool").write_text(marker, encoding="utf-8")
    bin_dir = workspace.repo / ".tools" / "bin"
    bin_dir.mkdir(parents=True, exist_ok=True)
    (bin_dir / "just").symlink_to(f"../tools/just-{JUST_VERSION}/just")


def install_deadcode_fixture(workspace: SetupWorkspace) -> None:
    version = DEADCODE_TOOL_VERSION
    tool_dir = workspace.repo / ".tools" / "tools" / f"deadcode-{version}"
    tool_dir.mkdir(parents=True, exist_ok=True)
    (tool_dir / "deadcode").symlink_to(deadcode_binary())
    marker = f"{version} {workspace.host_id} {DEADCODE_PROVENANCE}\n"
    (tool_dir / ".chameleon-tool").write_text(marker, encoding="utf-8")
    bin_dir = workspace.repo / ".tools" / "bin"
    bin_dir.mkdir(parents=True, exist_ok=True)
    (bin_dir / "deadcode").symlink_to(f"../tools/deadcode-{version}/deadcode")


def create_go_state(workspace: SetupWorkspace, mode: str | None = "off 2026-12-21") -> None:
    state = workspace.repo / ".tools" / "go-state"
    state.mkdir(parents=True, exist_ok=True)
    for name in STATE_SUBDIRS:
        (state / name).mkdir(exist_ok=True)
    if mode is not None:
        path = setup_mode_path(workspace.repo, workspace.host_id)
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(mode, encoding="utf-8")


def prepare_ready_workspace(prefix: str) -> SetupWorkspace:
    workspace = create_setup_workspace(prefix, current_host_id())
    write_go_wrapper(workspace)
    install_go_links(workspace)
    install_just_fixture(workspace)
    install_deadcode_fixture(workspace)
    create_go_state(workspace)
    return workspace
