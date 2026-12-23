"""Typed six-method GhClient boundary stub and release-lane state for tests."""

from __future__ import annotations

import hashlib
from dataclasses import dataclass, replace
from pathlib import Path

from release_lane_api_records import AssetRecord, RefRecord, ReleaseRecord
from release_lane_records import ReleaseLaneError
from test_lane_fixtures import RELEASE_ID, SOURCE_SHA, TAG

MAIN_REF = "refs/heads/main"
PUBLISHED_AT = "2026-12-21T00:00:00Z"
UPLOADED = "uploaded"


@dataclass(frozen=True)
class LaneState:
    main_ref: RefRecord
    tag_ref: RefRecord
    release: ReleaseRecord
    assets: tuple[AssetRecord, ...] = ()
    fail_upload: str | None = None
    next_asset_id: int = 900


@dataclass(frozen=True)
class UploadWrite:
    release_id: int
    asset_id: int
    name: str
    size: int
    sha256: str


def lane_state(
    assets: tuple[AssetRecord, ...] = (),
    *,
    fail_upload: str | None = None,
) -> LaneState:
    return LaneState(
        main_ref=RefRecord(MAIN_REF, "commit", SOURCE_SHA),
        tag_ref=RefRecord(f"refs/tags/{TAG}", "commit", SOURCE_SHA),
        release=ReleaseRecord(RELEASE_ID, TAG, True, False, None),
        assets=assets,
        fail_upload=fail_upload,
    )


def lane_assets(
    files: dict[str, bytes],
    names: list[str] | None = None,
) -> tuple[AssetRecord, ...]:
    selected = sorted(files) if names is None else names
    records: list[AssetRecord] = []
    for index, name in enumerate(selected):
        data = files[name]
        records.append(
            AssetRecord(
                800 + index,
                name,
                UPLOADED,
                len(data),
                "sha256:" + hashlib.sha256(data).hexdigest(),
            )
        )
    return tuple(records)


class StubGhClient:
    """Records typed reads and writes without routing endpoints or argv."""

    def __init__(self, state: LaneState) -> None:
        self.main_ref = state.main_ref
        self.tag_ref = state.tag_ref
        self.release = state.release
        self.assets = state.assets
        self.fail_upload = state.fail_upload
        self.next_asset_id = state.next_asset_id
        self.failure_used = False
        self.reads: list[str] = []
        self.patches: list[int] = []
        self.uploads: list[UploadWrite] = []

    def get_main_ref(self) -> RefRecord:
        self.reads.append("main")
        return self.main_ref

    def get_tag_ref(self, tag: str) -> RefRecord:
        self.reads.append(f"tag:{tag}")
        return self.tag_ref

    def get_release(self, release_id: int) -> ReleaseRecord:
        self.reads.append(f"release:{release_id}")
        return self.release

    def list_release_assets(self, release_id: int) -> tuple[AssetRecord, ...]:
        self.reads.append(f"assets:{release_id}")
        return self.assets

    def patch_release_draft(self, release_id: int) -> None:
        if release_id != self.release.release_id:
            raise ReleaseLaneError(f"unknown release: {release_id}")
        self.patches.append(release_id)
        self.release = replace(self.release, draft=False, published_at=PUBLISHED_AT)

    def upload_release_asset(self, release_id: int, asset_name: str, path: Path) -> None:
        data = path.read_bytes()
        if self.fail_upload == asset_name and not self.failure_used:
            self.failure_used = True
            raise ReleaseLaneError(f"simulated upload failure: {asset_name}")
        asset_id = self.next_asset_id
        self.next_asset_id += 1
        digest = hashlib.sha256(data).hexdigest()
        self.assets = (
            *self.assets,
            AssetRecord(asset_id, asset_name, UPLOADED, len(data), "sha256:" + digest),
        )
        self.uploads.append(UploadWrite(release_id, asset_id, asset_name, len(data), digest))

    def snapshot(self) -> LaneState:
        return LaneState(
            main_ref=self.main_ref,
            tag_ref=self.tag_ref,
            release=self.release,
            assets=self.assets,
            next_asset_id=self.next_asset_id,
        )
