"""Captured publication-state payload fixtures for release-lane tests."""

from __future__ import annotations

import hashlib
import json
from pathlib import Path
from typing import cast

from test_lane_fixtures import (
    RELEASE_ID,
    REPOSITORY,
    REPOSITORY_ID,
    SIGNED_FILES,
    SOURCE_SHA,
    TAG,
)


def repository_capture_payload(
    *,
    repository_id: int = REPOSITORY_ID,
    full_name: str = REPOSITORY,
) -> dict[str, object]:
    return {"id": repository_id, "full_name": full_name}


def ref_capture_payload(
    ref: str, *, sha: str = SOURCE_SHA, object_type: str = "commit"
) -> dict[str, object]:
    return {"ref": ref, "object": {"type": object_type, "sha": sha}}


def commit_capture_payload(*, sha: str = SOURCE_SHA) -> dict[str, object]:
    return {"sha": sha, "commit": {"message": "fixture commit"}}


def release_capture_payload(
    *,
    release_id: int = RELEASE_ID,
    tag: str = TAG,
    draft: bool = True,
    prerelease: bool = False,
    published_at: str | None = None,
) -> dict[str, object]:
    return {
        "id": release_id,
        "tag_name": tag,
        "draft": draft,
        "prerelease": prerelease,
        "published_at": published_at,
    }


def asset_capture_payload(name: str, *, asset_id: int, **overrides: object) -> dict[str, object]:
    if "content" in overrides:
        raw_content = overrides.pop("content")
    else:
        raw_content = SIGNED_FILES.get(name)
    if not isinstance(raw_content, bytes):
        raise TypeError("asset content must be bytes")
    state = overrides.pop("state", "uploaded")
    raw_size = overrides.pop("size", len(raw_content))
    if not isinstance(raw_size, int) or isinstance(raw_size, bool):
        raise TypeError("asset size must be an integer")
    raw_digest = overrides.pop("digest", "__default__")
    if overrides:
        raise TypeError(f"unexpected asset overrides: {sorted(overrides)}")
    if raw_digest == "__default__":
        digest: object = "sha256:" + hashlib.sha256(raw_content).hexdigest()
    else:
        digest = raw_digest
    if not isinstance(state, str):
        raise TypeError("asset state must be a string")
    return {
        "id": asset_id,
        "name": name,
        "state": state,
        "size": raw_size,
        "digest": digest,
    }


def lane_asset_payloads(
    files: dict[str, bytes] = SIGNED_FILES,
    names: list[str] | None = None,
) -> list[dict[str, object]]:
    selected = sorted(files) if names is None else names
    return [
        asset_capture_payload(name, asset_id=800 + index, content=files[name])
        for index, name in enumerate(selected)
    ]


def write_json(path: Path, payload: object) -> None:
    path.write_text(json.dumps(payload) + "\n", encoding="utf-8")


def write_retained_release_captures(
    directory: Path,
    overrides: dict[str, dict[str, object]] | None = None,
) -> None:
    documents = {
        "repository.json": repository_capture_payload(),
        "tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}"),
        "commit.json": commit_capture_payload(),
        "release.json": release_capture_payload(),
    }
    if overrides:
        documents.update(overrides)
    directory.mkdir(parents=True, exist_ok=True)
    for name, payload in documents.items():
        write_json(directory / name, payload)


def write_publish_captures(directory: Path, **options: object) -> None:
    assets = options.pop("assets", None)
    raw_draft = options.pop("draft", True)
    if not isinstance(raw_draft, bool):
        raise TypeError("draft must be a boolean")
    published_at = options.pop("published_at", None)
    if published_at is not None and not isinstance(published_at, str):
        raise TypeError("published_at must be a string or null")
    overrides = options.pop("overrides", None)
    if overrides is not None and not isinstance(overrides, dict):
        raise TypeError("overrides must be a dict")
    if options:
        raise TypeError(f"unexpected publish capture options: {sorted(options)}")
    selected_assets = lane_asset_payloads() if assets is None else assets
    if not isinstance(selected_assets, list):
        raise TypeError("assets must be a list")
    documents: dict[str, object] = {
        "repository.json": repository_capture_payload(),
        "main-ref.json": ref_capture_payload("refs/heads/main"),
        "tag-ref.json": ref_capture_payload(f"refs/tags/{TAG}"),
        "commit.json": commit_capture_payload(),
        "release.json": release_capture_payload(draft=raw_draft, published_at=published_at),
        "assets.json": selected_assets,
    }
    if overrides is not None:
        raw_overrides = cast("dict[object, object]", overrides)
        for key, value in raw_overrides.items():
            if not isinstance(key, str):
                raise TypeError("override keys must be strings")
            documents[key] = value
    directory.mkdir(parents=True, exist_ok=True)
    for name, payload in documents.items():
        write_json(directory / name, payload)
