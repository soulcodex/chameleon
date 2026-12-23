"""Pinned release trust-anchor loading and captured GnuPG evidence validation."""

from __future__ import annotations

import hashlib
from dataclasses import dataclass
from pathlib import Path

from release_gpg_records import parse_gpg_status, verify_public_key_binding
from release_lane_captures import MAX_RESPONSE_BYTES
from release_manifest import fail

EXPECTED_PRIMARY_FINGERPRINT = "1781C33D55EEC979A3C5594E2F60D57F220DA3DC"
EXPECTED_SIGNING_SUBKEY_FINGERPRINT = "30E189024E33B36CA07F2A1D7B89A1C55F72C69D"
EXPECTED_PUBLIC_KEY_SHA256 = "731c598b853e73a5c7f13d9e965f8f711717810d9aa648c7d65372f6fcc46c03"

SOURCE_ROOT = Path(__file__).resolve().parents[2]
TRUST_ANCHOR_PATH = SOURCE_ROOT / "release" / "public.asc"
PUBLIC_KEY_CHECK_CAPTURE = "public-key-check-sigs.txt"


@dataclass(frozen=True)
class GpgCaptures:
    """Captured GPG key records and detached-signature evidence."""

    root: Path
    public_key: Path

    def public_key_check(self) -> Path:
        return self.root / PUBLIC_KEY_CHECK_CAPTURE

    def signature_status(self, manifest_name: str) -> Path:
        return self.root / f"{manifest_name}.status.txt"

    def signature_returncode(self, manifest_name: str) -> Path:
        return self.root / f"{manifest_name}.returncode.txt"


def captures_from_directory(root: Path, public_key: Path | None = None) -> GpgCaptures:
    return GpgCaptures(root, TRUST_ANCHOR_PATH if public_key is None else public_key)


def _require_regular(path: Path, label: str) -> None:
    if path.is_symlink() or not path.is_file():
        fail(f"{label} is missing, not a regular file, or a symlink: {path}")


def _read_capture_text(path: Path, label: str) -> str:
    _require_regular(path, label)
    try:
        data = path.read_bytes()
    except OSError as error:
        fail(f"{label} is unreadable: {error}")
    if len(data) > MAX_RESPONSE_BYTES:
        fail(f"{label} exceeds the bounded read")
    try:
        return data.decode("utf-8")
    except UnicodeDecodeError as error:
        fail(f"{label} is not valid UTF-8: {error}")


def _checked_public_key(path: Path) -> bytes:
    _require_regular(path, "release public certificate")
    try:
        data = path.read_bytes()
    except OSError as error:
        fail(f"release public certificate is unreadable: {error}")
    actual = hashlib.sha256(data).hexdigest()
    if actual != EXPECTED_PUBLIC_KEY_SHA256:
        fail(
            f"release public certificate SHA256 {actual} does not match the repository trust anchor"
        )
    return data


def load_pinned_public_key() -> bytes:
    """Read the release certificate after checking its pinned SHA256 digest."""
    return _checked_public_key(TRUST_ANCHOR_PATH)


def validate_public_key(path: Path) -> None:
    _checked_public_key(path)


def verify_captured_public_key(captures: GpgCaptures) -> None:
    text = _read_capture_text(captures.public_key_check(), "public key records")
    verify_public_key_binding(
        text,
        EXPECTED_PRIMARY_FINGERPRINT,
        EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
    )


def _read_returncode(path: Path, manifest_name: str) -> int:
    text = _read_capture_text(path, f"{manifest_name} signature return code")
    try:
        return int(text.strip())
    except ValueError:
        fail(f"{manifest_name} signature return code is not an integer")


def verify_detached_signature(
    captures: GpgCaptures,
    manifest_name: str,
    manifest: Path,
    signature: Path,
) -> None:
    """Verify captured native GnuPG evidence for one detached manifest signature."""
    validate_public_key(captures.public_key)
    verify_captured_public_key(captures)
    _require_regular(manifest, "checksum manifest")
    _require_regular(signature, "checksum signature")
    returncode = _read_returncode(captures.signature_returncode(manifest_name), manifest_name)
    status = _read_capture_text(captures.signature_status(manifest_name), "signature status")
    parse_gpg_status(
        status,
        EXPECTED_PRIMARY_FINGERPRINT,
        EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
    )
    if returncode != 0:
        fail("GPG rejected the checksum signature")
