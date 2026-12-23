"""Release-lane CLI argument helpers for binding, verification, and publication."""

from __future__ import annotations

import shutil
from pathlib import Path

from test_lane_fixtures import (
    ARTIFACT_DIGEST,
    ARTIFACT_ID,
    RELEASE_ID,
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
    write_bundle_files,
)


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


def publish_args(
    signed_dir: Path,
    phase: str,
    captures: Path,
    previous: Path | None = None,
) -> list[str]:
    arguments = [
        "publish",
        "--phase",
        phase,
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
        "--captures",
        str(captures),
    ]
    if previous is not None:
        arguments.extend(["--previous-captures", str(previous)])
    return arguments


def run_publish(
    workspace: LaneWorkspace,
    signed_dir: Path,
    phase: str,
    captures: Path,
    **options: object,
) -> LaneResult:
    previous = options.pop("previous", None)
    output_name = options.pop("output_name", "outputs.txt")
    if previous is not None and not isinstance(previous, Path):
        raise TypeError("previous must be a Path")
    if not isinstance(output_name, str):
        raise TypeError("output_name must be a string")
    if options:
        raise TypeError(f"unexpected publish options: {sorted(options)}")
    return workspace.invoke(
        publish_args(signed_dir, phase, captures, previous),
        output_name=output_name,
    )
