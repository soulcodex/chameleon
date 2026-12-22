#!/usr/bin/env python3
"""Public signing fingerprints and captured GnuPG secret-availability validation."""

from __future__ import annotations

import argparse
import sys
from dataclasses import dataclass
from pathlib import Path
from typing import NoReturn

sys.dont_write_bytecode = True

from release_gpg import (  # noqa: E402
    EXPECTED_PRIMARY_FINGERPRINT,
    EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
)

SECRET_RECORD_KINDS = frozenset({"sec", "ssb"})
FINGERPRINT_FIELD_INDEX = 9
CAPABILITIES_FIELD_INDEX = 11
TOKEN_STATE_FIELD_INDEX = 14
AVAILABLE_TOKEN_STATES = frozenset({"", "+"})
STUB_MARKER = "#"


class SigningError(ValueError):
    """Raised when signing availability or public fingerprint binding fails."""


def fail(message: str) -> NoReturn:
    raise SigningError(message)


@dataclass
class SecretRecord:
    kind: str
    capabilities: str
    token_state: str
    fingerprint: str = ""


def secret_records(output: str) -> list[SecretRecord]:
    records: list[SecretRecord] = []
    current: SecretRecord | None = None
    for line in output.splitlines():
        fields = line.split(":")
        if not fields:
            continue
        kind = fields[0]
        if kind in SECRET_RECORD_KINDS:
            capabilities = (
                fields[CAPABILITIES_FIELD_INDEX] if len(fields) > CAPABILITIES_FIELD_INDEX else ""
            )
            token_state = (
                fields[TOKEN_STATE_FIELD_INDEX] if len(fields) > TOKEN_STATE_FIELD_INDEX else ""
            )
            current = SecretRecord(kind, capabilities, token_state)
            records.append(current)
        elif kind == "fpr" and current is not None and not current.fingerprint:
            if len(fields) <= FINGERPRINT_FIELD_INDEX:
                fail("GnuPG secret key listing has an incomplete fingerprint record")
            current.fingerprint = fields[FINGERPRINT_FIELD_INDEX].upper()
    return records


def _signing_capable(capabilities: str) -> bool:
    return "s" in capabilities.lower() and "D" not in capabilities


def _validate_primary(records: list[SecretRecord], primary: str) -> None:
    primaries = [record for record in records if record.kind == "sec"]
    if len(primaries) != 1:
        fail("secret listing must contain exactly one primary secret record")
    primary_record = primaries[0]
    if primary_record.fingerprint != primary:
        fail("secret listing primary certificate does not match the pinned primary key")
    if primary_record.token_state != STUB_MARKER:
        fail("private primary key material must be unavailable in the isolated keyring")


def _validate_signing_subkey(records: list[SecretRecord], signing: str) -> None:
    subkeys = [record for record in records if record.kind == "ssb"]
    intended = [record for record in subkeys if record.fingerprint == signing]
    if len(intended) != 1:
        fail("secret listing must contain exactly one intended signing subkey record")
    target = intended[0]
    if not _signing_capable(target.capabilities):
        fail("intended signing subkey does not advertise usable signing capability")
    if target.token_state not in AVAILABLE_TOKEN_STATES:
        fail("intended signing subkey private material is unavailable")
    for record in subkeys:
        if record is target:
            continue
        if record.token_state != STUB_MARKER:
            fail("secret listing contains unrelated usable private subkey material")


def validate_secret_records(output: str, primary: str, signing: str) -> None:
    """Validate unavailable primary, one usable signing subkey, and no unrelated secrets."""
    records = secret_records(output)
    if any(not record.fingerprint for record in records):
        fail("GnuPG secret key listing is missing a recorded fingerprint")
    _validate_primary(records, primary.upper())
    _validate_signing_subkey(records, signing.upper())


def validate_fingerprints(primary: str, signing: str) -> None:
    """Require environment public fingerprints to match the fixed release pins."""
    if primary != EXPECTED_PRIMARY_FINGERPRINT:
        fail("CHAMELEON_GPG_PRIMARY_FINGERPRINT does not match the pinned primary key")
    if signing != EXPECTED_SIGNING_SUBKEY_FINGERPRINT:
        fail("CHAMELEON_GPG_SIGNING_FINGERPRINT does not match the pinned signing subkey")


def read_secret_listing(path: Path) -> str:
    """Read captured GnuPG colon secret-key records as data."""
    try:
        return path.read_text(encoding="utf-8", errors="replace")
    except OSError as error:
        fail(f"could not read captured GnuPG secret listing: {error}")


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="release_signing.py")
    sub = parser.add_subparsers(dest="command", required=True)
    for name in ("fingerprints", "check-secret"):
        command = sub.add_parser(name)
        command.add_argument("--primary-fingerprint", required=True)
        command.add_argument("--signing-fingerprint", required=True)
        if name == "check-secret":
            command.add_argument("--secret-listing", required=True, type=Path)
    return parser


def main(argv: list[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    try:
        validate_fingerprints(args.primary_fingerprint, args.signing_fingerprint)
        if args.command == "check-secret":
            listing = read_secret_listing(args.secret_listing)
            validate_secret_records(
                listing,
                args.primary_fingerprint,
                args.signing_fingerprint,
            )
    except (SigningError, OSError) as error:
        print(f"release_signing.py: {error}", file=sys.stderr)
        return 1
    print(f"release_signing.py: {args.command} verified")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
