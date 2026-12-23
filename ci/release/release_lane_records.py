"""Validated public context, candidate outputs, and shared release-lane fields."""

from __future__ import annotations

import json
import re
from dataclasses import dataclass
from pathlib import Path
from typing import NoReturn, cast

from release_manifest import COMMIT_SHA_PATTERN, RELEASE_TAG_PATTERN

EXPECTED_REPOSITORY = "soulcodex/chameleon"
EXPECTED_REPOSITORY_ID = 1169489663
EXPECTED_BASE_REF = "main"
EXPECTED_REF = "refs/heads/main"
EXPECTED_APP_SLUG = "chameleon-s-automation"
PRODUCER_EVENT = "push"
RELEASE_WORKFLOW_PATH = ".github/workflows/release.yml"
IDENTITY_FORMAT = "chameleon-release-artifact-v1"
UNSIGNED_STATE = "unsigned"
SIGNED_STATE = "signed"
ARTIFACT_STATES = frozenset({UNSIGNED_STATE, SIGNED_STATE})
POSITIVE_INT_PATTERN = re.compile(r"^[1-9][0-9]*$")
DIGEST_PATTERN = re.compile(r"^sha256:[0-9a-f]{64}$")
SHA256_PATTERN = re.compile(r"^[0-9a-f]{64}$")
SAFE_NAME_PATTERN = re.compile(r"^[A-Za-z0-9_.-]+$")
OUTPUT_KEY_PATTERN = re.compile(r"^[A-Za-z_][A-Za-z0-9_]*$")
ARTIFACT_NAME_PATTERN = re.compile(
    r"^chameleon-(unsigned|signed)-([0-9a-f]{40}|[0-9a-f]{64})-run-([1-9][0-9]*)-attempt-([1-9][0-9]*)$"
)


class ReleaseLaneError(ValueError):
    """Raised when release lane state or identity fails a required contract."""


def fail(message: str) -> NoReturn:
    raise ReleaseLaneError(message)


def validate_sha(value: str, label: str = "source SHA") -> str:
    if not COMMIT_SHA_PATTERN.fullmatch(value):
        fail(f"{label} must be a full lowercase 40- or 64-character commit ID")
    return value


def validate_tag(value: str, label: str = "tag") -> str:
    if not RELEASE_TAG_PATTERN.fullmatch(value):
        fail(f"{label} must be a canonical stable release tag vMAJOR.MINOR.PATCH")
    return value


def validate_positive_int(value: int, label: str) -> int:
    if isinstance(value, bool) or not isinstance(value, int) or value <= 0:
        fail(f"{label} must be a positive integer")
    return value


def parse_positive_int(value: str, label: str) -> int:
    if not POSITIVE_INT_PATTERN.fullmatch(value):
        fail(f"{label} must be a canonical positive integer")
    return int(value)


def validate_digest(value: str, label: str) -> str:
    if not DIGEST_PATTERN.fullmatch(value):
        fail(f"{label} must be a sha256 SHA-256 digest")
    return value


def validate_safe_name(value: str, label: str) -> str:
    if not SAFE_NAME_PATTERN.fullmatch(value):
        fail(f"{label} contains unsupported characters")
    return value


def _unique_object(pairs: list[tuple[str, object]]) -> dict[str, object]:
    result: dict[str, object] = {}
    for key, value in pairs:
        if key in result:
            raise ReleaseLaneError("JSON object contains duplicate keys")
        result[key] = value
    return result


def decode_json(data: bytes, label: str) -> object:
    try:
        text = data.decode("utf-8")
    except UnicodeDecodeError:
        fail(f"{label} is not UTF-8")
    try:
        return json.loads(text, object_pairs_hook=_unique_object)
    except ReleaseLaneError:
        fail(f"{label} contains duplicate JSON keys")
    except json.JSONDecodeError:
        fail(f"{label} is not valid JSON")


def expect_object(value: object, label: str) -> dict[str, object]:
    if not isinstance(value, dict):
        fail(f"{label} must be a JSON object")
    raw = cast("dict[object, object]", value)
    result: dict[str, object] = {}
    for key, item in raw.items():
        if not isinstance(key, str):
            fail(f"{label} keys must be strings")
        result[key] = item
    return result


def expect_array(value: object, label: str) -> list[object]:
    if not isinstance(value, list):
        fail(f"{label} must be a JSON array")
    return cast("list[object]", value)


def expect_string(obj: dict[str, object], key: str, label: str) -> str:
    value = obj.get(key)
    if not isinstance(value, str):
        fail(f"{label}.{key} must be a string")
    return value


