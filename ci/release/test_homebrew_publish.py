"""Public publish use-case tests with real retained files and typed tap ports."""

from __future__ import annotations

import hashlib
import shutil
import tempfile
import unittest
from dataclasses import replace
from pathlib import Path

import homebrew_pr as policy
import homebrew_pr_records as rec
import homebrew_release_state as state
from homebrew_publish import PublishFailure, PublishRequest, publish_homebrew_pr
from release_lane_api_records import RefRecord
from release_lane_records import EXPECTED_REPOSITORY, EXPECTED_REPOSITORY_ID

TAG, OLD_TAG = "v0.1.0", "v0.0.9"
SOURCE_SHA, OTHER_SHA = "1" * 40, "2" * 40
RUN = "https://github.com/soulcodex/chameleon/actions/runs/101"
RUN2 = "https://github.com/soulcodex/chameleon/actions/runs/202"
PUBLISHED_AT = "2026-12-21T00:00:00Z"
TEMPLATE = Path(__file__).with_name("homebrew_formula.rb.tmpl").read_text(encoding="utf-8")
EXTRA = (("README.md", b"tap readme\n"), ("Valado/formula.rb", b"class Valado < Formula\nend\n"))
REPO = rec.TapRepository(1477787124, "soulcodex/homebrew-tap", "R_kgDOWBU99A", "main")
BOT = (rec.EXPECTED_BOT_ID, rec.EXPECTED_BOT_LOGIN, rec.EXPECTED_BOT_TYPE)
PR_REPO = (rec.TAP_REPOSITORY, rec.TAP_DEFAULT_BRANCH, rec.TAP_REPOSITORY, None)
Entries = tuple[rec.GitTreeEntry, ...]
BRANCH, TITLE = policy.branch_name(TAG), policy.pr_title(TAG)
BODY, COMMIT = policy.audit_body(TAG, SOURCE_SHA, RUN), policy.commit_message(TAG, SOURCE_SHA, RUN)


def _payloads(version: str) -> dict[str, bytes]:
    targets = (("darwin", "amd64"), ("darwin", "arm64"), ("linux", "amd64"), ("linux", "arm64"))
    archives = tuple(f"chameleon_{version}_{os_name}_{arch}.tar.gz" for os_name, arch in targets)
    names = ("SHA256SUMS", "SHA256SUMS.sig", *archives)
    return {name: b"\x00\xff" + name.encode("ascii") + b"\x80\n" for name in names}


def _snapshot(tag: str = TAG) -> state.ReleaseSnapshot:
    version = tag[1:]
    assets = tuple(
        state.PublishedAsset(1001 + i, n, len(d), "sha256:" + hashlib.sha256(d).hexdigest())
        for i, (n, d) in enumerate(sorted(_payloads(version).items()))
    )
    release = state.PublishedRelease(77, tag, version, SOURCE_SHA, False, False, True, PUBLISHED_AT)
    return state.ReleaseSnapshot(EXPECTED_REPOSITORY_ID, EXPECTED_REPOSITORY, release, assets)


SNAP = _snapshot()
OLD_FORMULA = policy.expected_candidate_formula(TEMPLATE, _snapshot(OLD_TAG))
NEW_FORMULA = policy.expected_candidate_formula(TEMPLATE, SNAP)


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
    return PublishRequest(receipt, root / "candidate", rec.EXPECTED_APP_SLUG, run_url)


def _files(root: Path) -> dict[str, bytes]:
    return {p.relative_to(root).as_posix(): p.read_bytes() for p in root.rglob("*") if p.is_file()}


def _sha(label: str) -> str:
    return hashlib.sha256(label.encode("ascii")).hexdigest()[:40]


FORMULA_TREE = rec.GitTreeEntry(rec.FORMULA_DIR, rec.TREE_MODE, "tree", _sha("Formula"))


def _blobs(tap: StubTap) -> dict[str, str]:
    return {e.path: e.sha for e in tap.read_tree(tap.read_commit(tap.main_sha).tree_sha).entries}


class StubSource:
    def __init__(self, *snapshots: state.ReleaseSnapshot) -> None:
        self._snapshots = list(snapshots)

    def read_snapshot(self, tag: str) -> state.ReleaseSnapshot:
        return self._snapshots.pop(0) if len(self._snapshots) > 1 else self._snapshots[0]

    def download_asset(self, asset: state.PublishedAsset, destination: Path) -> None:
        raise AssertionError(f"publisher must not download {asset.name}")


