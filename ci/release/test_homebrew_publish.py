"""Public publish use-case tests with real retained files and typed tap ports."""

from __future__ import annotations

import hashlib
import shutil
import stat
import tempfile
import unittest
from dataclasses import dataclass, replace
from pathlib import Path

import homebrew_pr as policy
import homebrew_pr_records as rec
import homebrew_release_state as state
from homebrew_publish import PublishFailure, PublishRequest, publish_homebrew_pr
from release_lane_api_records import RefRecord as R
from release_lane_records import EXPECTED_REPOSITORY, EXPECTED_REPOSITORY_ID

TAG = "v0.1.0"
SOURCE_SHA, OTHER_SHA = "1" * 40, "2" * 40
RUN = "https://github.com/soulcodex/chameleon/actions/runs/101"
RUN2 = "https://github.com/soulcodex/chameleon/actions/runs/202"
PUBLISHED_AT = "2026-12-21T00:00:00Z"
CANDIDATE_MODE = 0o644
TEMPLATE = Path(__file__).with_name("homebrew_formula.rb.tmpl").read_text(encoding="utf-8")
BOT = (rec.EXPECTED_BOT_ID, rec.EXPECTED_BOT_LOGIN, rec.EXPECTED_BOT_TYPE)
PR_REPO = (rec.TAP_REPOSITORY, rec.TAP_DEFAULT_BRANCH, rec.TAP_REPOSITORY, None)


def _payloads(v: str) -> dict[str, bytes]:
    archives = [
        f"chameleon_{v}_{o}_{a}.tar.gz" for o in ("darwin", "linux") for a in ("amd64", "arm64")
    ]
    names = ("SHA256SUMS", "SHA256SUMS.sig", *archives)
    return {n: b"\x00\xff" + n.encode("ascii") + b"\x80\n" for n in names}


def _snapshot() -> state.ReleaseSnapshot:
    assets = tuple(
        state.PublishedAsset(1001 + i, n, len(d), "sha256:" + hashlib.sha256(d).hexdigest())
        for i, (n, d) in enumerate(sorted(_payloads(TAG[1:]).items()))
    )
    release = state.PublishedRelease(77, TAG, TAG[1:], SOURCE_SHA, False, False, True, PUBLISHED_AT)
    return state.ReleaseSnapshot(EXPECTED_REPOSITORY_ID, EXPECTED_REPOSITORY, release, assets)


SNAP = _snapshot()
NEW_FORMULA = policy.expected_candidate_formula(TEMPLATE, SNAP)
OLD_FORMULA = NEW_FORMULA.replace(b"0.1.0", b"0.0.9")
BRANCH, BODY = policy.branch_name(TAG), policy.audit_body(TAG, SOURCE_SHA, RUN)
TITLE, COMMIT = policy.pr_title(TAG), policy.commit_message(TAG, SOURCE_SHA, RUN)

MAIN_EMPTY, MAIN_OLD, MAIN_ADV, BRANCH_HEAD = "10" * 20, "11" * 20, "12" * 20, "13" * 20
CREATED_HEAD, MERGED, MERGED_ADV, TREE_EMPTY = "14" * 20, "15" * 20, "16" * 20, "20" * 20
TREE_OLD, TREE_ADV, TREE_CAND, TREE_MERGED_ADV = "21" * 20, "22" * 20, "23" * 20, "24" * 20
OLD_BLOB, NEW_BLOB, README_BLOB, VALADO_NEW_BLOB = "30" * 20, "31" * 20, "32" * 20, "33" * 20
VALADO_BLOB, DIR_SHA = "34" * 20, "40" * 20

M, B = "refs/heads/main", f"refs/heads/{BRANCH}"
EMPTY_REF, OLD_REF = R(M, "commit", MAIN_EMPTY), R(M, "commit", MAIN_OLD)
ADV_REF, MERGED_REF = R(M, "commit", MAIN_ADV), R(M, "commit", MERGED)
MERGED_ADV_REF = R(M, "commit", MERGED_ADV)
CREATED_REF, BRANCH_REF = R(B, "commit", CREATED_HEAD), R(B, "commit", BRANCH_HEAD)


