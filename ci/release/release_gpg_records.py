"""GPG key-record and detached-signature status validation."""

from __future__ import annotations

from dataclasses import dataclass, field

from release_manifest import fail

GPG_STATUS_PREFIX = "[GNUPG:] "
GPG_VALIDSIG_STATUS = "VALIDSIG"
GPG_PRIMARY_KEY_RECORD = "pub"
GPG_PRIVATE_PRIMARY_KEY_RECORD = "sec"
GPG_SUBKEY_RECORD = "sub"
GPG_PRIVATE_SUBKEY_RECORD = "ssb"
GPG_FINGERPRINT_RECORD = "fpr"
GPG_SIGNATURE_RECORD = "sig"
GPG_KEY_RECORD_KINDS = frozenset(
    {
        GPG_PRIMARY_KEY_RECORD,
        GPG_PRIVATE_PRIMARY_KEY_RECORD,
        GPG_SUBKEY_RECORD,
        GPG_PRIVATE_SUBKEY_RECORD,
    }
)
GPG_SIGNING_CAPABILITY = "s"
GPG_VALID_SIGNATURE_MARKER = "!"
GPG_RECORD_TYPE_INDEX = 0
GPG_FINGERPRINT_FIELD_INDEX = 9
GPG_CAPABILITIES_INDEX = 11
GPG_SIGNATURE_VALIDITY_INDEX = 1
GPG_VALIDSIG_STATUS_TYPE_INDEX = 0
GPG_VALIDSIG_MIN_FIELDS = 11
GPG_VALIDSIG_SUBKEY_FINGERPRINT_INDEX = 1
GPG_VALIDSIG_PRIMARY_FINGERPRINT_INDEX = -1
GPG_FORBIDDEN_STATUSES = frozenset(
    {
        "BADSIG",
        "ERRSIG",
        "EXPSIG",
        "EXPKEYSIG",
        "REVKEYSIG",
        "NO_PUBKEY",
        "FAILURE",
    }
)
SINGLE_RECORD_COUNT = 1


@dataclass
class GpgKeyRecord:
    kind: str
    fields: list[str]
    fingerprint: str | None = None
    signatures: list[list[str]] = field(default_factory=list[list[str]])


def gpg_records(output: str) -> list[GpgKeyRecord]:
    records: list[GpgKeyRecord] = []
    current: GpgKeyRecord | None = None
    for line in output.splitlines():
        fields = line.split(":")
        if not fields:
            continue
        kind = fields[GPG_RECORD_TYPE_INDEX]
        if kind in GPG_KEY_RECORD_KINDS:
            current = GpgKeyRecord(kind=kind, fields=fields)
            records.append(current)
        elif (
            kind == GPG_FINGERPRINT_RECORD
            and current is not None
            and len(fields) > GPG_FINGERPRINT_FIELD_INDEX
        ):
            current.fingerprint = fields[GPG_FINGERPRINT_FIELD_INDEX].upper()
        elif kind == GPG_SIGNATURE_RECORD and current is not None:
            current.signatures.append(fields)
    return records


def _single_key_record(
    records: list[GpgKeyRecord],
    kind: str,
    fingerprint: str,
    message: str,
) -> GpgKeyRecord:
    matches = [
        record for record in records if record.kind == kind and record.fingerprint == fingerprint
    ]
    if len(matches) != SINGLE_RECORD_COUNT:
        fail(message)
    return matches[0]


def _signed_by_expected_primary(record: GpgKeyRecord, primary_fingerprint: str) -> bool:
    for signature in record.signatures:
        if len(signature) <= GPG_SIGNATURE_VALIDITY_INDEX:
            continue
        if signature[GPG_SIGNATURE_VALIDITY_INDEX] != GPG_VALID_SIGNATURE_MARKER:
            continue
        if any(field.upper() == primary_fingerprint for field in signature):
            return True
    return False


def verify_public_key_binding(
    output: str,
    primary_fingerprint: str,
    signing_fingerprint: str,
) -> None:
    """Verify the pinned primary self-certification and signing subkey binding."""
    records = gpg_records(output)
    primary = _single_key_record(
        records,
        GPG_PRIMARY_KEY_RECORD,
        primary_fingerprint,
        "release public key does not contain exactly one expected primary key",
    )
    subkey = _single_key_record(
        records,
        GPG_SUBKEY_RECORD,
        signing_fingerprint,
        "release public key does not contain exactly one expected signing subkey",
    )
    if (
        len(primary.fields) <= GPG_CAPABILITIES_INDEX
        or len(subkey.fields) <= GPG_CAPABILITIES_INDEX
    ):
        fail("GPG key records are missing capability fields")
    if GPG_SIGNING_CAPABILITY not in subkey.fields[GPG_CAPABILITIES_INDEX]:
        fail("expected signing subkey does not advertise the signing capability")
    if not _signed_by_expected_primary(primary, primary_fingerprint):
        fail("primary key self-signature is not valid")
    if not _signed_by_expected_primary(subkey, primary_fingerprint):
        fail("signing subkey binding signature is not valid")


def parse_gpg_status(
    output: str,
    primary_fingerprint: str,
    signing_fingerprint: str,
) -> None:
    """Require exactly one valid signature bound to the pinned signing subkey and primary."""
    valid_signatures: list[list[str]] = []
    for line in output.splitlines():
        if not line.startswith(GPG_STATUS_PREFIX):
            continue
        parts = line[len(GPG_STATUS_PREFIX) :].split()
        if not parts:
            continue
        status_type = parts[GPG_VALIDSIG_STATUS_TYPE_INDEX]
        if status_type in GPG_FORBIDDEN_STATUSES:
            fail(f"GPG reported {status_type}")
        if status_type == GPG_VALIDSIG_STATUS:
            valid_signatures.append(parts)
    if len(valid_signatures) != SINGLE_RECORD_COUNT:
        fail("expected exactly one GPG VALIDSIG status")
    fields = valid_signatures[0]
    if len(fields) < GPG_VALIDSIG_MIN_FIELDS:
        fail("GPG VALIDSIG status does not include the primary-key fingerprint")
    if fields[GPG_VALIDSIG_SUBKEY_FINGERPRINT_INDEX].upper() != signing_fingerprint:
        fail("signature was not made by the expected signing subkey")
    if fields[GPG_VALIDSIG_PRIMARY_FINGERPRINT_INDEX].upper() != primary_fingerprint:
        fail("signature is not bound to the expected primary key")
