#!/usr/bin/env python3
"""Validate captured published Chameleon source releases and retained bundle bytes."""

from __future__ import annotations

import argparse
import sys
from pathlib import Path

sys.dont_write_bytecode = True

import homebrew_release_state as release_state  # noqa: E402
from release_lane_api_records import (  # noqa: E402
    parse_assets,
    parse_ref,
    parse_repository,
    parse_source_commit,
    validate_lightweight_tag,
)
from release_lane_artifacts import (  # noqa: E402
    hash_regular_file,
    require_real_dir,
)
from release_lane_captures import (  # noqa: E402
    PAGE_SIZE,
    flatten_pages,
    read_capture_file,
)
from release_lane_records import (  # noqa: E402
    ReleaseLaneError,
    decode_json,
    expect_bool,
    expect_int,
    expect_object,
    expect_optional_string,
    expect_string,
    fail,
    validate_positive_int,
    validate_sha,
    validate_tag,
    write_outputs,
)
from release_manifest import (  # noqa: E402
    ReleaseVerificationError,
    validate_bundle_entries,
)

MAX_RELEASE_PAGES = 100
RELEASES_PER_PAGE = PAGE_SIZE
ASSET_CAPTURE = "assets.json"
COMMIT_CAPTURE = "commit.json"
RELEASE_CAPTURE = "release.json"
RELEASE_BY_TAG_CAPTURE = "release-by-tag.json"
RELEASES_CAPTURE = "releases.json"
REPOSITORY_CAPTURE = "repository.json"
TAG_REF_CAPTURE = "tag-ref.json"


def _read(captures: Path, name: str) -> bytes:
    return read_capture_file(captures / name, name)


def _parse_published_release(
    data: bytes, tag: str, source_sha: str, label: str
) -> release_state.PublishedRelease:
    obj = expect_object(decode_json(data, label), label)
    release = release_state.PublishedRelease(
        validate_positive_int(expect_int(obj, "id", label), "release ID"),
        validate_tag(expect_string(obj, "tag_name", label), f"{label} tag"),
        tag[1:],
        validate_sha(source_sha, "release source SHA"),
        expect_bool(obj, "draft", label),
        expect_bool(obj, "prerelease", label),
        expect_bool(obj, "immutable", label),
        expect_optional_string(obj, "published_at", label),
    )
    if release.tag != tag:
        fail(f"{label} tag does not match the requested release")
    release_state.validate_published_release(release)
    return release


def _parse_listed_release(value: object, label: str) -> release_state.ListedRelease:
    obj = expect_object(value, label)
    release_id = validate_positive_int(expect_int(obj, "id", label), "release ID")
    tag = expect_string(obj, "tag_name", label)
    draft = expect_bool(obj, "draft", label)
    prerelease = expect_bool(obj, "prerelease", label)
    if draft or prerelease:
        return release_state.ListedRelease(release_id, tag, draft, prerelease, False, None)
    return release_state.ListedRelease(
        release_id,
        tag,
        draft,
        prerelease,
        expect_bool(obj, "immutable", label),
        expect_optional_string(obj, "published_at", label),
    )


def _parse_listed_releases(data: bytes) -> tuple[release_state.ListedRelease, ...]:
    items = flatten_pages(
        data,
        "release list",
        max_pages=MAX_RELEASE_PAGES,
        page_size=RELEASES_PER_PAGE,
    )
    return tuple(
        _parse_listed_release(item, f"release list[{index}]") for index, item in enumerate(items)
    )


