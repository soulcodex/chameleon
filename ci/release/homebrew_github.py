"""Concrete read-only GitHub source release adapter for Homebrew acquisition."""

from __future__ import annotations

from pathlib import Path

from github_cli import NativeGhTransport
from homebrew_release_state import (
    ListedRelease,
    PublishedAsset,
    PublishedRelease,
    ReleaseSnapshot,
    validate_published_release,
    validate_release_assets,
    validate_release_currency,
)
from release_lane_api_records import (
    AssetRecord,
    RefRecord,
    RepositoryRecord,
    parse_assets,
    parse_ref,
    parse_repository,
    validate_lightweight_tag,
)
from release_lane_records import (
    EXPECTED_REPOSITORY,
    decode_json,
    expect_array,
    expect_bool,
    expect_int,
    expect_object,
    expect_optional_string,
    expect_string,
    fail,
    validate_digest,
    validate_positive_int,
    validate_safe_name,
    validate_sha,
    validate_tag,
)

ASSETS_PAGE_SIZE = 100
RELEASES_PER_PAGE = 100
MAX_RELEASE_PAGES = 100


def _parse_release_payload(
    data: bytes,
    source_sha: str,
    *,
    expected_tag: str | None = None,
    expected_release_id: int | None = None,
) -> PublishedRelease:
    obj = expect_object(decode_json(data, "release"), "release")
    release_id = validate_positive_int(expect_int(obj, "id", "release"), "release ID")
    if expected_release_id is not None and release_id != expected_release_id:
        fail(f"GitHub release ID does not match the requested release: {release_id}")
    tag = validate_tag(expect_string(obj, "tag_name", "release"))
    if expected_tag is not None and tag != expected_tag:
        fail(f"GitHub release tag does not match the requested tag: {tag}")
    release = PublishedRelease(
        release_id,
        tag,
        tag[1:],
        validate_sha(source_sha, "release source SHA"),
        expect_bool(obj, "draft", "release"),
        expect_bool(obj, "prerelease", "release"),
        expect_bool(obj, "immutable", "release"),
        expect_optional_string(obj, "published_at", "release"),
    )
    validate_published_release(release)
    return release


def _parse_source_commit(data: bytes, expected_sha: str) -> str:
    obj = expect_object(decode_json(data, "source commit"), "source commit")
    sha = validate_sha(expect_string(obj, "sha", "source commit"), "source commit SHA")
    if sha != expected_sha:
        fail("source commit does not match the release tag commit")
    return sha


def _parse_release_list_page(data: bytes) -> tuple[ListedRelease, ...]:
    items = expect_array(decode_json(data, "release list"), "release list")
    if len(items) > RELEASES_PER_PAGE:
        fail("GitHub release list exceeds the per-page bound")
    entries: list[ListedRelease] = []
    for index, item in enumerate(items):
        label = f"release list[{index}]"
        obj = expect_object(item, label)
        release_id = validate_positive_int(expect_int(obj, "id", label), "release ID")
        tag = expect_string(obj, "tag_name", label)
        draft = expect_bool(obj, "draft", label)
        prerelease = expect_bool(obj, "prerelease", label)
        if draft or prerelease:
            entries.append(ListedRelease(release_id, tag, draft, prerelease, False, None))
            continue
        entries.append(
            ListedRelease(
                release_id,
                tag,
                draft,
                prerelease,
                expect_bool(obj, "immutable", label),
                expect_optional_string(obj, "published_at", label),
            )
        )
    return tuple(entries)


class SourceReleaseClient:
    """Fixed read-only source-release client used as the acquisition source."""

    def __init__(self) -> None:
        self._gh = NativeGhTransport.from_environment(auth_variable="GITHUB_TOKEN")

    def _repository(self) -> RepositoryRecord:
        endpoint = f"repos/{EXPECTED_REPOSITORY}"
        return parse_repository(self._gh.read_json("GET", endpoint))

    def _release_by_tag(self, tag: str, source_sha: str) -> PublishedRelease:
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/tags/{tag}"
        return _parse_release_payload(
            self._gh.read_json("GET", endpoint),
            source_sha,
            expected_tag=tag,
        )

    def _release_by_id(self, release_id: int, source_sha: str) -> PublishedRelease:
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}"
        return _parse_release_payload(
            self._gh.read_json("GET", endpoint),
            source_sha,
            expected_release_id=release_id,
        )

    def _source_commit(self, source_sha: str) -> str:
        endpoint = f"repos/{EXPECTED_REPOSITORY}/commits/{source_sha}"
        return _parse_source_commit(self._gh.read_json("GET", endpoint), source_sha)

    def _tag_ref(self, tag: str) -> RefRecord:
        endpoint = f"repos/{EXPECTED_REPOSITORY}/git/ref/tags/{tag}"
        return parse_ref(self._gh.read_json("GET", endpoint), f"refs/tags/{tag}")

    def _tag_source_sha(self, tag: str) -> str:
        tag_ref = self._tag_ref(tag)
        source_sha = validate_sha(tag_ref.sha, "release tag source SHA")
        validate_lightweight_tag(tag_ref, tag, source_sha)
        return source_sha

    def _release_assets(self, release_id: int) -> tuple[AssetRecord, ...]:
        endpoint = (
            f"repos/{EXPECTED_REPOSITORY}/releases/{release_id}/assets"
            f"?per_page={ASSETS_PAGE_SIZE}&page=1"
        )
        return parse_assets(self._gh.read_json("GET", endpoint))

    def _listed_releases(self) -> tuple[ListedRelease, ...]:
        entries: list[ListedRelease] = []
        for page_number in range(1, MAX_RELEASE_PAGES + 1):
            endpoint = (
                f"repos/{EXPECTED_REPOSITORY}/releases"
                f"?per_page={RELEASES_PER_PAGE}&page={page_number}"
            )
            page = _parse_release_list_page(self._gh.read_json("GET", endpoint))
            entries.extend(page)
            if len(page) < RELEASES_PER_PAGE:
                return tuple(entries)
        fail("GitHub release list exceeds the bounded pagination")
        return ()

    def read_snapshot(self, tag: str) -> ReleaseSnapshot:
        """Read and validate one complete published stable source release snapshot."""
        validate_tag(tag)
        repository = self._repository()
        source_sha = self._tag_source_sha(tag)
        self._source_commit(source_sha)
        release = self._release_by_tag(tag, source_sha)
        by_id = self._release_by_id(release.release_id, source_sha)
        if release != by_id:
            fail("selected release identity differs between tag and ID reads")
        assets = validate_release_assets(self._release_assets(release.release_id), release.version)
        validate_release_currency(release, self._listed_releases())
        return ReleaseSnapshot(
            repository.repository_id,
            repository.full_name,
            release,
            assets,
        )

    def download_asset(self, asset: PublishedAsset, destination: Path) -> None:
        """Download one validated release asset through its fixed ID endpoint."""
        validate_positive_int(asset.asset_id, "release asset ID")
        validate_safe_name(asset.name, "release asset name")
        validate_positive_int(asset.size, "release asset size")
        validate_digest(asset.digest, "release asset digest")
        endpoint = f"repos/{EXPECTED_REPOSITORY}/releases/assets/{asset.asset_id}"
        self._gh.download_binary(endpoint, destination, max_bytes=asset.size)