def _request(root: Path, run_url: str = RUN) -> PublishRequest:
    bundle = root / "release" / "bundle"
    bundle.mkdir(parents=True)
    for name, data in _payloads(SNAP.release.version).items():
        (bundle / name).write_bytes(data)
    receipt = bundle.parent / "receipt.json"
    receipt.write_bytes(state.receipt_to_bytes(SNAP))
    formula = root / "candidate" / rec.FORMULA_PATH
    formula.parent.mkdir(parents=True)
    formula.write_bytes(NEW_FORMULA)
    formula.chmod(CANDIDATE_MODE)
    return PublishRequest(receipt, root / "candidate", rec.EXPECTED_APP_SLUG, run_url)


def _files(root: Path) -> dict[str, tuple[bytes, int]]:
    return {
        p.relative_to(root).as_posix(): (p.read_bytes(), stat.S_IMODE(p.stat().st_mode))
        for p in root.rglob("*")
        if p.is_file()
    }


DIR = rec.GitTreeEntry(rec.FORMULA_DIR, rec.TREE_MODE, "tree", DIR_SHA)
OLD_LEAF = rec.GitTreeEntry(rec.FORMULA_PATH, rec.REGULAR_BLOB_MODE, "blob", OLD_BLOB)
NEW_LEAF = rec.GitTreeEntry(rec.FORMULA_PATH, rec.REGULAR_BLOB_MODE, "blob", NEW_BLOB)
README = rec.GitTreeEntry("README.md", rec.REGULAR_BLOB_MODE, "blob", README_BLOB)
VALADO2 = rec.GitTreeEntry("Valado/formula.rb", rec.REGULAR_BLOB_MODE, "blob", VALADO_NEW_BLOB)
VALADO = rec.GitTreeEntry("Valado/formula.rb", rec.REGULAR_BLOB_MODE, "blob", VALADO_BLOB)

T_EMPTY = rec.TapTree(TREE_EMPTY, False, (README, VALADO))
T_OLD = rec.TapTree(TREE_OLD, False, (DIR, OLD_LEAF, README, VALADO))
T_ADV = rec.TapTree(TREE_ADV, False, (DIR, OLD_LEAF, README, VALADO2))
T_CAND = rec.TapTree(TREE_CAND, False, (DIR, NEW_LEAF, README, VALADO))
T_MERGED = rec.TapTree(TREE_MERGED_ADV, False, (DIR, NEW_LEAF, README, VALADO2))
TREES = {t.sha: t for t in (T_EMPTY, T_OLD, T_ADV, T_CAND, T_MERGED)}

C_EMPTY = rec.TapCommit(MAIN_EMPTY, TREE_EMPTY, (), "main")
C_OLD = rec.TapCommit(MAIN_OLD, TREE_OLD, (), "main")
C_ADV = rec.TapCommit(MAIN_ADV, TREE_ADV, (), "main")
C_BRANCH = rec.TapCommit(BRANCH_HEAD, TREE_CAND, (MAIN_OLD,), COMMIT)
C_CREATED = rec.TapCommit(CREATED_HEAD, TREE_CAND, (MAIN_EMPTY,), COMMIT)
C_MERGED = rec.TapCommit(MERGED, TREE_CAND, (MAIN_EMPTY,), COMMIT)
C_MERGED_ADV = rec.TapCommit(MERGED_ADV, TREE_MERGED_ADV, (MAIN_ADV,), COMMIT)
COMMITS = {c.sha: c for c in (C_EMPTY, C_OLD, C_ADV, C_BRANCH, C_CREATED, C_MERGED, C_MERGED_ADV)}

BLOBS = {OLD_BLOB: OLD_FORMULA, NEW_BLOB: NEW_FORMULA, README_BLOB: b"tap readme\n"}
BLOBS |= {VALADO_NEW_BLOB: b"class Valado < Formula\nend\n"}
AHEAD = {(MAIN_OLD, MAIN_ADV), (MAIN_OLD, MERGED), (MAIN_EMPTY, MERGED)}

PR_FIXED = (*BOT, BRANCH, BRANCH_HEAD, *PR_REPO)
OPEN_DETAIL = rec.PullRequestDetail(1, "open", False, False, TITLE, BODY, *PR_FIXED)
CLOSED_DETAIL = replace(OPEN_DETAIL, state="closed", merged=True, merge_commit_sha=MERGED)
ADDED_FILE = rec.PullRequestFile(rec.FORMULA_PATH, "added", NEW_BLOB, None)
MODIFIED_FILE = replace(ADDED_FILE, status="modified")


@dataclass(frozen=True)
class TapFixture:
    main_ref: R
    branch_ref: R | None
    merged_ref: R | None
    prs: tuple[rec.PullRequestDetail, ...] = ()
    corrupt_readback: bool = False


