"""Release-lane CLI workspace and retained artifact fixtures."""

from __future__ import annotations

import os
import subprocess
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path

from test_process_fixtures import run_text_process
from test_verifier_fixtures import REPO_ROOT

LaneResult = tuple[subprocess.CompletedProcess[str], dict[str, str]]

REPOSITORY = "soulcodex/chameleon"
REPOSITORY_ID = 1169489663
SOURCE_SHA = "1" * 40
OTHER_SHA = "2" * 40
TAG = "v0.1.0"
RELEASE_ID = 77
RUN_ID = 9001
RUN_ATTEMPT = 2
ARTIFACT_ID = 500
ARTIFACT_DIGEST = "sha256:" + "a" * 64
UNSIGNED_ARTIFACT_ID = 450
UNSIGNED_ARTIFACT_DIGEST = "sha256:" + "b" * 64
RELEASE_CLI = REPO_ROOT / "ci" / "release" / "release_lane.py"
ARCHIVE_FILES = tuple(
    f"chameleon_0.1.0_{target}.tar.gz"
    for target in ("darwin_amd64", "darwin_arm64", "linux_amd64", "linux_arm64")
)
SIGNED_FILES: dict[str, bytes] = {
    **{name: f"fixture archive bytes: {name}\n".encode("ascii") for name in ARCHIVE_FILES},
    "SHA256SUMS": b"fixture checksum manifest\n",
    "SHA256SUMS.sig": b"fixture detached signature\n",
}


def lane_artifact_name(
    stage: str, source_sha: str = SOURCE_SHA, run_id: int = RUN_ID, attempt: int = RUN_ATTEMPT
) -> str:
    return f"chameleon-{stage}-{source_sha}-run-{run_id}-attempt-{attempt}"


def read_outputs(path: Path) -> dict[str, str]:
    if not path.exists():
        return {}
    values: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        key, separator, value = line.partition("=")
        if separator:
            values[key] = value
    return values


@dataclass
class LaneWorkspace:
    root: Path
    home: Path
    tmp_dir: Path

    def env(self) -> dict[str, str]:
        return {
            "PATH": os.environ.get("PATH", "/usr/bin:/bin"),
            "HOME": str(self.home),
            "TMPDIR": str(self.tmp_dir),
            "XDG_CONFIG_HOME": str(self.root / "xdg-config"),
            "XDG_DATA_HOME": str(self.root / "xdg-data"),
            "XDG_CACHE_HOME": str(self.root / "xdg-cache"),
            "XDG_STATE_HOME": str(self.root / "xdg-state"),
            "LC_ALL": "C",
            "LANG": "C",
            "PYTHONDONTWRITEBYTECODE": "1",
        }

    def invoke(self, arguments: list[str], output_name: str = "outputs.txt") -> LaneResult:
        output_path = self.root / output_name
        if output_path.exists():
            output_path.unlink()
        command = [
            sys.executable,
            "-B",
            str(RELEASE_CLI),
            *arguments,
            "--outputs",
            str(output_path),
        ]
        result = run_text_process(command, self.env(), self.root)
        return result, read_outputs(output_path)


def create_workspace() -> LaneWorkspace:
    root = Path(tempfile.mkdtemp(prefix="cv-lane-tests-"))
    for name in ("home", "tmp"):
        (root / name).mkdir(mode=0o700)
    return LaneWorkspace(root=root, home=root / "home", tmp_dir=root / "tmp")


def write_bundle_files(directory: Path, files: dict[str, bytes]) -> None:
    directory.mkdir(parents=True, exist_ok=True)
    for name, content in files.items():
        (directory / name).write_bytes(content)


def create_signed_artifact(
    workspace: LaneWorkspace,
    *,
    unsigned_dir_name: str = "unsigned-artifact",
    signed_dir_name: str = "signed-artifact",
) -> tuple[Path, str]:
    dist = workspace.root / "dist"
    write_bundle_files(dist, {k: v for k, v in SIGNED_FILES.items() if k != "SHA256SUMS.sig"})
    unsigned_dir = workspace.root / unsigned_dir_name
    result, _ = workspace.invoke(
        [
            "bind-unsigned",
            "--dist",
            str(dist),
            "--output-dir",
            str(unsigned_dir),
            "--tag",
            TAG,
            "--sha",
            SOURCE_SHA,
            "--release-id",
            str(RELEASE_ID),
            "--repository-id",
            str(REPOSITORY_ID),
            "--run-id",
            str(RUN_ID),
            "--run-attempt",
            str(RUN_ATTEMPT),
        ],
        output_name="bind-unsigned.txt",
    )
    if result.returncode != 0:
        raise RuntimeError(result.stderr)
    signature = workspace.root / "SHA256SUMS.sig"
    signature.write_bytes(SIGNED_FILES["SHA256SUMS.sig"])
    signed_dir = workspace.root / signed_dir_name
    result, outputs = workspace.invoke(
        [
            "bind-signed",
            "--unsigned-artifact-dir",
            str(unsigned_dir),
            "--signature",
            str(signature),
            "--output-dir",
            str(signed_dir),
            "--unsigned-artifact-id",
            str(UNSIGNED_ARTIFACT_ID),
            "--unsigned-artifact-digest",
            UNSIGNED_ARTIFACT_DIGEST,
            "--run-id",
            str(RUN_ID),
            "--run-attempt",
            str(RUN_ATTEMPT),
        ],
        output_name="bind-signed.txt",
    )
    if result.returncode != 0:
        raise RuntimeError(result.stderr)
    return signed_dir, outputs["artifact_name"]
