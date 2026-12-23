"""Archive member safety, attribution, private binary extraction, and metadata proof."""

from __future__ import annotations

import tarfile
from dataclasses import dataclass, field
from pathlib import Path, PurePosixPath

import release_buildinfo as buildinfo
from release_buildinfo import BinaryEvidence
from release_manifest import ArchiveTarget, fail

BINARY_NAME = "chameleon"
PROJECT_ATTRIBUTION_FILES = ("LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md")
GO_LICENSE_MEMBER = "third_party/licenses/go/LICENSE"
GO_PATENTS_MEMBER = "third_party/licenses/go/PATENTS"
GENERATED_LICENSE_PREFIX = "third_party/licenses/"
SHARED_GO_PREFIX = "third_party/licenses/go/"
FORBIDDEN_LICENSE_NAME = "LICENSE-MIT"
REQUIRED_MEMBERS = frozenset(
    {
        BINARY_NAME,
        *PROJECT_ATTRIBUTION_FILES,
        GO_LICENSE_MEMBER,
        GO_PATENTS_MEMBER,
    }
)
SOURCE_ROOT = Path(__file__).resolve().parents[2]


@dataclass
class ArchiveMembers:
    binary: bytes | None = None
    texts: dict[str, bytes] = field(default_factory=dict[str, bytes])
    generated_count: int = 0


def _validate_member_path(name: str) -> None:
    if "\\" in name or "\x00" in name:
        fail(f"archive member has a non-canonical path: {name!r}")
    parts = name.split("/")
    if any(part in ("", ".", "..") for part in parts):
        fail(f"archive member has a non-canonical or traversal path: {name!r}")
    if PurePosixPath(name).as_posix() != name:
        fail(f"archive member has a non-canonical path: {name!r}")


def _member_role(name: str) -> str:
    if name == BINARY_NAME:
        return "binary"
    if name in PROJECT_ATTRIBUTION_FILES or name in (GO_LICENSE_MEMBER, GO_PATENTS_MEMBER):
        return "text"
    if name.rsplit("/", 1)[-1] == FORBIDDEN_LICENSE_NAME:
        fail(f"obsolete {FORBIDDEN_LICENSE_NAME} member is forbidden: {name}")
    if name.startswith(GENERATED_LICENSE_PREFIX) and not name.startswith(SHARED_GO_PREFIX):
        return "generated"
    fail(f"archive contains an unexpected member: {name}")


def _read_member_bytes(member: tarfile.TarInfo, archive: tarfile.TarFile) -> bytes:
    data_file = archive.extractfile(member)
    if data_file is None:
        fail(f"archive member has no readable data: {member.name}")
    with data_file:
        return data_file.read()


def _record_member(members: ArchiveMembers, name: str, role: str, data: bytes) -> None:
    if not data:
        fail(f"archive member is empty: {name}")
    if role == "binary":
        members.binary = data
    elif role == "generated":
        members.generated_count += 1
    else:
        members.texts[name] = data


def _read_archive_members(archive: tarfile.TarFile) -> ArchiveMembers:
    members = ArchiveMembers()
    seen: set[str] = set()
    for member in archive:
        name = member.name
        _validate_member_path(name)
        if name in seen:
            fail(f"archive contains a duplicate member: {name}")
        seen.add(name)
        if not member.isreg():
            fail(f"archive member is a link or special entry: {name}")
        role = _member_role(name)
        _record_member(members, name, role, _read_member_bytes(member, archive))
    missing = sorted(REQUIRED_MEMBERS - seen)
    if missing:
        fail(f"archive is missing required members: {', '.join(missing)}")
    if members.generated_count == 0:
        fail("archive has no generated third-party license payload")
    return members


def _compare_source_text(
    name: str,
    archived: bytes,
    source_path: Path,
    label: str,
) -> None:
    if not source_path.is_file():
        fail(f"required {label} file is missing from the source tree: {source_path}")
    if archived != source_path.read_bytes():
        fail(f"archive member does not match current {label}: {name}")


def _verify_attribution(members: ArchiveMembers, goroot: Path) -> None:
    for name in PROJECT_ATTRIBUTION_FILES:
        _compare_source_text(name, members.texts[name], SOURCE_ROOT / name, "project attribution")
    _compare_source_text(
        GO_LICENSE_MEMBER,
        members.texts[GO_LICENSE_MEMBER],
        goroot / "LICENSE",
        "Go license",
    )
    _compare_source_text(
        GO_PATENTS_MEMBER,
        members.texts[GO_PATENTS_MEMBER],
        goroot / "PATENTS",
        "Go patents",
    )


def _read_members(archive_path: Path) -> ArchiveMembers:
    try:
        with tarfile.open(archive_path, "r:gz") as archive:
            return _read_archive_members(archive)
    except (tarfile.TarError, OSError, EOFError) as error:
        fail(f"could not read archive {archive_path.name}: {error}")


def _require_binary(members: ArchiveMembers) -> bytes:
    if members.binary is None:
        fail(f"archive is missing required members: {BINARY_NAME}")
    return members.binary


def verify_archive(
    archive_path: Path,
    target: ArchiveTarget,
    expected_sha: str,
    goroot: Path,
    evidence: BinaryEvidence,
) -> None:
    """Verify archive safety, attribution, and captured native Go metadata."""
    members = _read_members(archive_path)
    _verify_attribution(members, goroot)
    binary = _require_binary(members)
    buildinfo.verify_build_info(evidence, binary, target, expected_sha)


def extract_archive_binary(
    archive_path: Path,
    target: ArchiveTarget,
    goroot: Path,
    destination: Path,
) -> Path:
    """Write the verified binary member for native go-version metadata capture."""
    members = _read_members(archive_path)
    _verify_attribution(members, goroot)
    binary = _require_binary(members)
    try:
        with destination.open("xb") as handle:
            handle.write(binary)
    except OSError as error:
        fail(f"cannot extract release binary {destination.name}: {error}")
    return destination
