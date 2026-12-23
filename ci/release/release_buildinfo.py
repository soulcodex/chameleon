"""Pure Go build-info capture reading and non-executing binary metadata validation."""

from __future__ import annotations

import hashlib
import re
from dataclasses import dataclass, field
from pathlib import Path

from release_lane_captures import MAX_RESPONSE_BYTES
from release_manifest import ArchiveTarget, fail

MAIN_PACKAGE_PATH = "github.com/soulcodex/chameleon/cmd/chameleon"
MAIN_MODULE_PATH = "github.com/soulcodex/chameleon"
MIN_BUILD_FIELD_COUNT = 2
TAB = "\t"
BUILD_INFO_SUFFIX = ".buildinfo.txt"
BINARY_SHA256_SUFFIX = ".sha256.txt"
SHA256_PATTERN = re.compile(r"^[0-9a-f]{64}$")


@dataclass
class BuildInfo:
    paths: list[str] = field(default_factory=list[str])
    modules: list[str] = field(default_factory=list[str])
    settings: dict[str, list[str]] = field(default_factory=dict[str, list[str]])


def capture_name(target: ArchiveTarget) -> str:
    return f"{target.os_name}_{target.arch}{BUILD_INFO_SUFFIX}"


def _read_capture(directory: Path, name: str) -> bytes:
    path = directory / name
    if path.is_symlink() or not path.is_file():
        fail(f"Go build-info capture is missing, not a regular file, or a symlink: {path.name}")
    try:
        data = path.read_bytes()
    except OSError as error:
        fail(f"cannot read Go build-info capture {path.name}: {error}")
    if len(data) > MAX_RESPONSE_BYTES:
        fail(f"{path.name} exceeds the bounded read")
    return data


def read_build_info_capture(directory: Path, target: ArchiveTarget) -> str:
    """Read one bounded native go-version build-info capture for a target."""
    try:
        return _read_capture(directory, capture_name(target)).decode("utf-8")
    except UnicodeDecodeError as error:
        fail(f"{capture_name(target)} is not valid UTF-8: {error}")


def read_binary_sha256_capture(directory: Path, target: ArchiveTarget) -> str:
    """Read the native sha256sum capture that binds build info to archive bytes."""
    name = f"{target.os_name}_{target.arch}{BINARY_SHA256_SUFFIX}"
    try:
        text = _read_capture(directory, name).decode("ascii")
    except UnicodeDecodeError as error:
        fail(f"{name} is not ASCII: {error}")
    fields = text.split()
    if not fields or SHA256_PATTERN.fullmatch(fields[0]) is None:
        fail(f"{name} does not start with a canonical SHA256 digest")
    return fields[0]


def _record_build_field(info: BuildInfo, kind: str, value: str) -> None:
    if kind == "path":
        info.paths.append(value)
    elif kind == "mod":
        info.modules.append(value)
    elif kind == "build":
        key, separator, setting_value = value.partition("=")
        if separator:
            info.settings.setdefault(key, []).append(setting_value)


def parse_build_info(output: str) -> BuildInfo:
    info = BuildInfo()
    for line in output.splitlines():
        if not line.startswith(TAB):
            continue
        fields = line.strip().split(TAB)
        if len(fields) < MIN_BUILD_FIELD_COUNT:
            continue
        _record_build_field(info, fields[0], fields[1])
    return info


def _expected_settings(target: ArchiveTarget, expected_sha: str) -> dict[str, str]:
    return {
        "GOOS": target.os_name,
        "GOARCH": target.arch,
        "CGO_ENABLED": "0",
        "vcs": "git",
        "vcs.revision": expected_sha,
        "vcs.modified": "false",
    }


def _validate_build_info(info: BuildInfo, target: ArchiveTarget, expected_sha: str) -> None:
    if info.paths != [MAIN_PACKAGE_PATH]:
        fail(f"archive binary has an unexpected main package for {target.os_name}_{target.arch}")
    if info.modules != [MAIN_MODULE_PATH]:
        fail(f"archive binary has an unexpected main module for {target.os_name}_{target.arch}")
    for key, expected in _expected_settings(target, expected_sha).items():
        values = info.settings.get(key, [])
        if values != [expected]:
            fail(
                f"archive binary build setting {key} is {values!r}, "
                f"expected {expected!r} for {target.os_name}_{target.arch}"
            )


def verify_build_info(
    evidence: BinaryEvidence,
    binary_bytes: bytes,
    target: ArchiveTarget,
    expected_sha: str,
) -> None:
    """Validate captured native go-version metadata bound to the archive binary."""
    if evidence.sha256 != hashlib.sha256(binary_bytes).hexdigest():
        fail(
            f"archive binary SHA256 does not match the captured build-info provenance "
            f"for {target.os_name}_{target.arch}"
        )
    _validate_build_info(parse_build_info(evidence.build_info), target, expected_sha)


@dataclass(frozen=True)
class BinaryEvidence:
    build_info: str
    sha256: str


def read_binary_evidence(directory: Path, target: ArchiveTarget) -> BinaryEvidence:
    return BinaryEvidence(
        read_build_info_capture(directory, target),
        read_binary_sha256_capture(directory, target),
    )
