"""Immutable release-artifact identity record and strict JSON binding."""

from __future__ import annotations

import json
from dataclasses import dataclass

from release_lane_records import (
    ARTIFACT_STATES,
    EXPECTED_REPOSITORY_ID,
    IDENTITY_FORMAT,
    SHA256_PATTERN,
    SIGNED_STATE,
    decode_json,
    expect_int,
    expect_object,
    expect_string,
    fail,
    parse_artifact_name,
    validate_digest,
    validate_positive_int,
    validate_safe_name,
    validate_sha,
    validate_tag,
)

BASE_IDENTITY_KEYS = frozenset(
    {
        "format",
        "state",
        "repository_id",
        "source_sha",
        "tag",
        "release_id",
        "producer_run_id",
        "producer_run_attempt",
        "artifact_name",
        "files",
    }
)
SIGNED_IDENTITY_KEYS = BASE_IDENTITY_KEYS | {
    "unsigned_artifact_id",
    "unsigned_artifact_digest",
}
FILE_KEYS = frozenset({"size", "sha256"})


@dataclass(frozen=True)
class IdentityFile:
    size: int
    sha256: str


@dataclass(frozen=True)
class ArtifactIdentity:
    state: str
    repository_id: int
    source_sha: str
    tag: str
    release_id: int
    producer_run_id: int
    producer_run_attempt: int
    artifact_name: str
    files: dict[str, IdentityFile]
    unsigned_artifact_id: int | None = None
    unsigned_artifact_digest: str | None = None


def _parse_identity_files(value: object) -> dict[str, IdentityFile]:
    obj = expect_object(value, "identity.files")
    if not obj:
        fail("identity.files must not be empty")
    files: dict[str, IdentityFile] = {}
    for name, raw in obj.items():
        validate_safe_name(name, "identity file name")
        entry = expect_object(raw, f"identity.files[{name}]")
        if set(entry) != FILE_KEYS:
            fail(f"identity file entry has unexpected fields: {name}")
        size = expect_int(entry, "size", f"identity.files[{name}]")
        if size < 0:
            fail(f"identity file size must not be negative: {name}")
        digest = expect_string(entry, "sha256", f"identity.files[{name}]")
        if not SHA256_PATTERN.fullmatch(digest):
            fail(f"identity file sha256 must be lowercase hexadecimal: {name}")
        files[name] = IdentityFile(size, digest)
    return files


def _parse_identity_name(
    obj: dict[str, object], state: str, source_sha: str
) -> tuple[str, int, int]:
    name = expect_string(obj, "artifact_name", "identity")
    parsed = parse_artifact_name(name, state)
    run_id = validate_positive_int(expect_int(obj, "producer_run_id", "identity"), "run ID")
    attempt = validate_positive_int(
        expect_int(obj, "producer_run_attempt", "identity"), "run attempt"
    )
    if parsed.source_sha != source_sha or parsed.run_id != run_id or parsed.run_attempt != attempt:
        fail("identity artifact name does not match identity fields")
    return name, run_id, attempt


def parse_identity(data: bytes) -> ArtifactIdentity:
    obj = expect_object(decode_json(data, "artifact identity"), "artifact identity")
    state = expect_string(obj, "state", "identity")
    if state not in ARTIFACT_STATES:
        fail("identity state must be unsigned or signed")
    expected_keys = SIGNED_IDENTITY_KEYS if state == SIGNED_STATE else BASE_IDENTITY_KEYS
    if set(obj) != expected_keys:
        fail("identity has unexpected or missing fields")
    if expect_string(obj, "format", "identity") != IDENTITY_FORMAT:
        fail("identity format is not supported")
    repository_id = expect_int(obj, "repository_id", "identity")
    if repository_id != EXPECTED_REPOSITORY_ID:
        fail("identity repository ID does not match the fixed repository")
    source_sha = validate_sha(expect_string(obj, "source_sha", "identity"))
    tag = validate_tag(expect_string(obj, "tag", "identity"))
    release_id = validate_positive_int(expect_int(obj, "release_id", "identity"), "release ID")
    name, run_id, attempt = _parse_identity_name(obj, state, source_sha)
    unsigned_id: int | None = None
    unsigned_digest: str | None = None
    if state == SIGNED_STATE:
        unsigned_id = validate_positive_int(
            expect_int(obj, "unsigned_artifact_id", "identity"), "unsigned artifact ID"
        )
        unsigned_digest = validate_digest(
            expect_string(obj, "unsigned_artifact_digest", "identity"),
            "unsigned artifact digest",
        )
    return ArtifactIdentity(
        state=state,
        repository_id=repository_id,
        source_sha=source_sha,
        tag=tag,
        release_id=release_id,
        producer_run_id=run_id,
        producer_run_attempt=attempt,
        artifact_name=name,
        files=_parse_identity_files(obj.get("files")),
        unsigned_artifact_id=unsigned_id,
        unsigned_artifact_digest=unsigned_digest,
    )


def identity_to_json_bytes(identity: ArtifactIdentity) -> bytes:
    payload: dict[str, object] = {
        "format": IDENTITY_FORMAT,
        "state": identity.state,
        "repository_id": identity.repository_id,
        "source_sha": identity.source_sha,
        "tag": identity.tag,
        "release_id": identity.release_id,
        "producer_run_id": identity.producer_run_id,
        "producer_run_attempt": identity.producer_run_attempt,
        "artifact_name": identity.artifact_name,
        "files": {
            name: {"size": entry.size, "sha256": entry.sha256}
            for name, entry in sorted(identity.files.items())
        },
    }
    if identity.state == SIGNED_STATE:
        payload["unsigned_artifact_id"] = identity.unsigned_artifact_id
        payload["unsigned_artifact_digest"] = identity.unsigned_artifact_digest
    return (json.dumps(payload, indent=2, sort_keys=True) + "\n").encode("utf-8")
