#!/usr/bin/env python3
"""Classify a pull request from checked-out trusted-base policy source."""

from __future__ import annotations

import argparse
import os
import sys
from collections.abc import Sequence
from pathlib import Path

sys.dont_write_bytecode = True

from release_policy_classify import classify_policy  # noqa: E402
from release_policy_event import parse_event  # noqa: E402
from release_policy_github import GitHubAPI  # noqa: E402
from release_policy_types import ReleasePolicyError  # noqa: E402


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(
        prog="release_policy.py",
        description="Classify a trusted-base release metadata pull request.",
    )
    parser.add_argument("--event", required=True, type=Path)
    parser.add_argument("--event-name", required=True)
    parser.add_argument("--repository", required=True)
    parser.add_argument("--output", required=True, type=Path)
    return parser


def _write_output(path: Path, metadata_only: bool, head_sha: str) -> None:
    value = "true" if metadata_only else "false"
    try:
        with path.open("a", encoding="utf-8") as handle:
            handle.write(f"metadata_only={value}\nhead_sha={head_sha}\n")
    except OSError:
        raise ReleasePolicyError("cannot write policy output") from None


def _run(arguments: argparse.Namespace, api: GitHubAPI) -> int:
    try:
        event_bytes = arguments.event.read_bytes()
    except OSError:
        print("release_policy: cannot read event payload", file=sys.stderr)
        return 1
    try:
        event = parse_event(event_bytes)
        decision = classify_policy(event, arguments.event_name, arguments.repository, api)
        _write_output(arguments.output, decision.metadata_only, decision.head_sha)
    except ReleasePolicyError as error:
        print(f"release_policy: {error}", file=sys.stderr)
        return 1
    metadata = "true" if decision.metadata_only else "false"
    print(f"metadata_only={metadata} head_sha={decision.head_sha}")
    return 0


def run_cli(argv: Sequence[str], api: GitHubAPI) -> int:
    arguments = _build_parser().parse_args(list(argv))
    return _run(arguments, api)


def main(argv: Sequence[str] | None = None) -> int:
    arguments = _build_parser().parse_args(None if argv is None else list(argv))
    token = os.environ.get("GITHUB_TOKEN", "")
    if not token:
        print("release_policy: GITHUB_TOKEN is required", file=sys.stderr)
        return 1
    try:
        api = GitHubAPI(token)
    except ReleasePolicyError as error:
        print(f"release_policy: {error}", file=sys.stderr)
        return 1
    return _run(arguments, api)


if __name__ == "__main__":
    raise SystemExit(main())