def expect_int(obj: dict[str, object], key: str, label: str) -> int:
    value = obj.get(key)
    if isinstance(value, bool) or not isinstance(value, int):
        fail(f"{label}.{key} must be an integer")
    return value


def expect_bool(obj: dict[str, object], key: str, label: str) -> bool:
    value = obj.get(key)
    if not isinstance(value, bool):
        fail(f"{label}.{key} must be a boolean")
    return value


def expect_optional_string(obj: dict[str, object], key: str, label: str) -> str | None:
    value = obj.get(key)
    if value is None:
        return None
    if not isinstance(value, str) or not value:
        fail(f"{label}.{key} must be a nonempty string or null")
    return value


@dataclass(frozen=True)
class MetadataOutputs:
    app_slug: str
    release_created: str
    releases_created: str
    paths_released: str
    prs_created: str
    release_id: str
    tag_name: str
    sha: str
    version: str


@dataclass(frozen=True)
class MetadataCandidate:
    selected: bool
    release_id: int | None
    tag: str
    version: str
    source_sha: str


def _paths_released(value: str) -> list[object]:
    if not value:
        return []
    return expect_array(decode_json(value.encode("utf-8"), "paths_released"), "paths_released")


def evaluate_metadata_outputs(outputs: MetadataOutputs, source_sha: str) -> MetadataCandidate:
    validate_sha(source_sha)
    if outputs.app_slug != EXPECTED_APP_SLUG:
        fail("minted App slug does not match the expected identity")
    if outputs.release_created == "true":
        return _release_candidate(outputs, source_sha)
    if outputs.release_created not in ("", "false"):
        fail("release_created output is neither absent nor true")
    if outputs.releases_created not in ("", "false"):
        fail("releases_created must be false or absent without a root release")
    if outputs.prs_created not in ("", "true", "false"):
        fail("prs_created output is not a recognized boolean")
    if outputs.release_id or outputs.tag_name or outputs.sha or outputs.version:
        fail("root release fields are present without a root release")
    if _paths_released(outputs.paths_released):
        fail("paths_released must be empty without a root release")
    return MetadataCandidate(False, None, "", "", source_sha)


def _release_candidate(outputs: MetadataOutputs, source_sha: str) -> MetadataCandidate:
    if outputs.releases_created != "true":
        fail("root release output requires releases_created to be true")
    if outputs.prs_created != "false":
        fail("mixed pull request or missing pull request output with a release")
    if _paths_released(outputs.paths_released) != ["."]:
        fail("release outputs must be root-only")
    release_id = parse_positive_int(outputs.release_id, "release ID")
    tag = validate_tag(outputs.tag_name)
    validate_sha(outputs.sha, "release output SHA")
    if outputs.sha != source_sha:
        fail("release action output SHA does not match the validated source")
    if outputs.version != tag[1:]:
        fail("release action version does not match the canonical tag")
    return MetadataCandidate(True, release_id, tag, outputs.version, source_sha)


def artifact_name(stage: str, source_sha: str, run_id: int, attempt: int) -> str:
    if stage not in ARTIFACT_STATES:
        fail("artifact stage must be unsigned or signed")
    validate_sha(source_sha)
    validate_positive_int(run_id, "producer run ID")
    validate_positive_int(attempt, "producer run attempt")
    return f"chameleon-{stage}-{source_sha}-run-{run_id}-attempt-{attempt}"


@dataclass(frozen=True)
class ParsedArtifactName:
    stage: str
    source_sha: str
    run_id: int
    run_attempt: int


def parse_artifact_name(name: str, expected_stage: str | None = None) -> ParsedArtifactName:
    match = ARTIFACT_NAME_PATTERN.fullmatch(name)
    if match is None:
        fail("artifact name does not bind stage, source, run, and attempt")
    stage, source_sha, run_id, attempt = match.groups()
    if expected_stage is not None and stage != expected_stage:
        fail("artifact name does not match the required stage")
    return ParsedArtifactName(stage, source_sha, int(run_id), int(attempt))


def write_outputs(path: Path, values: dict[str, str]) -> None:
    lines: list[str] = []
    for key, value in values.items():
        if not OUTPUT_KEY_PATTERN.fullmatch(key):
            fail(f"invalid GitHub output key: {key!r}")
        if any(char in value for char in ("\n", "\r", "\0")):
            fail(f"GitHub output {key} must be a single-line scalar")
        lines.append(f"{key}={value}\n")
    try:
        with path.open("a", encoding="utf-8") as handle:
            handle.write("".join(lines))
    except OSError as error:
        fail(f"cannot write GitHub outputs: {error}")
