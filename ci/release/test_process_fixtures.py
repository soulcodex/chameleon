"""Process and tool-lookup fixtures for command-level verifier tests."""

from __future__ import annotations

import os
import shutil
import subprocess
from pathlib import Path


def require_tool(name: str) -> str:
    binary = shutil.which(name)
    if binary is None:
        raise RuntimeError(f"required fixture tool is missing from PATH: {name}")
    return binary


def base_env(workspace: Path) -> dict[str, str]:
    home = workspace / "home"
    temp_dir = workspace / "tmp"
    for directory in (home, temp_dir):
        directory.mkdir(mode=0o700, parents=True, exist_ok=True)
    return {
        "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
        "HOME": str(home),
        "TMPDIR": str(temp_dir),
        "LC_ALL": "C",
        "LANG": "C",
    }


def run_text_process(
    command: list[str],
    env: dict[str, str],
    cwd: Path | None = None,
) -> subprocess.CompletedProcess[str]:
    return subprocess.run(  # noqa: S603
        command,
        capture_output=True,
        text=True,
        encoding="utf-8",
        errors="replace",
        env=env,
        cwd=None if cwd is None else str(cwd),
        check=False,
    )


def run_bytes_process(
    command: list[str],
    env: dict[str, str],
    cwd: Path | None = None,
) -> subprocess.CompletedProcess[bytes]:
    return subprocess.run(  # noqa: S603
        command,
        capture_output=True,
        env=env,
        cwd=None if cwd is None else str(cwd),
        check=False,
    )
