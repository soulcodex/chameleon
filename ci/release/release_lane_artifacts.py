"""Immutable retained artifact layout, file hashing, and binding operations."""

from __future__ import annotations

import hashlib
import stat
from dataclasses import dataclass
from pathlib import Path

from release_lane_identity import (
    ArtifactIdentity,
    IdentityFile,
    identity_to_json_bytes,
    parse_identity,
)
from release_lane_records import (
    ARTIFACT_STATES,
    EXPECTED_REPOSITORY_ID,
    SIGNED_STATE,
    UNSIGNED_STATE,
    artifact_name,
    fail,
    parse_positive_int,
    validate_digest,
    validate_positive_int,
    validate_sha,
    validate_tag,
)
from release_manifest import expected_entries, validate_bundle_entries

HASH_CHUNK_SIZE = 1024 * 1024
IDENTITY_FILE = "identity.json"
BUNDLE_DIR = "bundle"
SIGNATURE_FILE = "SHA256SUMS.sig"


@dataclass(frozen=True)
class UnsignedBindRequest:
    dist: Path
    output_dir: Path
    tag: str
    source_sha: str
    release_id: int
    repository_id: int
    run_id: int
    run_attempt: int


@dataclass(frozen=True)
class SignedBindRequest:
    unsigned_artifact_dir: Path
    signature_path: Path
    output_dir: Path
    unsigned_artifact_id: int
    unsigned_artifact_digest: str
    run_id: int
    run_attempt: int


def require_regular(path: Path, label: str) -> None:
    try:
        mode = path.lstat().st_mode
    except OSError:
        fail(f"{label} is missing: {path.name}")
    if stat.S_ISLNK(mode):
        fail(f"{label} is a symlink: {path.name}")
    if not stat.S_ISREG(mode):
        fail(f"{label} is not a regular file: {path.name}")


def require_real_dir(path: Path, label: str) -> None:
    try:
        mode = path.lstat().st_mode
    except OSError:
        fail(f"{label} is missing: {path.name}")
    if stat.S_ISLNK(mode) or not stat.S_ISDIR(mode):
        fail(f"{label} is not a real directory: {path.name}")


def hash_regular_file(path: Path) -> IdentityFile:
    require_regular(path, "artifact file")
    digest = hashlib.sha256()
    size = 0
    with path.open("rb") as handle:
        while chunk := handle.read(HASH_CHUNK_SIZE):
            digest.update(chunk)
            size += len(chunk)
    return IdentityFile(size, digest.hexdigest())


def copy_and_hash(source: Path, destination: Path) -> IdentityFile:
    require_regular(source, "bundle source file")
    digest = hashlib.sha256()
    size = 0
    try:
        with source.open("rb") as reader, destination.open("xb") as writer:
            while chunk := reader.read(HASH_CHUNK_SIZE):
                writer.write(chunk)
                digest.update(chunk)
                size += len(chunk)
    except OSError as error:
        fail(f"cannot copy bundle file {source.name}: {error}")
    return IdentityFile(size, digest.hexdigest())


def _artifact_paths(artifact_dir: Path) -> tuple[Path, Path]:
    require_real_dir(artifact_dir, "artifact root")
    names = sorted(entry.name for entry in artifact_dir.iterdir())
    if names != sorted([BUNDLE_DIR, IDENTITY_FILE]):
        fail("artifact root must contain exactly bundle/ and identity.json")
    bundle = artifact_dir / BUNDLE_DIR
    require_real_dir(bundle, "artifact bundle")
    identity = artifact_dir / IDENTITY_FILE
    require_regular(identity, "artifact identity")
    return bundle, identity


def load_and_verify_artifact(artifact_dir: Path, stage: str) -> ArtifactIdentity:
    if stage not in ARTIFACT_STATES:
        fail("artifact stage must be unsigned or signed")
    bundle, identity_path = _artifact_paths(artifact_dir)
    try:
        data = identity_path.read_bytes()
    except OSError as error:
        fail(f"cannot read artifact identity: {error}")
    identity = parse_identity(data)
    if identity.state != stage:
        fail("artifact identity state does not match the selected stage")
    version = identity.tag[1:]
    expected = expected_entries(version, signed=(stage == SIGNED_STATE))
    validate_bundle_entries(bundle, expected)
    actual = {name: hash_regular_file(bundle / name) for name in sorted(expected)}
    if actual != identity.files:
        fail("artifact bundle files do not match the identity size and SHA256 records")
    return identity


