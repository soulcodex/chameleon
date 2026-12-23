"""Bounded local release-context and retained-release capture validation."""

from __future__ import annotations

from pathlib import Path

from github_cli import MAX_RESPONSE_BYTES
from release_lane_api_records import (
    ArtifactRecord,
    RunAttemptRecord,
    parse_artifact,
    parse_assets,
    parse_ref,
    parse_release,
    parse_repository,
    parse_run_attempt,
    validate_lightweight_tag,
    validate_main_ref,
    validate_release_draft,
    validate_release_published,
    validate_release_reference,
)
from release_lane_records import EXPECTED_REF, MetadataCandidate, fail

REPOSITORY_CAPTURE = "repository.json"
MAIN_REF_CAPTURE = "main-ref.json"
RELEASE_CAPTURE = "release.json"
ASSETS_CAPTURE = "assets.json"
TAG_REF_CAPTURE = "tag-ref.json"
ARTIFACT_CAPTURE = "artifact.json"
RUN_ATTEMPT_CAPTURE = "run-attempt.json"


def _read_capture(directory: Path, name: str) -> bytes:
    path = directory / name
    try:
        with path.open("rb") as handle:
            data = handle.read(MAX_RESPONSE_BYTES + 1)
    except OSError as error:
        fail(f"cannot read {name} capture: {error}")
    if len(data) > MAX_RESPONSE_BYTES:
        fail(f"{name} capture exceeds the bounded read")
    return data


def validate_context_captures(directory: Path, source_sha: str) -> None:
    parse_repository(_read_capture(directory, REPOSITORY_CAPTURE))
    main_ref = parse_ref(_read_capture(directory, MAIN_REF_CAPTURE), EXPECTED_REF)
    validate_main_ref(main_ref, source_sha)


def validate_release_captures(directory: Path, candidate: MetadataCandidate) -> None:
    if not candidate.selected or candidate.release_id is None:
        fail("release captures require a selected candidate")
    validate_context_captures(directory, candidate.source_sha)
    release = parse_release(_read_capture(directory, RELEASE_CAPTURE))
    validate_release_reference(release, candidate.release_id, candidate.tag)
    validate_release_draft(release)
    if parse_assets(_read_capture(directory, ASSETS_CAPTURE)):
        fail("selected draft release must have zero assets before build")
    tag_ref = parse_ref(_read_capture(directory, TAG_REF_CAPTURE), f"refs/tags/{candidate.tag}")
    validate_lightweight_tag(tag_ref, candidate.tag, candidate.source_sha)


def validate_retained_release_captures(
    directory: Path, release_id: int, tag: str, source_sha: str
) -> None:
    validate_context_captures(directory, source_sha)
    tag_ref = parse_ref(_read_capture(directory, TAG_REF_CAPTURE), f"refs/tags/{tag}")
    validate_lightweight_tag(tag_ref, tag, source_sha)
    release = parse_release(_read_capture(directory, RELEASE_CAPTURE))
    validate_release_reference(release, release_id, tag)
    if release.draft:
        validate_release_draft(release)
    else:
        validate_release_published(release)


def read_artifact_capture(directory: Path) -> ArtifactRecord:
    return parse_artifact(_read_capture(directory, ARTIFACT_CAPTURE))


def read_run_attempt_capture(directory: Path) -> RunAttemptRecord:
    return parse_run_attempt(_read_capture(directory, RUN_ATTEMPT_CAPTURE))
