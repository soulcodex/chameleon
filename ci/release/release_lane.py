#!/usr/bin/env python3
"""Chameleon release-lane hosted-state and artifact identity CLI."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

sys.dont_write_bytecode = True

import release_lane_artifacts as artifacts  # noqa: E402
import release_lane_records as records  # noqa: E402
import release_lane_selection as selection  # noqa: E402
import release_lane_transitions as transitions  # noqa: E402
from release_lane_identity import ArtifactIdentity  # noqa: E402
from release_lane_records import ReleaseLaneError, write_outputs  # noqa: E402
from release_manifest import ReleaseVerificationError  # noqa: E402


def _add_output_option(parser: argparse.ArgumentParser) -> None:
    parser.add_argument("--outputs", required=True, type=Path)


def _add_context_parser(sub: argparse._SubParsersAction[argparse.ArgumentParser]) -> None:
    parser = sub.add_parser("context")
    parser.add_argument("--event", required=True, type=Path)
    parser.add_argument("--captures", required=True, type=Path)
    parser.add_argument("--event-name", required=True)
    parser.add_argument("--repository", required=True)
    parser.add_argument("--ref", required=True)
    parser.add_argument("--sha", required=True)
    parser.add_argument("--automation-enabled", required=True)
    parser.add_argument("--operation", default=None)
    parser.add_argument("--source-run-id", default="")
    parser.add_argument("--signed-artifact-id", default="")
    _add_output_option(parser)


def _add_selection_parsers(sub: argparse._SubParsersAction[argparse.ArgumentParser]) -> None:
    select_release = sub.add_parser("select-release")
    for name in (
        "app-slug",
        "release-created",
        "releases-created",
        "paths-released",
        "prs-created",
        "release-id",
        "tag-name",
        "release-sha",
        "version",
    ):
        select_release.add_argument(f"--{name}", default="")
    select_release.add_argument("--source-sha", default="")
    select_release.add_argument("--candidate-only", action="store_true")
    select_release.add_argument("--captures", default=None, type=Path)
    _add_output_option(select_release)
    select_artifact = sub.add_parser("select-artifact")
    select_artifact.add_argument("--stage", required=True)
    select_artifact.add_argument("--artifact-id", required=True)
    select_artifact.add_argument("--source-run-id", required=True)
    select_artifact.add_argument("--source-sha", required=True)
    select_artifact.add_argument("--expected-digest", default="")
    select_artifact.add_argument("--captures", required=True, type=Path)
    select_artifact.add_argument("--metadata-only", action="store_true")
    _add_output_option(select_artifact)


def _add_verify_parser(sub: argparse._SubParsersAction[argparse.ArgumentParser]) -> None:
    verify = sub.add_parser("verify-artifact")
    verify.add_argument("--stage", required=True)
    verify.add_argument("--artifact-dir", required=True, type=Path)
    verify.add_argument("--artifact-name", required=True)
    verify.add_argument("--artifact-digest", required=True)
    verify.add_argument("--source-run-id", required=True)
    verify.add_argument("--producer-run-attempt", required=True)
    verify.add_argument("--source-sha", required=True)
    verify.add_argument("--release-captures", default=None, type=Path)
    _add_output_option(verify)


def _add_binding_parsers(sub: argparse._SubParsersAction[argparse.ArgumentParser]) -> None:
    bind_unsigned = sub.add_parser("bind-unsigned")
    bind_unsigned.add_argument("--dist", required=True, type=Path)
    bind_unsigned.add_argument("--output-dir", required=True, type=Path)
    bind_unsigned.add_argument("--tag", required=True)
    bind_unsigned.add_argument("--sha", required=True)
    bind_unsigned.add_argument("--release-id", required=True)
    bind_unsigned.add_argument("--repository-id", required=True)
    bind_unsigned.add_argument("--run-id", required=True)
    bind_unsigned.add_argument("--run-attempt", required=True)
    _add_output_option(bind_unsigned)
    bind_signed = sub.add_parser("bind-signed")
    bind_signed.add_argument("--unsigned-artifact-dir", required=True, type=Path)
    bind_signed.add_argument("--signature", required=True, type=Path)
    bind_signed.add_argument("--output-dir", required=True, type=Path)
    bind_signed.add_argument("--unsigned-artifact-id", required=True)
    bind_signed.add_argument("--unsigned-artifact-digest", required=True)
    bind_signed.add_argument("--run-id", required=True)
    bind_signed.add_argument("--run-attempt", required=True)
    _add_output_option(bind_signed)
    record = sub.add_parser("record-upload")
    record.add_argument("--artifact-id", required=True)
    record.add_argument("--artifact-digest", required=True)
    _add_output_option(record)


def _add_publish_parser(sub: argparse._SubParsersAction[argparse.ArgumentParser]) -> None:
    publish = sub.add_parser("publish")
    publish.add_argument("--publish", required=True, choices=("true", "false"))
    publish.add_argument("--artifact-dir", required=True, type=Path)
    publish.add_argument("--artifact-id", required=True)
    publish.add_argument("--artifact-digest", required=True)
    publish.add_argument("--source-run-id", required=True)
    publish.add_argument("--source-run-attempt", required=True)
    publish.add_argument("--source-sha", required=True)
    publish.add_argument("--tag", required=True)
    publish.add_argument("--release-id", required=True)
    _add_output_option(publish)


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="release_lane.py")
    sub = parser.add_subparsers(dest="command", required=True)
    _add_context_parser(sub)
    _add_selection_parsers(sub)
    _add_verify_parser(sub)
    _add_binding_parsers(sub)
    _add_publish_parser(sub)
    return parser


def _context(args: argparse.Namespace) -> dict[str, str]:
    try:
        event_bytes = args.event.read_bytes()
    except OSError as error:
        records.fail(f"cannot read event payload: {error}")
    inputs = selection.ContextInput(
        args.event_name,
        args.repository,
        args.ref,
        args.sha,
        args.automation_enabled,
        args.operation,
        args.source_run_id,
        args.signed_artifact_id,
    )
    return selection.run_context(event_bytes, inputs, args.captures)


def _select_release(args: argparse.Namespace) -> dict[str, str]:
    outputs = records.MetadataOutputs(
        args.app_slug,
        args.release_created,
        args.releases_created,
        args.paths_released,
        args.prs_created,
        args.release_id,
        args.tag_name,
        args.release_sha,
        args.version,
    )
    return selection.run_select_release(
        outputs, args.source_sha, candidate_only=args.candidate_only, captures=args.captures
    )


def _select_artifact(args: argparse.Namespace) -> dict[str, str]:
    expected = args.expected_digest or None
    request = selection.SelectArtifactRequest(
        args.stage,
        records.parse_positive_int(args.artifact_id, "artifact ID"),
        records.parse_positive_int(args.source_run_id, "source run ID"),
        args.source_sha,
        expected,
    )
    return selection.select_artifact(request, args.captures, metadata_only=args.metadata_only)


def _verify_artifact(args: argparse.Namespace) -> dict[str, str]:
    request = selection.VerifyArtifactRequest(
        args.stage,
        args.artifact_dir,
        args.artifact_name,
        args.artifact_digest,
        records.parse_positive_int(args.source_run_id, "source run ID"),
        records.parse_positive_int(args.producer_run_attempt, "producer run attempt"),
        args.source_sha,
        args.release_captures,
    )
    return selection.verify_artifact(request)


def _bind_unsigned(args: argparse.Namespace) -> dict[str, str]:
    request = artifacts.UnsignedBindRequest(
        args.dist,
        args.output_dir,
        args.tag,
        args.sha,
        records.parse_positive_int(args.release_id, "release ID"),
        records.parse_positive_int(args.repository_id, "repository ID"),
        records.parse_positive_int(args.run_id, "producer run ID"),
        records.parse_positive_int(args.run_attempt, "producer run attempt"),
    )
    identity = artifacts.bind_unsigned(request)
    return _binding_outputs(args.output_dir, identity)


def _bind_signed(args: argparse.Namespace) -> dict[str, str]:
    request = artifacts.SignedBindRequest(
        args.unsigned_artifact_dir,
        args.signature,
        args.output_dir,
        records.parse_positive_int(args.unsigned_artifact_id, "unsigned artifact ID"),
        args.unsigned_artifact_digest,
        records.parse_positive_int(args.run_id, "signing run ID"),
        records.parse_positive_int(args.run_attempt, "signing run attempt"),
    )
    identity = artifacts.bind_signed(request)
    return _binding_outputs(args.output_dir, identity)


def _binding_outputs(output_dir: Path, identity: ArtifactIdentity) -> dict[str, str]:
    return {
        "artifact_name": identity.artifact_name,
        "bundle_path": str(output_dir / artifacts.BUNDLE_DIR),
        "identity_path": str(output_dir / artifacts.IDENTITY_FILE),
    }


def _record_upload(args: argparse.Namespace) -> dict[str, str]:
    return artifacts.record_upload_values(args.artifact_id, args.artifact_digest)


def _publish(args: argparse.Namespace) -> dict[str, str]:
    request = transitions.PublishRequest(
        args.publish == "true",
        args.artifact_dir,
        records.parse_positive_int(args.artifact_id, "signed artifact ID"),
        args.artifact_digest,
        records.parse_positive_int(args.source_run_id, "source run ID"),
        records.parse_positive_int(args.source_run_attempt, "source run attempt"),
        args.source_sha,
        args.tag,
        records.parse_positive_int(args.release_id, "release ID"),
    )
    return transitions.run_publish(request)


def _failure_fields(args: argparse.Namespace) -> dict[str, str]:
    fields: dict[str, str] = {}
    for key in (
        "source_sha",
        "sha",
        "tag",
        "release_id",
        "source_run_id",
        "signed_artifact_id",
        "artifact_id",
    ):
        value = getattr(args, key, "")
        if value not in ("", None):
            fields[key] = str(value)
    return fields


def _dispatch(args: argparse.Namespace) -> dict[str, str]:
    handlers = {
        "context": _context,
        "select-release": _select_release,
        "select-artifact": _select_artifact,
        "verify-artifact": _verify_artifact,
        "bind-unsigned": _bind_unsigned,
        "bind-signed": _bind_signed,
        "record-upload": _record_upload,
        "publish": _publish,
    }
    return handlers[args.command](args)


def _with_failure_context(error: Exception, fields: dict[str, str]) -> str:
    details = "; ".join(f"{key}={value}" for key, value in fields.items())
    return f"{error} ({details})" if details else str(error)


def main(argv: list[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    try:
        values = _dispatch(args)
        write_outputs(args.outputs, values)
    except (ReleaseLaneError, ReleaseVerificationError, OSError) as error:
        message = _with_failure_context(error, _failure_fields(args))
        print(f"release_lane.py: {message}", file=sys.stderr)
        return 1
    print(f"release_lane.py: {args.command} verified")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
