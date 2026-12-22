"""Release-lane CLI argument helpers and in-process publish invocation."""

from __future__ import annotations

import io
import json
import os
import shutil
import subprocess
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path
from unittest import mock

import release_lane
import release_lane_transitions
from test_lane_fixtures import (
    ARTIFACT_DIGEST,
    ARTIFACT_ID,
    RELEASE_ID,
    REPOSITORY,
    REPOSITORY_ID,
    RUN_ATTEMPT,
    RUN_ID,
    SIGNED_FILES,
    SOURCE_SHA,
    TAG,
    UNSIGNED_ARTIFACT_DIGEST,
    UNSIGNED_ARTIFACT_ID,
    LaneResult,
    LaneWorkspace,
    read_outputs,
    write_bundle_files,
)
from test_lane_stub_gh import StubGhClient


def cleanup_workspace(workspace: LaneWorkspace) -> None:
    shutil.rmtree(workspace.root, ignore_errors=True)


def dist_files() -> dict[str, bytes]:
    return {name: content for name, content in SIGNED_FILES.items() if name != "SHA256SUMS.sig"}


def bind_unsigned_args(
    dist: Path,
    output_dir: Path,
    **overrides: str,
) -> list[str]:
    values = {
        "dist": str(dist),
        "output-dir": str(output_dir),
        "tag": TAG,
        "sha": SOURCE_SHA,
        "release-id": str(RELEASE_ID),
        "repository-id": str(REPOSITORY_ID),
        "run-id": str(RUN_ID),
        "run-attempt": str(RUN_ATTEMPT),
    }
    values.update(overrides)
    arguments = ["bind-unsigned"]
    for key, value in values.items():
        arguments.extend([f"--{key}", value])
    return arguments


def bind_signed_args(
    unsigned_dir: Path,
    signature: Path,
    output_dir: Path,
    *,
    run_id: int = RUN_ID,
    run_attempt: int = RUN_ATTEMPT,
) -> list[str]:
    return [
        "bind-signed",
        "--unsigned-artifact-dir",
        str(unsigned_dir),
        "--signature",
        str(signature),
        "--output-dir",
        str(output_dir),
        "--unsigned-artifact-id",
        str(UNSIGNED_ARTIFACT_ID),
        "--unsigned-artifact-digest",
        UNSIGNED_ARTIFACT_DIGEST,
        "--run-id",
        str(run_id),
        "--run-attempt",
        str(run_attempt),
    ]


def verify_artifact_args(
    artifact_dir: Path,
    artifact_name: str,
    stage: str,
    *,
    source_sha: str = SOURCE_SHA,
    release_captures: Path | None = None,
) -> list[str]:
    arguments = [
        "verify-artifact",
        "--stage",
        stage,
        "--artifact-dir",
        str(artifact_dir),
        "--artifact-name",
        artifact_name,
        "--artifact-digest",
        ARTIFACT_DIGEST,
        "--source-run-id",
        str(RUN_ID),
        "--producer-run-attempt",
        str(RUN_ATTEMPT),
        "--source-sha",
        source_sha,
    ]
    if release_captures is not None:
        arguments.extend(["--release-captures", str(release_captures)])
    return arguments


def repository_capture_payload(
    *,
    repository_id: int = REPOSITORY_ID,
    full_name: str = REPOSITORY,
) -> dict[str, object]:
    return {"id": repository_id, "full_name": full_name}


def ref_capture_payload(
    ref: str, *, sha: str = SOURCE_SHA, object_type: str = "commit"
) -> dict[str, object]:
    return {"ref": ref, "object": {"type": object_type, "sha": sha}}


def release_capture_payload(
    *,
    release_id: int = RELEASE_ID,
    tag: str = TAG,
    draft: bool = True,
    prerelease: bool = False,
    published_at: str | None = None,
) -> dict[str, object]:
    return {
        "id": release_id,
        "tag_name": tag,
        "draft": draft,
        "prerelease": prerelease,
        "published_at": published_at,
    }


def write_retained_release_captures(
    directory: Path,
    overrides: dict[str, dict[str, object]] | None = None,
) -> None:
    documents = {
        "repository.json": repository_capture_payload(),
        "main-ref.json": ref_capture_payload("refs/heads/main"),
        "tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}"),
        "release.json": release_capture_payload(),
    }
    if overrides:
        documents.update(overrides)
    directory.mkdir(parents=True, exist_ok=True)
    for name, payload in documents.items():
        (directory / name).write_text(json.dumps(payload) + "\n", encoding="utf-8")


def make_unsigned(
    workspace: LaneWorkspace,
    output_name: str = "unsigned-artifact",
    **overrides: str,
) -> tuple[Path, str]:
    dist = workspace.root / "dist"
    write_bundle_files(dist, dist_files())
    unsigned_dir = workspace.root / output_name
    result, outputs = workspace.invoke(
        bind_unsigned_args(dist, unsigned_dir, **overrides), "unsigned-bind.txt"
    )
    if result.returncode != 0:
        raise RuntimeError(result.stderr)
    return unsigned_dir, outputs["artifact_name"]


def publish_args(signed_dir: Path, publish: bool) -> list[str]:
    return [
        "publish",
        "--publish",
        "true" if publish else "false",
        "--artifact-dir",
        str(signed_dir),
        "--artifact-id",
        str(ARTIFACT_ID),
        "--artifact-digest",
        ARTIFACT_DIGEST,
        "--source-run-id",
        str(RUN_ID),
        "--source-run-attempt",
        str(RUN_ATTEMPT),
        "--source-sha",
        SOURCE_SHA,
        "--tag",
        TAG,
        "--release-id",
        str(RELEASE_ID),
    ]


def run_publish(
    workspace: LaneWorkspace,
    signed_dir: Path,
    publish: bool,
    output_name: str,
    stub: StubGhClient,
) -> LaneResult:
    output_path = workspace.root / output_name
    if output_path.exists():
        output_path.unlink()
    arguments = [*publish_args(signed_dir, publish), "--outputs", str(output_path)]
    stdout = io.StringIO()
    stderr = io.StringIO()
    with (
        mock.patch.dict(os.environ, workspace.env(), clear=True),
        mock.patch.object(release_lane_transitions, "GhClient", return_value=stub),
        redirect_stdout(stdout),
        redirect_stderr(stderr),
    ):
        code = release_lane.main(arguments)
    result = subprocess.CompletedProcess(arguments, code, stdout.getvalue(), stderr.getvalue())
    return result, read_outputs(output_path)
