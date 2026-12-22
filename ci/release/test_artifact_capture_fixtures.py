"""Consumed artifact/run capture JSON fixtures and CLI workspace."""

from __future__ import annotations

import json
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

from test_process_fixtures import run_text_process

RELEASE_CLI = Path(__file__).resolve().parent / "release_lane.py"
REPOSITORY_ID = 1169489663
SOURCE_SHA = "1" * 40
OTHER_SHA = "2" * 40
RUN_ID = 9001
RUN_ATTEMPT = 2
ARTIFACT_ID = 500
ARTIFACT_DIGEST = "sha256:" + "a" * 64


def lane_artifact_name(
    stage: str, source_sha: str = SOURCE_SHA, run_id: int = RUN_ID, attempt: int = RUN_ATTEMPT
) -> str:
    return f"chameleon-{stage}-{source_sha}-run-{run_id}-attempt-{attempt}"


def workflow_run_payload(
    *,
    run_id: int = RUN_ID,
    repository_id: int = REPOSITORY_ID,
    head_repository_id: int = REPOSITORY_ID,
    head_branch: str = "main",
    head_sha: str = SOURCE_SHA,
) -> dict[str, object]:
    return {
        "id": run_id,
        "repository_id": repository_id,
        "head_repository_id": head_repository_id,
        "head_branch": head_branch,
        "head_sha": head_sha,
    }


def artifact_payload(
    *,
    name: str | None = None,
    digest: str | None = ARTIFACT_DIGEST,
    expired: bool = False,
    run_id: int = RUN_ID,
    head_sha: str = SOURCE_SHA,
) -> dict[str, object]:
    return {
        "id": ARTIFACT_ID,
        "name": name or lane_artifact_name("signed"),
        "digest": digest,
        "expired": expired,
        "workflow_run": workflow_run_payload(run_id=run_id, head_sha=head_sha),
    }


def run_payload(**overrides: object) -> dict[str, object]:
    payload: dict[str, object] = {
        "id": RUN_ID,
        "run_attempt": RUN_ATTEMPT,
        "event": "workflow_dispatch",
        "path": ".github/workflows/validate.yml",
        "head_branch": "main",
        "head_sha": SOURCE_SHA,
        "repository": {"id": REPOSITORY_ID},
        "head_repository": {"id": REPOSITORY_ID},
    }
    payload.update(overrides)
    return payload


class ArtifactCaptureWorkspace:
    def __init__(self, root: Path) -> None:
        self.root = root
        self.captures = root / "artifact-captures"
        self.home = root / "home"
        self.tmp_dir = root / "tmp"
        for directory in (self.captures, self.home, self.tmp_dir):
            directory.mkdir(mode=0o700)

    def write_artifact(self, payload: dict[str, object] | None = None) -> None:
        document = artifact_payload() if payload is None else payload
        (self.captures / "artifact.json").write_text(json.dumps(document) + "\n", encoding="utf-8")

    def write_run(self, payload: dict[str, object] | None = None) -> None:
        document = run_payload() if payload is None else payload
        (self.captures / "run-attempt.json").write_text(
            json.dumps(document) + "\n", encoding="utf-8"
        )

    def snapshot(self) -> dict[str, bytes]:
        return {path.name: path.read_bytes() for path in sorted(self.captures.iterdir())}

    def cleanup(self) -> None:
        shutil.rmtree(self.root, ignore_errors=True)

    def invoke(
        self, arguments: list[str]
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        output_path = self.root / "outputs.txt"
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
        if not output_path.exists():
            return result, {}
        values: dict[str, str] = {}
        for line in output_path.read_text(encoding="utf-8").splitlines():
            key, separator, value = line.partition("=")
            if separator:
                values[key] = value
        return result, values

    def env(self) -> dict[str, str]:
        return {
            "PATH": "",
            "HOME": str(self.home),
            "TMPDIR": str(self.tmp_dir),
            "PYTHONDONTWRITEBYTECODE": "1",
            "LC_ALL": "C",
            "LANG": "C",
        }


def create_workspace() -> ArtifactCaptureWorkspace:
    root = Path(tempfile.mkdtemp(prefix="cv-artifact-captures-"))
    return ArtifactCaptureWorkspace(root)
