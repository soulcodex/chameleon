"""Bounded local release-context capture validation."""

from __future__ import annotations

from pathlib import Path

from github_cli import MAX_RESPONSE_BYTES
from release_lane_api_records import parse_ref, parse_repository, validate_main_ref
from release_lane_records import EXPECTED_REF, fail

REPOSITORY_CAPTURE = "repository.json"
MAIN_REF_CAPTURE = "main-ref.json"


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
