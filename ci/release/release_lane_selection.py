"""Context, metadata draft, and retained artifact selection and verification."""

from __future__ import annotations

from dataclasses import dataclass
from pathlib import Path

from release_lane_api_records import (
    ArtifactRecord,
    RunAttemptRecord,
    validate_lightweight_tag,
    validate_main_ref,
    validate_release_draft,
    validate_release_published,
    validate_release_reference,
)
from release_lane_artifacts import load_and_verify_artifact
from release_lane_captures import (
    read_artifact_capture,
    read_run_attempt_capture,
    validate_context_captures,
    validate_release_captures,
)
from release_lane_gh import GhClient
from release_lane_records import (
    ARTIFACT_STATES,
    EXPECTED_BASE_REF,
    EXPECTED_REF,
    EXPECTED_REPOSITORY,
    EXPECTED_REPOSITORY_ID,
    VALIDATE_WORKFLOW_PATH,
    MetadataCandidate,
    MetadataOutputs,
    decode_json,
    evaluate_metadata_outputs,
    expect_int,
    expect_object,
    expect_string,
    fail,
    parse_artifact_name,
    parse_positive_int,
    validate_digest,
    validate_positive_int,
    validate_sha,
)


@dataclass(frozen=True)
class ContextInput:
    event_name: str
    repository: str
    ref: str
    sha: str
    automation_enabled: str
    operation: str | None
    source_run_id: str
    signed_artifact_id: str


@dataclass(frozen=True)
class ContextDecision:
    operation: str | None
    source_sha: str
    source_run_id: int | None
    signed_artifact_id: int | None


@dataclass(frozen=True)
class SelectArtifactRequest:
    stage: str
    artifact_id: int
    source_run_id: int
    source_sha: str
    expected_digest: str | None


@dataclass(frozen=True)
class VerifyArtifactRequest:
    stage: str
    artifact_dir: Path
    artifact_name: str
    artifact_digest: str
    source_run_id: int
    producer_run_attempt: int
    source_sha: str
    check_release: bool


def _context_operation(inputs: ContextInput, source_sha: str) -> ContextDecision:
    if inputs.operation is None:
        run_id = parse_positive_int(inputs.source_run_id, "source_run_id")
        artifact_id = parse_positive_int(inputs.signed_artifact_id, "signed_artifact_id")
        return ContextDecision(None, source_sha, run_id, artifact_id)
    if inputs.operation == "prepare":
        if inputs.source_run_id or inputs.signed_artifact_id:
            fail("prepare accepts no source_run_id or signed_artifact_id")
        return ContextDecision("prepare", source_sha, None, None)
    if inputs.operation == "promote":
        run_id = parse_positive_int(inputs.source_run_id, "source_run_id")
        artifact_id = parse_positive_int(inputs.signed_artifact_id, "signed_artifact_id")
        return ContextDecision("promote", source_sha, run_id, artifact_id)
    fail("operation must be prepare or promote")


def parse_context(event_bytes: bytes, inputs: ContextInput) -> ContextDecision:
    if inputs.event_name != "workflow_dispatch":
        fail("release operations require workflow_dispatch")
    if inputs.repository != EXPECTED_REPOSITORY:
        fail("release operations require the fixed repository")
    if inputs.ref != EXPECTED_REF:
        fail("release operations require refs/heads/main")
    if inputs.automation_enabled != "true":
        fail("CHAMELEON_RELEASE_AUTOMATION_ENABLED must be exactly true")
    source_sha = validate_sha(inputs.sha)
    event = expect_object(decode_json(event_bytes, "event payload"), "event payload")
    repository = expect_object(event.get("repository"), "event.repository")
    if (
        expect_int(repository, "id", "event.repository") != EXPECTED_REPOSITORY_ID
        or expect_string(repository, "full_name", "event.repository") != EXPECTED_REPOSITORY
    ):
        fail("event repository identity does not match the fixed repository")
    if event.get("ref") != EXPECTED_REF:
        fail("event ref must be refs/heads/main")
    return _context_operation(inputs, source_sha)


def run_context(event_bytes: bytes, inputs: ContextInput, captures: Path) -> dict[str, str]:
    decision = parse_context(event_bytes, inputs)
    validate_context_captures(captures, decision.source_sha)
    values = {"source_sha": decision.source_sha}
    if decision.operation is not None:
        values["operation"] = decision.operation
    if decision.source_run_id is not None:
        values["source_run_id"] = str(decision.source_run_id)
    if decision.signed_artifact_id is not None:
        values["signed_artifact_id"] = str(decision.signed_artifact_id)
    return values


def _release_outputs(candidate: MetadataCandidate) -> dict[str, str]:
    if not candidate.selected:
        return {"release_created": "false"}
    if candidate.release_id is None:
        fail("selected release candidate has no release ID")
    return {
        "release_created": "true",
        "release_id": str(candidate.release_id),
        "tag": candidate.tag,
        "version": candidate.version,
        "source_sha": candidate.source_sha,
    }


def run_select_release(
    outputs: MetadataOutputs,
    source_sha: str,
    *,
    candidate_only: bool = False,
    captures: Path | None = None,
) -> dict[str, str]:
    candidate = evaluate_metadata_outputs(outputs, source_sha)
    if candidate_only or not candidate.selected:
        return _release_outputs(candidate)
    if captures is None:
        fail("selected release validation requires captures")
    validate_release_captures(captures, candidate)
    return _release_outputs(candidate)