class StubTap:
    def __init__(self, formula: bytes | None, extra: tuple[tuple[str, bytes], ...] = ()) -> None:
        self.blobs: dict[str, bytes] = {}
        self.trees: dict[str, rec.TapTree] = {}
        self.commits: dict[str, rec.TapCommit] = {}
        self.branch_ref: RefRecord | None = None
        self.prs: dict[int, rec.PullRequestDetail] = {}
        self.corrupt_readback = False
        self.main_sha = ""
        self.set_main(formula, extra)

    def _entry(self, path: str, data: bytes) -> rec.GitTreeEntry:
        sha = _sha(data.hex())
        self.blobs[sha] = data
        return rec.GitTreeEntry(path, rec.REGULAR_BLOB_MODE, "blob", sha)

    def _put_formula(self, entries: dict[str, rec.GitTreeEntry], data: bytes) -> None:
        entries[rec.FORMULA_PATH] = self._entry(rec.FORMULA_PATH, data)
        entries[rec.FORMULA_DIR] = FORMULA_TREE

    def _commit(self, entries: Entries, parents: tuple[str, ...], message: str) -> str:
        tree = _sha(repr(entries))
        self.trees[tree] = rec.TapTree(tree, False, entries)
        sha = _sha(f"{tree}:{parents}:{message}")
        self.commits[sha] = rec.TapCommit(sha, tree, parents, message)
        return sha

    def set_main(self, formula: bytes | None, extra: tuple[tuple[str, bytes], ...] = ()) -> None:
        entries = {path: self._entry(path, data) for path, data in extra}
        if formula is not None:
            self._put_formula(entries, formula)
        parents = (self.main_sha,) if self.main_sha else ()
        self.main_sha = self._commit(tuple(entries[p] for p in sorted(entries)), parents, "main")

    def read_repository(self) -> rec.TapRepository:
        return REPO

    def read_main_ref(self) -> RefRecord:
        return RefRecord(f"refs/heads/{rec.TAP_DEFAULT_BRANCH}", "commit", self.main_sha)

    def read_branch_ref(self, branch: str) -> RefRecord | None:
        return self.branch_ref

    def read_commit(self, sha: str) -> rec.TapCommit:
        return self.commits[sha]

    def read_tree(self, sha: str) -> rec.TapTree:
        return self.trees[sha]

    def read_blob(self, sha: str) -> bytes:
        return self.blobs[sha]

    def list_pull_requests(self, branch: str) -> tuple[rec.PullRequestSummary, ...]:
        return tuple(rec.PullRequestSummary(n, d.state) for n, d in self.prs.items())

    def read_pull_request(self, number: int) -> rec.PullRequestDetail:
        return self.prs[number]

    def read_pull_request_files(self, number: int) -> tuple[rec.PullRequestFile, ...]:
        commit = self.commits[self.prs[number].head_sha]
        parent = self.trees[self.commits[commit.parent_shas[0]].tree_sha]
        leaf = next(e for e in self.trees[commit.tree_sha].entries if e.path == rec.FORMULA_PATH)
        status = "modified" if any(e.path == rec.FORMULA_PATH for e in parent.entries) else "added"
        return (rec.PullRequestFile(rec.FORMULA_PATH, status, leaf.sha, None),)

    def compare_commits(self, base_sha: str, head_sha: str) -> rec.CompareResult:
        if base_sha == head_sha:
            return rec.CompareResult("identical")
        return rec.CompareResult("ahead" if base_sha in self.commits else "diverged")

    def create_commit(self, base_tree: str, parent: str, content: bytes, message: str) -> str:
        entries = {entry.path: entry for entry in self.trees[base_tree].entries}
        self._put_formula(entries, content)
        return self._commit(tuple(entries[p] for p in sorted(entries)), (parent,), message)

    def create_branch_ref(self, branch: str, commit_sha: str) -> None:
        if self.branch_ref is not None:
            raise AssertionError("branch ref overwrite attempted")
        self.branch_ref = RefRecord(f"refs/heads/{branch}", "commit", commit_sha)

    def create_pull_request(self, branch: str, title: str, body: str) -> int:
        if self.branch_ref is None or self.branch_ref.ref != f"refs/heads/{branch}":
            raise AssertionError("branch ref is absent")
        number = max(self.prs, default=0) + 1
        head_sha = self.branch_ref.sha
        values = (number, "open", False, False, title, body, *BOT, branch, head_sha, *PR_REPO)
        self.prs[number] = rec.PullRequestDetail(*values)
        return number

    def merge_pull_request(self, number: int, head_sha: str) -> rec.MergeResult:
        detail = self.prs[number]
        if detail.state != "open" or detail.head_sha != head_sha:
            raise AssertionError("pull request is not mergeable")
        entries = {e.path: e for e in self.trees[self.commits[self.main_sha].tree_sha].entries}
        for entry in self.trees[self.commits[head_sha].tree_sha].entries:
            if entry.path in (rec.FORMULA_DIR, rec.FORMULA_PATH):
                entries[entry.path] = entry
        merged = self._commit(
            tuple(entries[p] for p in sorted(entries)), (self.main_sha,), detail.title
        )
        self.main_sha = merged
        recorded = _sha(f"corrupt:{merged}") if self.corrupt_readback else merged
        self.prs[number] = replace(detail, state="closed", merged=True, merge_commit_sha=recorded)
        return rec.MergeResult(True, merged, "squash merged")


def _tap(open_pr: bool = True) -> tuple[StubTap, str, int]:
    tap = StubTap(OLD_FORMULA, EXTRA)
    ref = tap.read_main_ref()
    tree = tap.read_tree(tap.read_commit(ref.sha).tree_sha)
    head = tap.create_commit(tree.sha, ref.sha, NEW_FORMULA, COMMIT)
    tap.create_branch_ref(BRANCH, head)
    return tap, head, tap.create_pull_request(BRANCH, TITLE, BODY) if open_pr else 0


