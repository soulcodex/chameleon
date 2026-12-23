"""Typed specs and expected values for Homebrew pull request capture tests."""

from __future__ import annotations

import hashlib
from dataclasses import dataclass, field
from pathlib import Path

import homebrew_pr as policy
import homebrew_pr_records as rec
from homebrew_release_state import PublishedAsset, PublishedRelease, ReleaseSnapshot
from release_lane_records import EXPECTED_REPOSITORY, EXPECTED_REPOSITORY_ID

TAG = "v0.1.0"
SOURCE_SHA, OTHER_SHA = "1" * 40, "2" * 40
RUN = "https://github.com/soulcodex/chameleon/actions/runs/101"
RUN2 = "https://github.com/soulcodex/chameleon/actions/runs/202"
PUBLISHED_AT = "2026-12-21T00:00:00Z"
CANDIDATE_MODE = 0o644
MAIN_EMPTY, MAIN_OLD, MAIN_ADV = "10" * 20, "11" * 20, "12" * 20
BRANCH_HEAD, CREATED_HEAD = "13" * 20, "14" * 20
MERGED, MERGED_ADV, PARENT = "15" * 20, "16" * 20, "17" * 20
BOT = (rec.EXPECTED_BOT_ID, rec.EXPECTED_BOT_LOGIN, rec.EXPECTED_BOT_TYPE)
BRANCH = policy.branch_name(TAG)
TITLE = policy.pr_title(TAG)


def payloads(version: str) -> dict[str, bytes]:
    archives = [
        f"chameleon_{version}_{os_name}_{arch}.tar.gz"
        for os_name in ("darwin", "linux")
        for arch in ("amd64", "arm64")
    ]
    names = tuple(sorted(("SHA256SUMS", "SHA256SUMS.sig", *archives)))
    return {name: b"\x00\xff" + name.encode("ascii") + b"\x80\n" for name in names}


def snapshot() -> ReleaseSnapshot:
    data = payloads(TAG[1:])
    assets = tuple(
        PublishedAsset(
            1001 + index,
            name,
            len(content),
            "sha256:" + hashlib.sha256(content).hexdigest(),
        )
        for index, (name, content) in enumerate(sorted(data.items()))
    )
    release = PublishedRelease(77, TAG, TAG[1:], SOURCE_SHA, False, False, True, PUBLISHED_AT)
    return ReleaseSnapshot(EXPECTED_REPOSITORY_ID, EXPECTED_REPOSITORY, release, assets)


SNAP = snapshot()
TEMPLATE = Path(__file__).with_name("homebrew_formula.rb.tmpl").read_text(encoding="utf-8")
NEW_FORMULA = policy.expected_candidate_formula(TEMPLATE, SNAP)
OLD_FORMULA = NEW_FORMULA.replace(b"0.1.0", b"0.0.9")


def blob_sha(data: bytes) -> str:
    header = b"blob " + str(len(data)).encode() + b"\0"
    return hashlib.sha1(header + data, usedforsecurity=False).hexdigest()


@dataclass(frozen=True)
class PullSpec:
    number: int = 1
    state: str = "open"
    merged: bool = False
    head_sha: str = CREATED_HEAD
    run_url: str = RUN
    title: str = TITLE
    body: str | None = None
    user: tuple[int, str, str] = BOT
    head_ref: str = BRANCH
    base_ref: str = "main"
    head_repo: str = rec.TAP_REPOSITORY
    base_repo: str = rec.TAP_REPOSITORY
    draft: bool = False
    merge_commit_sha: str | None = None


def pr_payload(spec: PullSpec | None = None) -> dict[str, object]:
    selected = PullSpec() if spec is None else spec
    body = (
        policy.audit_body(TAG, SOURCE_SHA, selected.run_url)
        if selected.body is None
        else selected.body
    )
    return {
        "number": selected.number,
        "state": selected.state,
        "merged": selected.merged,
        "draft": selected.draft,
        "title": selected.title,
        "body": body,
        "user": {"id": selected.user[0], "login": selected.user[1], "type": selected.user[2]},
        "head": {
            "ref": selected.head_ref,
            "sha": selected.head_sha,
            "repo": {"full_name": selected.head_repo},
        },
        "base": {
            "ref": selected.base_ref,
            "sha": MAIN_EMPTY,
            "repo": {"full_name": selected.base_repo},
        },
        "merge_commit_sha": selected.merge_commit_sha,
    }


@dataclass(frozen=True)
class HeadSpec:
    head_sha: str
    parent_sha: str = MAIN_OLD
    candidate: bytes = NEW_FORMULA
    base_present: bool = False
    run_url: str = RUN
    commit_message: str | None = None
    commit_files: list[dict[str, object]] | None = None
    formula_bytes: bytes | None = None
    compare_status: str = "ahead"
    parents: list[str] | None = None


@dataclass(frozen=True)
class BranchSpec:
    main_sha: str = MAIN_OLD
    main_formula: bytes | None = OLD_FORMULA
    head: HeadSpec = field(default_factory=lambda: HeadSpec(BRANCH_HEAD, base_present=True))
    branch_ref_sha: str | None = BRANCH_HEAD


@dataclass(frozen=True)
class AdmitSpec:
    main_sha: str = MAIN_EMPTY
    main_formula: bytes | None = None
    head: HeadSpec = field(default_factory=lambda: HeadSpec(CREATED_HEAD))
    branch_ref_sha: str | None = CREATED_HEAD
    pr_number: int = 1
    pr: PullSpec | None = None
    pr_payload: dict[str, object] | None = None
    pr_files: list[dict[str, object]] | None = None
    merge_formula: bytes | None = None


@dataclass(frozen=True)
class ReadbackSpec:
    head_sha: str = CREATED_HEAD
    merge_sha: str = MERGED
    main_sha: str = MERGED
    main_formula: bytes = NEW_FORMULA
    merge_formula: bytes = NEW_FORMULA
    run_url: str = RUN
    pr_number: int = 1
    pr_payload: dict[str, object] | None = None


@dataclass(frozen=True)
class RunOptions:
    mode: str
    captures: Path
    tag: str = TAG
    sha: str = SOURCE_SHA
    app_slug: str = rec.EXPECTED_APP_SLUG
    snapshot_captures: Path | None = None
    candidate_tap: Path | None = None
    tap_main: Path | None = None
    pr_number: int | None = None
    expected_head: str | None = None
    merge_sha: str | None = None
    run_url: str | None = None
