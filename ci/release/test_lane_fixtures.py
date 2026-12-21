"""Release-lane CLI workspace, fake-gh state, and retained artifact fixtures."""

from __future__ import annotations

import json
import os
import subprocess
import sys
import tempfile
from dataclasses import dataclass
from pathlib import Path
from typing import cast

from test_lane_fake_gh import write_fake_gh
from test_process_fixtures import run_text_process
from test_verifier_fixtures import REPO_ROOT

LaneResult = tuple[subprocess.CompletedProcess[str], dict[str, str]]

FIXTURE_AUTH = "fixture-auth-value"
REPOSITORY = "soulcodex/chameleon"
REPOSITORY_ID = 1169489663
SOURCE_SHA = "1" * 40
OTHER_SHA = "2" * 40
TAG = "v0.1.0"
VERSION = "0.1.0"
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


def write_json(path: Path, payload: object) -> None:
    path.write_text(json.dumps(payload, indent=2, sort_keys=True) + "\n", encoding="utf-8")


def read_outputs(path: Path) -> dict[str, str]:
    if not path.exists():
        return {}
    values: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        key, separator, value = line.partition("=")
        if separator:
            values[key] = value
    return values


def event_payload() -> dict[str, object]:
    return {
        "ref": "refs/heads/main",
        "repository": {"id": REPOSITORY_ID, "full_name": REPOSITORY},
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
        "workflow_run": {
            "id": run_id,
            "repository_id": REPOSITORY_ID,
            "head_repository_id": REPOSITORY_ID,
            "head_branch": "main",
            "head_sha": head_sha,
        },
    }


def run_payload(attempt: int = RUN_ATTEMPT, **overrides: object) -> dict[str, object]:
    payload: dict[str, object] = {
        "id": RUN_ID,
        "run_attempt": attempt,
        "event": "workflow_dispatch",
        "path": ".github/workflows/validate.yml",
        "head_branch": "main",
        "head_sha": SOURCE_SHA,
        "repository": {"id": REPOSITORY_ID},
        "head_repository": {"id": REPOSITORY_ID},
    }
    payload.update(overrides)
    return payload


def base_state(release_assets: list[dict[str, object]] | None = None) -> dict[str, object]:
    return {
        "requests": [],
        "repo": {"id": REPOSITORY_ID, "full_name": REPOSITORY},
        "main_ref": {"type": "commit", "sha": SOURCE_SHA},
        "tag_refs": {TAG: {"type": "commit", "sha": SOURCE_SHA}},
        "releases": {
            str(RELEASE_ID): {
                "id": RELEASE_ID,
                "tag_name": TAG,
                "draft": True,
                "prerelease": False,
                "published_at": None,
            }
        },
        "assets": {str(RELEASE_ID): list(release_assets or [])},
        "artifacts": {str(ARTIFACT_ID): artifact_payload()},
        "runs": {str(RUN_ID): {str(RUN_ATTEMPT): run_payload()}},
        "next_asset_id": 900,
        "fail_upload": None,
    }


def matching_assets(artifact_dir: Path, names: list[str] | None = None) -> list[dict[str, object]]:
    identity = json.loads((artifact_dir / "identity.json").read_text(encoding="utf-8"))
    selected = list(artifact_dir.joinpath("bundle").iterdir())
    assets: list[dict[str, object]] = []
    next_id = 800
    for path in sorted(selected):
        if names is not None and path.name not in names:
            continue
        record = identity["files"][path.name]
        assets.append(
            {
                "id": next_id,
                "name": path.name,
                "state": "uploaded",
                "size": record["size"],
                "digest": "sha256:" + record["sha256"],
            }
        )
        next_id += 1
    return assets


@dataclass
class LaneWorkspace:
    root: Path
    fake_bin: Path
    gh_config: Path
    state_path: Path
    event_path: Path
    home: Path
    tmp_dir: Path

    def set_state(self, state: dict[str, object]) -> None:
        write_json(self.state_path, state)

    def read_state(self) -> dict[str, object]:
        return cast(
            "dict[str, object]",
            json.loads(self.state_path.read_text(encoding="utf-8")),
        )

    def env(self) -> dict[str, str]:
        path = os.environ.get("PATH", "/usr/bin:/bin")
        return {
            "PATH": f"{self.fake_bin}{os.pathsep}{path}",
            "HOME": str(self.home),
            "TMPDIR": str(self.tmp_dir),
            "XDG_CONFIG_HOME": str(self.root / "xdg-config"),
            "XDG_DATA_HOME": str(self.root / "xdg-data"),
            "XDG_CACHE_HOME": str(self.root / "xdg-cache"),
            "XDG_STATE_HOME": str(self.root / "xdg-state"),
            "LC_ALL": "C",
            "LANG": "C",
            "PYTHONDONTWRITEBYTECODE": "1",
            "GH_TOKEN": FIXTURE_AUTH,
            "GH_HOST": "github.com",
            "GH_CONFIG_DIR": str(self.gh_config),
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

    def write_event(self, payload: dict[str, object] | None = None) -> Path:
        write_json(self.event_path, payload or event_payload())
        return self.event_path


def create_workspace() -> LaneWorkspace:
    root = Path(tempfile.mkdtemp(prefix="cv-lane-tests-"))
    fake_bin = root / "fake-bin"
    write_fake_gh(fake_bin)
    gh_config = root / "gh-config"
    gh_config.mkdir(mode=0o700)
    for name in ("home", "tmp"):
        (root / name).mkdir(mode=0o700)
    workspace = LaneWorkspace(
        root=root,
        fake_bin=fake_bin,
        gh_config=gh_config,
        state_path=root / "state.json",
        event_path=root / "event.json",
        home=root / "home",
        tmp_dir=root / "tmp",
    )
    workspace.set_state(base_state())
    workspace.write_event()
    return workspace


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
