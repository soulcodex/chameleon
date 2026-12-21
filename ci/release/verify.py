#!/usr/bin/env python3
"""Verify a local Chameleon snapshot, unsigned, or signed release bundle."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

sys.dont_write_bytecode = True


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="verify.py",
        description="Verify a local Chameleon release bundle.",
    )
    subcommands = parser.add_subparsers(dest="mode", required=True)
    snapshot = subcommands.add_parser(
        "snapshot",
        help="verify four unsigned snapshot archives and SHA256SUMS",
    )
    snapshot.add_argument("--bundle", required=True, type=Path)
    snapshot.add_argument("--version", required=True)
    snapshot.add_argument("--sha", required=True)
    unsigned = subcommands.add_parser(
        "unsigned",
        help="verify four unsigned release-layout archives and SHA256SUMS",
    )
    unsigned.add_argument("--bundle", required=True, type=Path)
    unsigned.add_argument("--tag", required=True)
    unsigned.add_argument("--sha", required=True)
    bundle = subcommands.add_parser(
        "bundle",
        help="verify a tagged release bundle with a detached checksum signature",
    )
    bundle.add_argument("--bundle", required=True, type=Path)
    bundle.add_argument("--tag", required=True)
    bundle.add_argument("--sha", required=True)
    return parser


def main(argv: list[str] | None = None) -> int:
    import release_bundle
    import release_manifest

    args = _build_parser().parse_args(argv)
    try:
        if args.mode == "snapshot":
            release_bundle.verify_snapshot_bundle(args.bundle, args.version, args.sha)
        elif args.mode == "unsigned":
            release_bundle.verify_unsigned_release_bundle(args.bundle, args.tag, args.sha)
        else:
            release_bundle.verify_signed_bundle(args.bundle, args.tag, args.sha)
    except release_manifest.ReleaseVerificationError as error:
        print(f"verify.py: {error}", file=sys.stderr)
        return 1
    except OSError as error:
        print(f"verify.py: I/O error: {error}", file=sys.stderr)
        return 1
    print(f"verified {args.mode} bundle: {args.bundle}")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
