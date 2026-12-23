"""Bounded local release-context, retained-release, and capture helpers."""

from __future__ import annotations

from pathlib import Path

from release_lane_api_records import (
    ArtifactRecord,
    RunAttemptRecord,
    parse_artifact,
    parse_assets,
    parse_ref,
    parse_release,
    parse_repository,
    parse_run_attempt,
    parse_source_commit,
    validate_lightweight_tag,
    validate_main_ref,
    validate_release_draft,
    validate_release_published,
    validate_release_reference,
)
from release_lane_records import (
    EXPECTED_REF,
    MetadataCandidate,
    decode_json,
    expect_array,
    fail,
)

MAX_RESPONSE_BYTES = 4 * 1024 * 1024
MAX_PAGES = 100
PAGE_SIZE = 100
REPOSITORY_CAPTURE = "repository.json"
MAIN_REF_CAPTURE = "main-ref.json"
RELEASE_CAPTURE = "release.json"
ASSETS_CAPTURE = "assets.json"
TAG_REF_CAPTURE = "tag-ref.json"
COMMIT_CAPTURE = "commit.json"
ARTIFACT_CAPTURE = "artifact.json"
RUN_ATTEMPT_CAPTURE = "run-attempt.json"


def read_capture_file(path: Path, label: str) -> bytes:
    try:
        with path.open("rb") as handle:
            data = handle.read(MAX_RESPONSE_BYTES + 1)
    except OSError as error:
        fail(f"cannot read {label} capture: {error}")
    if len(data) > MAX_RESPONSE_BYTES:
        fail(f"{label} capture exceeds the bounded read")
    return data


def _read_capture(directory: Path, name: str) -> bytes:
    return read_capture_file(directory / name, name)


def flatten_pages(
    data: bytes,
    label: str,
    *,
    max_pages: int = MAX_PAGES,
    page_size: int = PAGE_SIZE,
) -> list[object]:
    root = expect_array(decode_json(data, label), label)
    if not root:
        return []
    if all(isinstance(item, list) for item in root):
        if len(root) > max_pages:
            fail(f"{label} exceeds the bounded pagination")
        items: list[object] = []
        for raw_page in root:
            page = expect_array(raw_page, label)
            if len(page) > page_size:
                fail(f"{label} page exceeds the bounded page size")
            items.extend(page)
        return items
    if all(isinstance(item, dict) for item in root):
        if len(root) > page_size:
            fail(f"{label} page exceeds the bounded page size")
        return list(root)
    fail(f"{label} has an unexpected paginated shape")
    return []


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
    parse_repository(_read_capture(directory, REPOSITORY_CAPTURE))
    tag_ref = parse_ref(_read_capture(directory, TAG_REF_CAPTURE), f"refs/tags/{tag}")
    validate_lightweight_tag(tag_ref, tag, source_sha)
    validate_commit_capture(directory, source_sha)
    release = parse_release(_read_capture(directory, RELEASE_CAPTURE))
    validate_release_reference(release, release_id, tag)
    if release.draft:
        validate_release_draft(release)
    else:
        validate_release_published(release)


def validate_commit_capture(directory: Path, source_sha: str) -> None:
    parse_source_commit(_read_capture(directory, COMMIT_CAPTURE), source_sha)


def read_artifact_capture(directory: Path) -> ArtifactRecord:
    return parse_artifact(_read_capture(directory, ARTIFACT_CAPTURE))


def read_run_attempt_capture(directory: Path) -> RunAttemptRecord:
    return parse_run_attempt(_read_capture(directory, RUN_ATTEMPT_CAPTURE))
