"""Captured Homebrew published-release fixtures."""

from __future__ import annotations

import hashlib
import json
from pathlib import Path

TAG = "v0.1.0"
VERSION = "0.1.0"
RELEASE_ID = 77
REPOSITORY = "soulcodex/chameleon"
REPOSITORY_ID = 1169489663
SOURCE_SHA = "1" * 40
OTHER_SHA = "2" * 40
PUBLISHED_AT = "2026-12-21T00:00:00Z"
ASSET_NAMES = sorted(
    (
        "SHA256SUMS",
        "SHA256SUMS.sig",
        "chameleon_0.1.0_darwin_amd64.tar.gz",
        "chameleon_0.1.0_darwin_arm64.tar.gz",
        "chameleon_0.1.0_linux_amd64.tar.gz",
        "chameleon_0.1.0_linux_arm64.tar.gz",
    )
)


def asset_payloads() -> dict[str, bytes]:
    return {name: b"\x00\xff" + name.encode("ascii") + b"\x80\n" for name in ASSET_NAMES}


def asset_records(payloads: dict[str, bytes] | None = None) -> list[dict[str, object]]:
    data = asset_payloads() if payloads is None else payloads
    return [
        {
            "id": 1001 + index,
            "name": name,
            "state": "uploaded",
            "size": len(data[name]),
            "digest": "sha256:" + hashlib.sha256(data[name]).hexdigest(),
        }
        for index, name in enumerate(ASSET_NAMES)
    ]


def _payload(overrides: dict[str, object]) -> dict[str, object]:
    payload: dict[str, object] = {
        "id": RELEASE_ID,
        "tag_name": TAG,
        "draft": False,
        "prerelease": False,
        "immutable": True,
        "published_at": PUBLISHED_AT,
    }
    if "release_id" in overrides:
        payload["id"] = overrides.pop("release_id")
    if "tag" in overrides:
        payload["tag_name"] = overrides.pop("tag")
    payload.update(overrides)
    return payload


def release_payload(**overrides: object) -> dict[str, object]:
    return _payload(dict(overrides))


def listed_payload(**overrides: object) -> dict[str, object]:
    return _payload(dict(overrides))


def snapshot_documents(**overrides: object) -> dict[str, object]:
    tag = str(overrides.pop("tag", TAG))
    source_sha = str(overrides.pop("source_sha", SOURCE_SHA))
    selected = overrides.pop("release", release_payload())
    tagged = overrides.pop("by_tag", selected)
    assets = overrides.pop("assets", asset_records())
    releases = overrides.pop("releases", [listed_payload()])
    repository = overrides.pop("repository", {"id": REPOSITORY_ID, "full_name": REPOSITORY})
    tag_ref = overrides.pop(
        "tag_ref",
        {"ref": f"refs/tags/{tag}", "object": {"type": "commit", "sha": source_sha}},
    )
    commit = overrides.pop("commit", {"sha": source_sha, "commit": {"message": "fixture release"}})
    if overrides:
        raise TypeError(f"unexpected capture overrides: {sorted(overrides)}")
    return {
        "repository.json": repository,
        "tag-ref.json": tag_ref,
        "commit.json": commit,
        "release-by-tag.json": tagged,
        "release.json": selected,
        "assets.json": assets,
        "releases.json": releases,
    }


def write_capture_directory(directory: Path, documents: dict[str, object]) -> None:
    directory.mkdir(parents=True, exist_ok=True)
    for name, payload in documents.items():
        (directory / name).write_text(json.dumps(payload) + "\n", encoding="utf-8")


def write_bundle(bundle: Path, payloads: dict[str, bytes] | None = None) -> None:
    data = asset_payloads() if payloads is None else payloads
    bundle.mkdir(parents=True)
    for name, content in data.items():
        (bundle / name).write_bytes(content)


def tree_snapshot(root: Path) -> dict[str, tuple[bytes, int]]:
    return {
        path.relative_to(root).as_posix(): (path.read_bytes(), path.stat().st_mode & 0o777)
        for path in sorted(root.rglob("*"))
        if path.is_file()
    }