FIRST_TAP = TapFixture(EMPTY_REF, None, MERGED_REF)
BRANCH_TAP = TapFixture(OLD_REF, BRANCH_REF, MERGED_REF)
OPEN_TAP = replace(BRANCH_TAP, prs=(OPEN_DETAIL,))
MERGED_TAP = TapFixture(MERGED_REF, None, None, prs=(CLOSED_DETAIL,))
UNRELATED_TAP = replace(OPEN_TAP, main_ref=ADV_REF, merged_ref=MERGED_ADV_REF)


class StubSource:
    def __init__(self, *snapshots: state.ReleaseSnapshot) -> None:
        self._snapshots = list(snapshots)

    def read_snapshot(self, tag: str) -> state.ReleaseSnapshot:
        return self._snapshots.pop(0) if len(self._snapshots) > 1 else self._snapshots[0]

    def download_asset(self, asset: state.PublishedAsset, destination: Path) -> None:
        raise AssertionError(f"publisher must not download {asset.name}")


class StubTap:
    def __init__(self, fixture: TapFixture) -> None:
        self.fixture = fixture
        self.main_ref = fixture.main_ref
        self.branch_ref = fixture.branch_ref
        self.prs = {pr.number: pr for pr in fixture.prs}

    def read_repository(self) -> rec.TapRepository:
        return rec.TapRepository(1477787124, "soulcodex/homebrew-tap", "R_kgDOWBU99A", "main")

    def read_main_ref(self) -> R:
        return self.main_ref

    def read_branch_ref(self, branch: str) -> R | None:
        return self.branch_ref

    def read_commit(self, sha: str) -> rec.TapCommit:
        return COMMITS[sha]

    def read_tree(self, sha: str) -> rec.TapTree:
        return TREES[sha]

    def read_blob(self, sha: str) -> bytes:
        return BLOBS[sha]

    def list_pull_requests(self, branch: str) -> tuple[rec.PullRequestSummary, ...]:
        return tuple(rec.PullRequestSummary(n, d.state) for n, d in self.prs.items())

    def read_pull_request(self, number: int) -> rec.PullRequestDetail:
        return self.prs[number]

    def read_pull_request_files(self, number: int) -> tuple[rec.PullRequestFile, ...]:
        return (ADDED_FILE if self.prs[number].head_sha == CREATED_HEAD else MODIFIED_FILE,)

    def compare_commits(self, base_sha: str, head_sha: str) -> rec.CompareResult:
        pair = (base_sha, head_sha)
        status = "identical" if base_sha == head_sha else "ahead" if pair in AHEAD else "diverged"
        return rec.CompareResult(status)

    def create_commit(self, base_tree: str, parent: str, content: bytes, message: str) -> str:
        return CREATED_HEAD

    def create_branch_ref(self, branch: str, commit_sha: str) -> None:
        self.branch_ref = CREATED_REF

    def create_pull_request(self, branch: str, title: str, body: str) -> int:
        head = (self.branch_ref or BRANCH_REF).sha
        detail = replace(OPEN_DETAIL, title=title, body=body, head_sha=head)
        self.prs = {1: detail}
        return 1

    def merge_pull_request(self, number: int, head_sha: str) -> rec.MergeResult:
        detail = self.prs[number]
        if detail.state != "open" or detail.head_sha != head_sha or self.fixture.merged_ref is None:
            raise AssertionError("unexpected merge")
        merge_sha = self.fixture.merged_ref.sha
        self.main_ref = self.fixture.merged_ref
        recorded = OTHER_SHA if self.fixture.corrupt_readback else merge_sha
        self.prs[number] = replace(detail, state="closed", merged=True, merge_commit_sha=recorded)
        return rec.MergeResult(True, merge_sha, "squash merged")


def _failure(request: PublishRequest, source: StubSource, tap: StubTap) -> dict[str, str]:
    try:
        publish_homebrew_pr(request, source, tap)
    except PublishFailure as error:
        return error.values
    raise AssertionError("publish unexpectedly succeeded")


