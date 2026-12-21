"""Filesystem workspace fixtures for the shared deadcode gate tests."""

from __future__ import annotations

import os
import subprocess
from dataclasses import dataclass
from pathlib import Path

from .test_quality_fixtures import (
    FixtureRoot,
    clean_env,
    copy_repo_file,
    create_root,
    current_host_id,
    deadcode_binary,
    require_tool,
    run_process,
)

GO_MOD = "module github.com/soulcodex/chameleon\n\ngo 1.27.5\n"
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


@dataclass(frozen=True)
class GateWorkspace:
    fixture: FixtureRoot
    repo: Path
    gate: Path


def mode_path(repo: Path) -> Path:
    host_id = current_host_id()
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


def _write_mode(repo: Path) -> None:
    path = mode_path(repo)
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text("off 2026-12-21", encoding="utf-8")


def create_gate_workspace(prefix: str) -> GateWorkspace:
    fixture = create_root(prefix)
    repo = fixture.root / "repo"
    repo.mkdir()
    tools = repo / ".tools"
    bin_dir = tools / "bin"
    bin_dir.mkdir(parents=True)
    (tools / "go-state").mkdir()
    for name in STATE_SUBDIRS:
        (tools / "go-state" / name).mkdir()
    (tools / "go-test" / "gomodcache").mkdir(parents=True)
    (bin_dir / "deadcode").symlink_to(deadcode_binary())
    _write_mode(repo)
    gate = copy_repo_file("ci/quality/deadcode.sh", repo, "ci/quality/deadcode.sh")
    return GateWorkspace(fixture=fixture, repo=repo, gate=gate)


def write_module(repo: Path, files: dict[str, str]) -> None:
    (repo / "go.mod").write_text(GO_MOD, encoding="utf-8")
    for relative, content in files.items():
        path = repo / relative
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(content, encoding="utf-8")


def run_gate(workspace: GateWorkspace) -> subprocess.CompletedProcess[str]:
    path = os.environ.get("PATH", "/usr/bin:/bin")
    env = clean_env(workspace.fixture, path)
    return run_process([require_tool("bash"), str(workspace.gate)], workspace.repo, env)
