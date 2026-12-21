"""Release identity, bundle layout, checksum manifest, and archive naming."""

from __future__ import annotations

import hashlib
import re
import stat
from dataclasses import dataclass
from pathlib import Path
from typing import NoReturn

PROJECT_NAME = "chameleon"
CHECKSUM_FILE = "SHA256SUMS"
SIGNATURE_FILE = "SHA256SUMS.sig"
COMMIT_SHA_PATTERN = re.compile(r"^(?:[0-9a-f]{40}|[0-9a-f]{64})$")
RELEASE_TAG_PATTERN = re.compile(r"^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$")
SNAPSHOT_VERSION_PATTERN = re.compile(r"^0\.0\.0-SNAPSHOT-([0-9a-f]{7})$")
MANIFEST_LINE_PATTERN = re.compile(r"^([0-9a-f]{64})  (.+)$")
HASH_CHUNK_SIZE = 1024 * 1024


@dataclass(frozen=True)
class ArchiveTarget:
    os_name: str
    arch: str

    def archive_name(self, version: str) -> str:
        return f"{PROJECT_NAME}_{version}_{self.os_name}_{self.arch}.tar.gz"


TARGETS: tuple[ArchiveTarget, ...] = (
    ArchiveTarget("darwin", "amd64"),
    ArchiveTarget("darwin", "arm64"),
    ArchiveTarget("linux", "amd64"),
    ArchiveTarget("linux", "arm64"),
)


class ReleaseVerificationError(ValueError):
    """Raised when a release bundle fails a local verification contract."""


def fail(message: str) -> NoReturn:
    raise ReleaseVerificationError(message)


def validate_commit_sha(sha: str) -> None:
    if not COMMIT_SHA_PATTERN.fullmatch(sha):
        fail("--sha must be a full lowercase 40- or 64-character commit ID")


def resolve_snapshot_version(version: str, sha: str) -> str:
    match = SNAPSHOT_VERSION_PATTERN.fullmatch(version)
    if match is None or match.group(1) != sha[:7]:
        fail("snapshot --version must be 0.0.0-SNAPSHOT-<first 7 SHA characters> matching --sha")
    return version


def resolve_release_version(tag: str) -> str:
    if not RELEASE_TAG_PATTERN.fullmatch(tag):
        fail("--tag must be a canonical release tag vMAJOR.MINOR.PATCH")
    return tag[1:]


def expected_archives(version: str) -> dict[str, ArchiveTarget]:
    return {target.archive_name(version): target for target in TARGETS}


def expected_entries(version: str, signed: bool) -> set[str]:
    names = set(expected_archives(version)) | {CHECKSUM_FILE}
    if signed:
        names.add(SIGNATURE_FILE)
    return names


def validate_bundle_entries(bundle: Path, expected_names: set[str]) -> None:
    if not bundle.is_dir():
        fail(f"bundle directory does not exist or is not a directory: {bundle}")
    seen: set[str] = set()
    for entry in bundle.iterdir():
        name = entry.name
        if name not in expected_names:
            fail(f"unexpected entry in bundle: {name}")
        if entry.is_symlink():
            fail(f"bundle asset is a symlink: {name}")
        mode = entry.stat(follow_symlinks=False).st_mode
        if not stat.S_ISREG(mode):
            fail(f"bundle asset is not a regular file: {name}")
        seen.add(name)
    missing = sorted(expected_names - seen)
    if missing:
        fail(f"bundle is missing required entries: {', '.join(missing)}")


def _decode_manifest(path: Path) -> list[str]:
    data = path.read_bytes()
    try:
        text = data.decode("ascii")
    except UnicodeDecodeError as error:
        fail(f"{CHECKSUM_FILE} is not ASCII: {error}")
    if "\r" in text:
        fail(f"{CHECKSUM_FILE} contains carriage returns")
    lines = text.split("\n")
    if lines and lines[-1] == "":
        lines.pop()
    if not lines:
        fail(f"{CHECKSUM_FILE} is empty")
    return lines


def parse_manifest(path: Path, expected_names: set[str]) -> dict[str, str]:
    entries: dict[str, str] = {}
    for line_number, line in enumerate(_decode_manifest(path), start=1):
        match = MANIFEST_LINE_PATTERN.fullmatch(line)
        if match is None:
            fail(f"{CHECKSUM_FILE} has a malformed row at line {line_number}")
        digest, name = match.groups()
        if name not in expected_names:
            fail(f"{CHECKSUM_FILE} references an unexpected archive: {name}")
        if name in entries:
            fail(f"{CHECKSUM_FILE} contains a duplicate row for {name}")
        entries[name] = digest
    missing = sorted(expected_names - set(entries))
    if missing:
        fail(f"{CHECKSUM_FILE} is missing rows for: {', '.join(missing)}")
    return entries


def _file_sha256(path: Path) -> str:
    digest = hashlib.sha256()
    with path.open("rb") as handle:
        while chunk := handle.read(HASH_CHUNK_SIZE):
            digest.update(chunk)
    return digest.hexdigest()


def verify_archive_digest(path: Path, expected_digest: str) -> None:
    actual = _file_sha256(path)
    if actual != expected_digest:
        fail(f"archive SHA256 does not match {CHECKSUM_FILE}: {path.name}")