def _new_artifact_root(output_dir: Path) -> Path:
    if output_dir.exists() or output_dir.is_symlink():
        fail("artifact output directory already exists")
    try:
        output_dir.mkdir(parents=True)
        bundle = output_dir / BUNDLE_DIR
        bundle.mkdir()
    except OSError as error:
        fail(f"cannot create artifact output directory: {error}")
    return bundle


def _write_identity(path: Path, identity: ArtifactIdentity) -> None:
    try:
        with path.open("xb") as handle:
            handle.write(identity_to_json_bytes(identity))
    except OSError as error:
        fail(f"cannot write artifact identity: {error}")


def bind_unsigned(request: UnsignedBindRequest) -> ArtifactIdentity:
    validate_tag(request.tag)
    validate_sha(request.source_sha)
    if request.repository_id != EXPECTED_REPOSITORY_ID:
        fail("artifact repository ID does not match the fixed repository")
    validate_positive_int(request.release_id, "release ID")
    validate_positive_int(request.run_id, "producer run ID")
    validate_positive_int(request.run_attempt, "producer run attempt")
    require_real_dir(request.dist, "GoReleaser dist directory")
    expected = expected_entries(request.tag[1:], signed=False)
    bundle = _new_artifact_root(request.output_dir)
    files = {name: copy_and_hash(request.dist / name, bundle / name) for name in sorted(expected)}
    identity = ArtifactIdentity(
        UNSIGNED_STATE,
        request.repository_id,
        request.source_sha,
        request.tag,
        request.release_id,
        request.run_id,
        request.run_attempt,
        artifact_name(UNSIGNED_STATE, request.source_sha, request.run_id, request.run_attempt),
        files,
    )
    _write_identity(request.output_dir / IDENTITY_FILE, identity)
    return identity


def _validate_signed_request(request: SignedBindRequest, unsigned: ArtifactIdentity) -> None:
    validate_positive_int(request.unsigned_artifact_id, "unsigned artifact ID")
    validate_digest(request.unsigned_artifact_digest, "unsigned artifact digest")
    validate_positive_int(request.run_id, "signing run ID")
    validate_positive_int(request.run_attempt, "signing run attempt")
    if request.run_id != unsigned.producer_run_id:
        fail("signed artifact run ID must match the retained unsigned producer run")
    if request.run_attempt < unsigned.producer_run_attempt:
        fail("signed artifact run attempt must not precede the retained unsigned attempt")


def bind_signed(request: SignedBindRequest) -> ArtifactIdentity:
    unsigned = load_and_verify_artifact(request.unsigned_artifact_dir, UNSIGNED_STATE)
    _validate_signed_request(request, unsigned)
    require_regular(request.signature_path, "checksum signature")
    if request.signature_path.stat().st_size == 0:
        fail("checksum signature file is empty")
    bundle = _new_artifact_root(request.output_dir)
    source_bundle = request.unsigned_artifact_dir / BUNDLE_DIR
    files: dict[str, IdentityFile] = {}
    for name in sorted(unsigned.files):
        copied = copy_and_hash(source_bundle / name, bundle / name)
        if copied != unsigned.files[name]:
            fail(f"unsigned bundle bytes changed before signing: {name}")
        files[name] = copied
    files[SIGNATURE_FILE] = copy_and_hash(request.signature_path, bundle / SIGNATURE_FILE)
    expected = expected_entries(unsigned.tag[1:], signed=True)
    if set(files) != expected:
        fail("signed bundle does not contain the six exact release files")
    identity = ArtifactIdentity(
        SIGNED_STATE,
        unsigned.repository_id,
        unsigned.source_sha,
        unsigned.tag,
        unsigned.release_id,
        request.run_id,
        request.run_attempt,
        artifact_name(SIGNED_STATE, unsigned.source_sha, request.run_id, request.run_attempt),
        files,
        request.unsigned_artifact_id,
        request.unsigned_artifact_digest,
    )
    _write_identity(request.output_dir / IDENTITY_FILE, identity)
    return load_and_verify_artifact(request.output_dir, SIGNED_STATE)


def record_upload_values(artifact_id: str, artifact_digest: str) -> dict[str, str]:
    parsed_id = parse_positive_int(artifact_id, "artifact ID")
    validate_digest(artifact_digest, "artifact digest")
    return {"artifact_id": str(parsed_id), "artifact_digest": artifact_digest}