def _validate_artifact(artifact: ArtifactRecord, request: SelectArtifactRequest) -> tuple[int, str]:
    parsed = parse_artifact_name(artifact.name, request.stage)
    if parsed.source_sha != request.source_sha or parsed.run_id != request.source_run_id:
        fail(
            "artifact name does not bind the selected source and run: "
            f"artifact_id={request.artifact_id}"
        )
    if artifact.artifact_id != request.artifact_id or artifact.run_id != request.source_run_id:
        fail(
            f"artifact metadata does not match the selected run: artifact_id={request.artifact_id}"
        )
    if (
        artifact.repository_id != EXPECTED_REPOSITORY_ID
        or artifact.head_repository_id != EXPECTED_REPOSITORY_ID
    ):
        fail(f"artifact repository ID does not match: artifact_id={request.artifact_id}")
    if artifact.head_branch != EXPECTED_BASE_REF or artifact.head_sha != request.source_sha:
        fail(f"artifact branch or source SHA does not match: artifact_id={request.artifact_id}")
    if artifact.expired:
        fail(f"artifact is expired: artifact_id={request.artifact_id}")
    digest = artifact.digest
    if digest is None:
        fail(f"artifact has no server digest: artifact_id={request.artifact_id}")
    if request.expected_digest is not None and digest != request.expected_digest:
        fail(
            "artifact digest does not match recorded upload digest: "
            f"artifact_id={request.artifact_id}"
        )
    return parsed.run_attempt, digest


def _validate_run_attempt(
    run: RunAttemptRecord,
    request: SelectArtifactRequest,
    attempt: int,
) -> None:
    if run.run_id != request.source_run_id or run.run_attempt != attempt:
        fail(
            f"producer run attempt does not match artifact name: artifact_id={request.artifact_id}"
        )
    if run.event != "workflow_dispatch" or run.path != VALIDATE_WORKFLOW_PATH:
        fail(
            "producer run is not the trusted validate workflow_dispatch: "
            f"artifact_id={request.artifact_id}"
        )
    if run.head_branch != EXPECTED_BASE_REF or run.head_sha != request.source_sha:
        fail(f"producer run source does not match: artifact_id={request.artifact_id}")
    if (
        run.repository_id != EXPECTED_REPOSITORY_ID
        or run.head_repository_id != EXPECTED_REPOSITORY_ID
    ):
        fail(f"producer run repository ID does not match: artifact_id={request.artifact_id}")


def select_artifact(
    request: SelectArtifactRequest,
    captures: Path,
    *,
    metadata_only: bool = False,
) -> dict[str, str]:
    if request.stage not in ARTIFACT_STATES:
        fail("artifact stage must be unsigned or signed")
    validate_sha(request.source_sha)
    validate_positive_int(request.artifact_id, "artifact ID")
    validate_positive_int(request.source_run_id, "source run ID")
    if request.expected_digest is not None and request.expected_digest != "":
        validate_digest(request.expected_digest, "expected artifact digest")
    artifact = read_artifact_capture(captures)
    attempt, digest = _validate_artifact(artifact, request)
    if metadata_only:
        return {
            "producer_run_attempt": str(attempt),
            "source_run_id": str(request.source_run_id),
        }
    _validate_run_attempt(read_run_attempt_capture(captures), request, attempt)
    return {
        "artifact_name": artifact.name,
        "artifact_digest": digest,
        "producer_run_attempt": str(attempt),
        "source_run_id": str(request.source_run_id),
    }


def _check_release_binding(identity_release_id: int, tag: str, source_sha: str) -> None:
    gh = GhClient()
    gh.get_repository()
    validate_main_ref(gh.get_main_ref(), source_sha)
    validate_lightweight_tag(gh.get_tag_ref(tag), tag, source_sha)
    release = gh.get_release(identity_release_id)
    validate_release_reference(release, identity_release_id, tag)
    if release.draft:
        validate_release_draft(release)
    else:
        validate_release_published(release)


def verify_artifact(request: VerifyArtifactRequest) -> dict[str, str]:
    if request.stage not in ARTIFACT_STATES:
        fail("artifact stage must be unsigned or signed")
    validate_sha(request.source_sha)
    validate_digest(request.artifact_digest, "artifact digest")
    validate_positive_int(request.source_run_id, "source run ID")
    validate_positive_int(request.producer_run_attempt, "producer run attempt")
    identity = load_and_verify_artifact(request.artifact_dir, request.stage)
    if identity.artifact_name != request.artifact_name:
        fail("artifact identity name does not match the selected artifact")
    if identity.source_sha != request.source_sha:
        fail("artifact identity source SHA does not match the validated source")
    if identity.repository_id != EXPECTED_REPOSITORY_ID:
        fail("artifact identity repository ID does not match")
    if (
        identity.producer_run_id != request.source_run_id
        or identity.producer_run_attempt != request.producer_run_attempt
    ):
        fail("artifact identity producer run does not match the selected artifact")
    if request.check_release:
        _check_release_binding(identity.release_id, identity.tag, request.source_sha)
    return {
        "tag": identity.tag,
        "release_id": str(identity.release_id),
        "version": identity.tag[1:],
        "source_sha": identity.source_sha,
    }
