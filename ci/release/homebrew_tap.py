#!/usr/bin/env python3
"""Render one Chameleon Homebrew formula from one verified signed bundle."""

from __future__ import annotations

import argparse
import os
import stat
import sys
import tempfile
from pathlib import Path
from typing import NoReturn

sys.dont_write_bytecode = True

import homebrew_formula  # noqa: E402
import release_bundle  # noqa: E402
import release_gpg  # noqa: E402
from release_manifest import (  # noqa: E402
    ReleaseVerificationError,
    fail,
    resolve_release_version,
    validate_commit_sha,
)

FORMULA_PARENT_NAME = "Formula"
FORMULA_NAME = "chameleon.rb"
FORMULA_RELATIVE = f"{FORMULA_PARENT_NAME}/{FORMULA_NAME}"
TEMPLATE_PATH = Path(__file__).with_name("homebrew_formula.rb.tmpl")
FORMULA_MODE = 0o644
FORMULA_PARENT_MODE = 0o755
TEMP_PREFIX = f".{FORMULA_NAME}."
UNCHANGED_ACTION = "unchanged"


class _TapArgumentParser(argparse.ArgumentParser):
    def error(self, message: str) -> NoReturn:
        self.print_usage(sys.stderr)
        fail(f"argument error: {message}")


def _build_parser() -> argparse.ArgumentParser:
    parser = _TapArgumentParser(
        prog="homebrew_tap.py",
        description=__doc__,
    )
    parser.add_argument(
        "--bundle", required=True, type=Path, help="verified signed release bundle directory"
    )
    parser.add_argument("--tag", required=True, help="canonical release tag vMAJOR.MINOR.PATCH")
    parser.add_argument("--sha", required=True, help="full lowercase release source commit ID")
    parser.add_argument(
        "--gpg-captures",
        required=True,
        type=Path,
        help="directory containing captured native GnuPG verification evidence",
    )
    parser.add_argument(
        "--tap-root", required=True, type=Path, help="caller-owned local tap directory"
    )
    parser.add_argument("--outputs", required=True, type=Path, help="validated scalar output file")
    return parser


def _lstat(path: Path) -> os.stat_result | None:
    try:
        return path.lstat()
    except FileNotFoundError:
        return None


def _require_tap_root(tap_root: Path) -> None:
    info = _lstat(tap_root)
    if info is None:
        fail("tap root must already exist as a real directory")
    if stat.S_ISLNK(info.st_mode) or not stat.S_ISDIR(info.st_mode):
        fail("tap root must be a real directory, not a symlink or file")


def _formula_parent(tap_root: Path) -> Path:
    _require_tap_root(tap_root)
    parent = tap_root / FORMULA_PARENT_NAME
    info = _lstat(parent)
    if info is not None and (stat.S_ISLNK(info.st_mode) or not stat.S_ISDIR(info.st_mode)):
        fail(f"{FORMULA_PARENT_NAME} parent must be a real directory, not a symlink or file")
    return parent


def _read_existing_formula(parent: Path) -> bytes | None:
    path = parent / FORMULA_NAME
    info = _lstat(path)
    if info is None:
        return None
    if stat.S_ISLNK(info.st_mode) or not stat.S_ISREG(info.st_mode):
        fail(f"{FORMULA_RELATIVE} must be a regular file, not a symlink or non-regular entry")
    return path.read_bytes()


def _read_template() -> str:
    try:
        return TEMPLATE_PATH.read_text(encoding="utf-8")
    except (OSError, UnicodeDecodeError) as error:
        fail(f"cannot read canonical formula template: {error}")


def _write_formula(parent: Path, content: bytes) -> None:
    if _lstat(parent) is None:
        parent.mkdir(mode=FORMULA_PARENT_MODE)
    path = parent / FORMULA_NAME
    descriptor, temporary_name = tempfile.mkstemp(prefix=TEMP_PREFIX, dir=parent)
    temporary = Path(temporary_name)
    try:
        with os.fdopen(descriptor, "wb") as handle:
            handle.write(content)
        os.chmod(temporary, FORMULA_MODE)
        os.replace(temporary, path)
    finally:
        temporary.unlink(missing_ok=True)


def _write_outputs(path: Path, values: tuple[tuple[str, str], ...]) -> None:
    lines: list[str] = []
    for key, value in values:
        if any(character in value for character in ("\n", "\r", "\0")):
            fail(f"output {key} must be a single-line scalar")
        lines.append(f"{key}={value}\n")
    with path.open("a", encoding="utf-8") as handle:
        handle.write("".join(lines))


def _run(args: argparse.Namespace) -> int:
    validate_commit_sha(args.sha)
    gpg_captures = release_gpg.captures_from_directory(args.gpg_captures)
    manifest = release_bundle.verify_signed_family(args.bundle, args.tag, gpg_captures)
    version = resolve_release_version(args.tag)
    template = _read_template()
    parent = _formula_parent(args.tap_root)
    existing = _read_existing_formula(parent)
    action, content = homebrew_formula.decide_formula_action(template, existing, args.tag, manifest)
    if action != UNCHANGED_ACTION:
        _write_formula(parent, content)
    _write_outputs(
        args.outputs,
        (
            ("action", action),
            ("version", version),
            ("tag", args.tag),
            ("source_sha", args.sha),
            ("formula", FORMULA_RELATIVE),
        ),
    )
    print(f"{action} {FORMULA_RELATIVE} {version}")
    return 0


def main(argv: list[str] | None = None) -> int:
    try:
        args = _build_parser().parse_args(argv)
        return _run(args)
    except ReleaseVerificationError as error:
        print(f"homebrew_tap.py: {error}", file=sys.stderr)
    except OSError as error:
        print(f"homebrew_tap.py: required file failed: {error}", file=sys.stderr)
    return 1


if __name__ == "__main__":
    raise SystemExit(main())