def _parse_release_snapshot(
    captures: Path, tag: str
) -> tuple[int, str, release_state.PublishedRelease, tuple[release_state.PublishedAsset, ...]]:
    repository = parse_repository(_read(captures, REPOSITORY_CAPTURE))
    tag_ref = parse_ref(_read(captures, TAG_REF_CAPTURE), f"refs/tags/{tag}")
    source_sha = validate_sha(tag_ref.sha, "release tag source SHA")
    validate_lightweight_tag(tag_ref, tag, source_sha)
    parse_source_commit(_read(captures, COMMIT_CAPTURE), source_sha)
    release = _parse_published_release(
        _read(captures, RELEASE_CAPTURE), tag, source_sha, "captured release"
    )
    by_tag = _parse_published_release(
        _read(captures, RELEASE_BY_TAG_CAPTURE), tag, source_sha, "tagged release"
    )
    if release != by_tag:
        fail("selected release identity differs between tag and ID reads")
    assets = release_state.validate_release_assets(
        parse_assets(_read(captures, ASSET_CAPTURE)), release.version
    )
    listed = _parse_listed_releases(_read(captures, RELEASES_CAPTURE))
    release_state.validate_release_currency(release, listed)
    return repository.repository_id, repository.full_name, release, assets


def load_snapshot(captures: Path, tag: str) -> release_state.ReleaseSnapshot:
    """Load and validate one captured immutable published source release snapshot."""
    validate_tag(tag)
    repository_id, repository, release, assets = _parse_release_snapshot(captures, tag)
    return release_state.ReleaseSnapshot(repository_id, repository, release, assets)


def require_destination_absent(destination: Path) -> None:
    if destination.exists() or destination.is_symlink():
        fail("release destination already exists")


def _verify_retained_bundle(bundle_dir: Path, snapshot: release_state.ReleaseSnapshot) -> None:
    require_real_dir(bundle_dir, "retained release bundle")
    expected_names = {asset.name for asset in snapshot.assets}
    validate_bundle_entries(bundle_dir, expected_names)
    for asset in snapshot.assets:
        actual = hash_regular_file(bundle_dir / asset.name)
        digest = f"sha256:{actual.sha256}"
        if actual.size != asset.size or digest != asset.digest:
            fail(f"retained release asset bytes do not match identity: {asset.name}")


def _output_values(snapshot: release_state.ReleaseSnapshot) -> dict[str, str]:
    release = snapshot.release
    return {
        "tag": release.tag,
        "version": release.version,
        "release_id": str(release.release_id),
        "source_sha": release.source_sha,
    }


def _run_snapshot(args: argparse.Namespace) -> dict[str, str]:
    validate_tag(args.tag)
    if args.destination is not None:
        require_destination_absent(args.destination)
    snapshot = load_snapshot(args.captures, args.tag)
    return _output_values(snapshot)


def _run_verify(args: argparse.Namespace) -> dict[str, str]:
    retained = load_snapshot(args.captures, args.tag)
    observed = load_snapshot(args.fresh_captures, args.tag)
    _verify_retained_bundle(args.bundle, retained)
    release_state.require_snapshot_agreement(retained, observed)
    return _output_values(retained)


def _build_parser() -> argparse.ArgumentParser:
    parser = argparse.ArgumentParser(prog="homebrew_release.py", description=__doc__)
    subcommands = parser.add_subparsers(dest="command", required=True)
    snapshot = subcommands.add_parser("snapshot", help="validate captured published release state")
    snapshot.add_argument("--captures", required=True, type=Path)
    snapshot.add_argument("--tag", required=True)
    snapshot.add_argument("--destination", default=None, type=Path)
    snapshot.add_argument("--outputs", required=True, type=Path)
    verify = subcommands.add_parser("verify", help="verify retained bytes and refreshed snapshot")
    verify.add_argument("--captures", required=True, type=Path)
    verify.add_argument("--fresh-captures", required=True, type=Path)
    verify.add_argument("--bundle", required=True, type=Path)
    verify.add_argument("--tag", required=True)
    verify.add_argument("--outputs", required=True, type=Path)
    return parser


def _dispatch(args: argparse.Namespace) -> dict[str, str]:
    if args.command == "snapshot":
        return _run_snapshot(args)
    return _run_verify(args)


def main(argv: list[str] | None = None) -> int:
    args = _build_parser().parse_args(argv)
    try:
        values = _dispatch(args)
        write_outputs(args.outputs, values)
    except (ReleaseLaneError, ReleaseVerificationError, OSError) as error:
        print(f"homebrew_release.py: {error}", file=sys.stderr)
        return 1
    print(f"homebrew_release.py: {args.command} verified")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