class PublishUseCaseTests(unittest.TestCase):
    def _root(self, run_url: str = RUN) -> Path:
        root = Path(tempfile.mkdtemp(prefix="cv-homebrew-publish-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        self.request = _request(root, run_url)
        return root

    def test_publication_recovery_and_unrelated_advance(self) -> None:
        root = self._root()
        before = _files(root)
        tap = StubTap(FIRST_TAP)
        r = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["pr_number"], r["merge_sha"]), ("merged", "1", MERGED))
        self.assertEqual((tap.main_ref, tap.branch_ref), (MERGED_REF, CREATED_REF))
        self.assertEqual(_files(root), before)
        r = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["pr_number"], r["merge_sha"]), ("noop", "1", MERGED))
        self.assertEqual((len(tap.prs), _files(root)), (1, before))
        self._root(RUN2)
        tap = StubTap(BRANCH_TAP)
        r = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["head_sha"]), ("merged", BRANCH_HEAD))
        self.assertEqual((r["merge_sha"], r["run_url"]), (MERGED, RUN))
        self.assertEqual((tap.main_ref, tap.branch_ref), (MERGED_REF, BRANCH_REF))
        self._root(RUN2)
        tap = StubTap(MERGED_TAP)
        r = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["pr_number"], r["merge_sha"]), ("noop", "1", MERGED))
        self.assertEqual((r["head_sha"], r["run_url"]), (BRANCH_HEAD, RUN))
        self.assertEqual((tap.main_ref, tap.branch_ref), (MERGED_REF, None))
        self._root(RUN2)
        tap = StubTap(UNRELATED_TAP)
        r = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["head_sha"]), ("merged", BRANCH_HEAD))
        self.assertEqual((r["merge_sha"], r["run_url"]), (MERGED_ADV, RUN))
        self.assertEqual(tap.main_ref, MERGED_ADV_REF)
        entries = {entry.path: entry for entry in tap.read_tree(TREE_MERGED_ADV).entries}
        self.assertEqual(entries["README.md"].sha, README_BLOB)
        self.assertEqual(entries["Valado/formula.rb"].sha, VALADO_NEW_BLOB)

    def test_failure_and_admission_refusal(self) -> None:
        self._root()
        tap = StubTap(FIRST_TAP)
        drifted = replace(SNAP, release=replace(SNAP.release, source_sha=OTHER_SHA))
        r = _failure(self.request, StubSource(SNAP, drifted), tap)
        self.assertEqual((r["result"], r["tag"], r["pr_number"]), ("failed", TAG, "1"))
        self.assertEqual((r["head_sha"], r["merge_sha"], r["run_url"]), (CREATED_HEAD, "", RUN))
        self.assertEqual((tap.main_ref, tap.branch_ref), (EMPTY_REF, CREATED_REF))
        root = self._root()
        (root / "release" / "bundle" / "SHA256SUMS").write_bytes(b"tampered")
        tampered = _files(root)
        tap = StubTap(FIRST_TAP)
        r = _failure(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["tag"], r["source_sha"]), ("failed", TAG, SOURCE_SHA))
        self.assertEqual(_files(root), tampered)
        root = self._root()
        (self.request.candidate_tap / rec.FORMULA_PATH).chmod(0o600)
        before = _files(root)
        tap = StubTap(FIRST_TAP)
        r = _failure(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["tag"], r["source_sha"]), ("failed", TAG, SOURCE_SHA))
        self.assertEqual(_files(root), before)
        self._root()
        tap = StubTap(replace(FIRST_TAP, corrupt_readback=True))
        r = _failure(self.request, StubSource(SNAP), tap)
        self.assertEqual((r["result"], r["pr_number"], r["run_url"]), ("failed", "1", RUN))
        self.assertEqual((r["head_sha"], r["merge_sha"]), (CREATED_HEAD, MERGED))
        self.assertEqual((tap.main_ref, tap.prs[1].merged), (MERGED_REF, True))
        self.assertEqual(tap.prs[1].merge_commit_sha, OTHER_SHA)
        for prs in (
            (replace(OPEN_DETAIL, base_ref="other"),),
            (replace(OPEN_DETAIL, head_sha=OTHER_SHA),),
            (OPEN_DETAIL, replace(OPEN_DETAIL, number=2)),
            (replace(OPEN_DETAIL, state="closed", merged=False),),
        ):
            self._root()
            tap = StubTap(replace(OPEN_TAP, prs=prs))
            before = (tap.main_ref, tap.branch_ref, dict(tap.prs))
            r = _failure(self.request, StubSource(SNAP), tap)
            self.assertEqual(r["result"], "failed")
            self.assertEqual((tap.main_ref, tap.branch_ref, tap.prs), before)