def _failure(request: PublishRequest, source: StubSource, tap: StubTap) -> dict[str, str]:
    try:
        publish_homebrew_pr(request, source, tap)
    except PublishFailure as error:
        return error.values
    raise AssertionError("publish unexpectedly succeeded")


class PublishUseCaseTests(unittest.TestCase):
    def eq(self, actual: object, expected: object) -> None:
        self.assertEqual(actual, expected)

    def _root(self, run_url: str = RUN) -> Path:
        root = Path(tempfile.mkdtemp(prefix="cv-homebrew-publish-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        self.request = _request(root, run_url)
        return root

    def test_publication_recovery_and_main_advance(self) -> None:
        root = self._root()
        before = _files(root)
        tap = StubTap(None, EXTRA)
        values = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.eq((values["result"], values["pr_number"]), ("merged", "1"))
        self.eq(values["merge_sha"], tap.main_sha)
        merged = _blobs(tap)
        self.eq(tap.read_blob(merged["README.md"]), b"tap readme\n")
        self.eq(tap.read_blob(merged[rec.FORMULA_PATH]), NEW_FORMULA)
        again = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.eq((again["result"], again["merge_sha"]), ("noop", tap.main_sha))
        self.eq((again["pr_number"], len(tap.prs), _files(root)), ("1", 1, before))
        self._root(RUN2)
        tap2, head, _ = _tap(False)
        values = publish_homebrew_pr(self.request, StubSource(SNAP), tap2)
        self.eq((values["result"], values["head_sha"], values["run_url"]), ("merged", head, RUN))
        self._root(RUN2)
        tap, head, number = _tap()
        tap.merge_pull_request(number, head)
        tap.branch_ref = None
        values = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.eq((values["result"], values["merge_sha"]), ("noop", tap.main_sha))
        self.eq((values["head_sha"], values["run_url"]), (head, RUN))
        self.eq((tap.branch_ref, len(tap.prs)), (None, 1))
        self._root(RUN2)
        tap, head, _ = _tap()
        tap.set_main(OLD_FORMULA, (("README.md", b"newer\n"), EXTRA[1]))
        values = publish_homebrew_pr(self.request, StubSource(SNAP), tap)
        self.eq((values["result"], values["head_sha"], values["run_url"]), ("merged", head, RUN))
        merged_blobs = _blobs(tap)
        self.eq(tap.read_blob(merged_blobs["README.md"]), b"newer\n")
        self.eq(tap.read_blob(merged_blobs[rec.FORMULA_PATH]), NEW_FORMULA)

    def test_drift_readback_and_invalid_admissions_refuse(self) -> None:
        self._root()
        tap = StubTap(OLD_FORMULA, EXTRA)
        main_before = tap.main_sha
        drifted = replace(SNAP, release=replace(SNAP.release, source_sha=OTHER_SHA))
        values = _failure(self.request, StubSource(SNAP, drifted), tap)
        self.eq((values["result"], values["tag"], values["pr_number"]), ("failed", TAG, "1"))
        branch_sha = tap.branch_ref.sha if tap.branch_ref else ""
        self.eq((values["head_sha"], values["merge_sha"]), (branch_sha, ""))
        self.eq((tap.main_sha, tap.prs[1].state), (main_before, "open"))
        (self.request.receipt_path.parent / "bundle" / "SHA256SUMS").write_bytes(b"tampered")
        bad = _failure(self.request, StubSource(SNAP), StubTap(OLD_FORMULA, EXTRA))
        self.eq((bad["result"], bad["tag"], bad["source_sha"]), ("failed", TAG, SOURCE_SHA))
        self._root()
        tap = StubTap(None, EXTRA)
        initial_main = tap.main_sha
        tap.corrupt_readback = True
        values = _failure(self.request, StubSource(SNAP), tap)
        branch_sha = tap.branch_ref.sha if tap.branch_ref else ""
        self.eq((values["result"], values["pr_number"], values["run_url"]), ("failed", "1", RUN))
        self.eq((values["head_sha"], values["merge_sha"]), (branch_sha, tap.main_sha))
        self.eq((tap.main_sha != initial_main, tap.prs[1].merged), (True, True))
        for name in ("head", "duplicate", "closed"):
            tap, head, number = _tap()
            if name == "head":
                tap.prs[number] = replace(tap.prs[number], head_sha=OTHER_SHA)
            elif name == "duplicate":
                tap.prs[2] = replace(tap.prs[1], number=2)
            else:
                tap.prs[number] = replace(tap.prs[number], state="closed", merged=False)
            main_before = tap.main_sha
            values = _failure(self.request, StubSource(SNAP), tap)
            self.eq((values["result"], tap.main_sha), ("failed", main_before))
            self.eq(tap.branch_ref.sha if tap.branch_ref else "", head)


if __name__ == "__main__":
    unittest.main()
