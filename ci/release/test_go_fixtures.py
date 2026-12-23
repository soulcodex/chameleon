"""Disposable tiny Go project and binary fixtures for verifier tests."""

from __future__ import annotations

import hashlib
import re
from dataclasses import dataclass
from pathlib import Path

from test_process_fixtures import base_env, require_tool, run_text_process

TARGETS = (
    ("darwin", "amd64"),
    ("darwin", "arm64"),
    ("linux", "amd64"),
    ("linux", "arm64"),
)
COMMIT_SHA_LENGTH = 40
COMMIT_SHA_PATTERN = re.compile(r"^[0-9a-f]{40}$")


@dataclass(frozen=True)
class TinyProject:
    commit: str
    binaries: dict[tuple[str, str], Path]
    goroot: Path


def _go_env(workspace: Path) -> dict[str, str]:
    env = base_env(workspace)
    env.update(
        {
            "GOENV": "off",
            "GOTOOLCHAIN": "local",
            "GOPROXY": "off",
            "GOSUMDB": "off",
            "GOTELEMETRY": "off",
            "GOWORK": "off",
            "GOFLAGS": "-mod=readonly",
            "CGO_ENABLED": "0",
            "GOCACHE": str(workspace / "gocache"),
            "GOPATH": str(workspace / "gopath"),
        }
    )
    return env


def _git_env(workspace: Path) -> dict[str, str]:
    env = base_env(workspace)
    env.update(
        {
            "GIT_CONFIG_NOSYSTEM": "1",
            "GIT_AUTHOR_NAME": "Fixture Author",
            "GIT_AUTHOR_EMAIL": "fixture@example.invalid",
            "GIT_COMMITTER_NAME": "Fixture Author",
            "GIT_COMMITTER_EMAIL": "fixture@example.invalid",
        }
    )
    return env


def _run_checked(
    command: list[str],
    workspace: Path,
    env: dict[str, str],
) -> str:
    result = run_text_process(command, env, workspace)
    if result.returncode != 0:
        raise RuntimeError(f"{' '.join(command)} failed: {result.stderr}")
    return result.stdout


def _resolve_goroot(workspace: Path) -> Path:
    go_binary = require_tool("go")
    output = _run_checked([go_binary, "env", "GOROOT"], workspace, _go_env(workspace))
    return Path(output.strip())


def _initialize_repository(repository: Path, workspace: Path) -> str:
    git_binary = require_tool("git")
    env = _git_env(workspace)
    for arguments in (
        ["init", "-q"],
        ["add", "."],
        ["commit", "-q", "-m", "fixture"],
    ):
        _run_checked([git_binary, *arguments], repository, env)
    commit = _run_checked([git_binary, "rev-parse", "HEAD"], repository, env).strip()
    if len(commit) != COMMIT_SHA_LENGTH or not COMMIT_SHA_PATTERN.fullmatch(commit):
        raise RuntimeError("tiny project commit ID is not a full lowercase SHA")
    return commit


def _build_binary(
    output: Path,
    goos: str,
    goarch: str,
    workspace: Path,
) -> None:
    go_binary = require_tool("go")
    env = _go_env(workspace)
    env["GOOS"] = goos
    env["GOARCH"] = goarch
    output.parent.mkdir(parents=True)
    _run_checked(
        [go_binary, "build", "-trimpath", "-o", str(output), "./cmd/chameleon"],
        workspace / "go-project",
        env,
    )


def create_tiny_project(workspace: Path) -> TinyProject:
    workspace.mkdir(parents=True, exist_ok=True)
    repository = workspace / "go-project"
    package_dir = repository / "cmd" / "chameleon"
    package_dir.mkdir(parents=True)
    (repository / "go.mod").write_text(
        "module github.com/soulcodex/chameleon\n\ngo 1.27.5\n",
        encoding="utf-8",
    )
    (package_dir / "main.go").write_text(
        'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("chameleon fixture")\n}\n',
        encoding="utf-8",
    )
    commit = _initialize_repository(repository, workspace)
    goroot = _resolve_goroot(workspace)
    binaries: dict[tuple[str, str], Path] = {}
    for goos, goarch in TARGETS:
        output = workspace / "binaries" / f"{goos}_{goarch}" / "chameleon"
        _build_binary(output, goos, goarch, workspace)
        binaries[(goos, goarch)] = output
    git_binary = require_tool("git")
    status = run_text_process(
        [git_binary, "status", "--porcelain"], _git_env(workspace), repository
    )
    if status.returncode != 0 or status.stdout:
        raise RuntimeError("tiny project repository is not clean after building")
    return TinyProject(commit=commit, binaries=binaries, goroot=goroot)


def archive_name(version: str, goos: str, goarch: str) -> str:
    return f"chameleon_{version}_{goos}_{goarch}.tar.gz"


def file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        while chunk := handle.read(1024 * 1024):
            digest.update(chunk)
    return digest.hexdigest()
