#!/usr/bin/env python3
"""Verify a local Chameleon snapshot, unsigned, or signed release bundle."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

sys.dont_write_bytecode = True


def _add_identity_options(parser: argparse.ArgumentParser, *, tag: bool) -> None:
    parser.add_argument("--bundle", required=True, type=Path)
    if tag:
        parser.add_argument("--tag", required=True)
    else:
        parser.add_argument("--version", required=True)
    parser.add_argument("--sha", required=True)
    parser.add_argument("--goroot", required=True, type=Path)
    output = parser.add_mutually_exclusive_group(required=True)
    output.add_argument("--build-info-dir", type=Path)
    output.add_argument("--extract-binaries", type=Path)


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="verify.py",
        description="Verify a local Chameleon release bundle from captured evidence.",
    )
    subcommands = parser.add_subparsers(dest="mode", required=True)
    snapshot = subcommands.add_parser(
        "snapshot",
        help="verify four unsigned snapshot archives and SHA256SUMS",
    )
    _add_identity_options(snapshot, tag=False)
    unsigned = subcommands.add_parser(
        "unsigned",
        help="verify four unsigned release-layout archives and SHA256SUMS",
    )
    _add_identity_options(unsigned, tag=True)
    bundle = subcommands.add_parser(
        "bundle",
        help="verify a tagged release bundle with captured detached-signature evidence",
    )
    _add_identity_options(bundle, tag=True)
    bundle.add_argument("--gpg-captures", required=True, type=Path)
    return parser


def _verify(args: argparse.Namespace) -> None:
    import release_bundle
    import release_gpg
    import release_manifest

    signed = args.mode == "bundle"
    release_manifest.validate_commit_sha(args.sha)
    if args.mode == "snapshot":
        version = release_manifest.resolve_snapshot_version(args.version, args.sha)
    else:
        version = release_manifest.resolve_release_version(args.tag)
    gpg_captures = release_gpg.captures_from_directory(args.gpg_captures) if signed else None
    bundle_input = release_bundle.BundleInput(
        args.bundle, version, signed, args.goroot, gpg_captures
    )
    if args.extract_binaries is not None:
        release_bundle.extract_binaries(bundle_input, args.extract_binaries)
        return
    release_bundle.verify_bundle(bundle_input, args.sha, args.build_info_dir)


def main(argv: list[str] | None = None) -> int:
    import release_manifest

    args = _build_parser().parse_args(argv)
    try:
        _verify(args)
    except release_manifest.ReleaseVerificationError as error:
        print(f"verify.py: {error}", file=sys.stderr)
        return 1
    except OSError as error:
        print(f"verify.py: I/O error: {error}", file=sys.stderr)
        return 1
    if args.extract_binaries is not None:
        print(f"extracted {args.mode} release binaries: {args.extract_binaries}")
    else:
        print(f"verified {args.mode} bundle: {args.bundle}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
