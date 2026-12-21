"""Archive and checksum bundle fixtures for command-level verifier tests."""

from __future__ import annotations

import io
import tarfile
from collections.abc import Callable
from pathlib import Path

from test_go_fixtures import TARGETS, TinyProject, archive_name, file_sha256

REPO_ROOT = Path(__file__).resolve().parents[2]
PROJECT_FILES = ("LICENSE", "NOTICE", "THIRD_PARTY_NOTICES.md")
GENERATED_MEMBER = "third_party/licenses/example.test/module/LICENSE"
GENERATED_CONTENT = b"Example third-party license text.\n"
Member = tuple[str, str, bytes]
MemberBuilder = Callable[[tuple[str, str], list[Member]], list[Member]]


def standard_members(
    project: TinyProject,
    target: tuple[str, str],
    source_root: Path,
) -> list[Member]:
    return [
        ("chameleon", "file", project.binaries[target].read_bytes()),
        ("LICENSE", "file", (source_root / "LICENSE").read_bytes()),
        ("NOTICE", "file", (source_root / "NOTICE").read_bytes()),
        (
            "THIRD_PARTY_NOTICES.md",
            "file",
            (source_root / "THIRD_PARTY_NOTICES.md").read_bytes(),
        ),
        (
            "third_party/licenses/go/LICENSE",
            "file",
            (project.goroot / "LICENSE").read_bytes(),
        ),
        (
            "third_party/licenses/go/PATENTS",
            "file",
            (project.goroot / "PATENTS").read_bytes(),
        ),
        (GENERATED_MEMBER, "file", GENERATED_CONTENT),
    ]


def _add_member(archive: tarfile.TarFile, name: str, kind: str, payload: bytes) -> None:
    info = tarfile.TarInfo(name)
    if kind == "file":
        info.type = tarfile.REGTYPE
        info.mode = 0o755 if name == "chameleon" else 0o644
        info.size = len(payload)
        archive.addfile(info, io.BytesIO(payload))
    elif kind == "symlink":
        info.type = tarfile.SYMTYPE
        info.mode = 0o777
        info.linkname = payload.decode("utf-8")
        archive.addfile(info)
    elif kind == "fifo":
        info.type = tarfile.FIFOTYPE
        info.mode = 0o644
        archive.addfile(info)
    else:
        raise ValueError(f"unsupported fixture member kind: {kind}")


def write_archive(path: Path, members: list[Member]) -> None:
    with tarfile.open(path, "w:gz") as archive:
        for name, kind, payload in members:
            _add_member(archive, name, kind, payload)


def write_checksums(bundle: Path, version: str) -> dict[str, str]:
    digests: dict[str, str] = {}
    lines: list[str] = []
    for goos, goarch in TARGETS:
        name = archive_name(version, goos, goarch)
        digest = file_sha256(bundle / name)
        digests[name] = digest
        lines.append(f"{digest}  {name}\n")
    (bundle / "SHA256SUMS").write_text("".join(sorted(lines)), encoding="ascii")
    return digests


def write_bundle(
    bundle: Path,
    project: TinyProject,
    version: str,
    *,
    source_root: Path = REPO_ROOT,
    member_builder: MemberBuilder | None = None,
) -> None:
    bundle.mkdir(parents=True)
    for target in TARGETS:
        members = standard_members(project, target, source_root)
        if member_builder is not None:
            members = member_builder(target, members)
        write_archive(bundle / archive_name(version, *target), members)
    write_checksums(bundle, version)


def read_checksum_lines(bundle: Path) -> list[str]:
    return (bundle / "SHA256SUMS").read_text(encoding="ascii").splitlines()


def write_checksum_lines(bundle: Path, lines: list[str]) -> None:
    (bundle / "SHA256SUMS").write_text("\n".join(lines) + "\n", encoding="ascii")
