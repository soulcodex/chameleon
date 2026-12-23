"""Pure policy tests for owned Homebrew formula and PR admission."""

from __future__ import annotations

import hashlib
import unittest
from dataclasses import replace
from pathlib import Path

import homebrew_pr as policy
from homebrew_pr_records import (
    EXPECTED_APP_SLUG,
    EXPECTED_BOT_ID,
    EXPECTED_BOT_LOGIN,
    EXPECTED_BOT_TYPE,
    FORMULA_DIR,
    FORMULA_PATH,
    REGULAR_BLOB_MODE,
    TAP_DEFAULT_BRANCH,
    TAP_REPOSITORY,
    TAP_REPOSITORY_ID,
    TAP_REPOSITORY_NODE_ID,
    TREE_MODE,
    CompareResult,
    GitTreeEntry,
    MergeResult,
    PullRequestDetail,
    PullRequestFile,
    TapCommit,
    TapRepository,
    TapTree,
)
from homebrew_release_state import PublishedAsset, PublishedRelease, ReleaseSnapshot
from release_lane_api_records import RefRecord
from release_lane_records import EXPECTED_REPOSITORY, EXPECTED_REPOSITORY_ID, ReleaseLaneError
from release_manifest import ReleaseVerificationError

TAG = "v0.1.0"
NEXT_TAG = "v0.2.0"
SOURCE_SHA = "1" * 40
RUN_URL = "https://github.com/soulcodex/chameleon/actions/runs/101"
OTHER_RUN_URL = "https://github.com/soulcodex/chameleon/actions/runs/202"
HEAD_SHA = "e" * 40
MERGE_SHA = "f" * 40


def _template() -> str:
    return Path(__file__).with_name("homebrew_formula.rb.tmpl").read_text(encoding="utf-8")


def _snapshot(tag: str = TAG) -> ReleaseSnapshot:
    version = tag[1:]
    archives = tuple(
        f"chameleon_{version}_{os_name}_{arch}.tar.gz"
        for os_name, arch in (
            ("darwin", "amd64"),
            ("darwin", "arm64"),
            ("linux", "amd64"),
            ("linux", "arm64"),
        )
    )
    names = tuple(sorted(("SHA256SUMS", "SHA256SUMS.sig", *archives)))
    assets = tuple(
        PublishedAsset(
            1001 + index,
            name,
            len(name) + 1,
            "sha256:" + hashlib.sha256(name.encode("ascii")).hexdigest(),
        )
        for index, name in enumerate(names)
    )
    release = PublishedRelease(
        77, tag, version, SOURCE_SHA, False, False, True, "2026-12-21T00:00:00Z"
    )
    return ReleaseSnapshot(EXPECTED_REPOSITORY_ID, EXPECTED_REPOSITORY, release, assets)


def _tree(sha: str, formula_sha: str = "b" * 40, dir_sha: str = "d" * 40) -> TapTree:
    entries = (
        GitTreeEntry(FORMULA_DIR, TREE_MODE, "tree", dir_sha),
        GitTreeEntry(FORMULA_PATH, REGULAR_BLOB_MODE, "blob", formula_sha),
        GitTreeEntry("README.md", REGULAR_BLOB_MODE, "blob", "9" * 40),
        GitTreeEntry("Valado/formula.rb", REGULAR_BLOB_MODE, "blob", "8" * 40),
    )
    return TapTree(sha, False, entries)


def _detail() -> PullRequestDetail:
    return PullRequestDetail(
        7,
        "open",
        False,
        False,
        policy.pr_title(TAG),
        policy.audit_body(TAG, SOURCE_SHA, RUN_URL),
        EXPECTED_BOT_ID,
        EXPECTED_BOT_LOGIN,
        EXPECTED_BOT_TYPE,
        policy.branch_name(TAG),
        HEAD_SHA,
        TAP_REPOSITORY,
        TAP_DEFAULT_BRANCH,
        TAP_REPOSITORY,
        None,
    )


class HomebrewPolicyTests(unittest.TestCase):
    def test_deterministic_audit_receipt_and_recovery(self) -> None:
        self.assertEqual(policy.branch_name(TAG), "chameleon-release-v0.1.0")
        self.assertEqual(policy.pr_title(TAG), "chameleon 0.1.0")
        body = policy.audit_body(TAG, SOURCE_SHA, RUN_URL)
        self.assertEqual(body, f"Release: {TAG}\nSource: {SOURCE_SHA}\nRun: {RUN_URL}")
        message = policy.commit_message(TAG, SOURCE_SHA, RUN_URL)
        self.assertEqual(policy.recover_commit_run_url(message, TAG, SOURCE_SHA), RUN_URL)
        self.assertEqual(policy.parse_audit_body(body, TAG, SOURCE_SHA), RUN_URL)
        retry_message = policy.commit_message(TAG, SOURCE_SHA, OTHER_RUN_URL)
        self.assertEqual(
            policy.recover_commit_run_url(retry_message, TAG, SOURCE_SHA), OTHER_RUN_URL
        )
        invalid = (
            "https://github.com/soulcodex/valado/actions/runs/101",
            "https://github.com/soulcodex/chameleon/actions/runs/0",
        )
        for run_url in invalid:
            with self.subTest(run_url=run_url), self.assertRaises(ReleaseLaneError):
                policy.validate_run_url(run_url)
        with self.assertRaises(ReleaseLaneError):
            policy.validate_app_slug("other-automation")
        with self.assertRaises(ReleaseLaneError):
            policy.recover_commit_run_url(message.replace(SOURCE_SHA, "2" * 40), TAG, SOURCE_SHA)
        with self.assertRaises(ReleaseLaneError):
            policy.recover_commit_run_url(message + "\nextra", TAG, SOURCE_SHA)

    def test_owned_formula_render_and_version_action_policy(self) -> None:
        template = _template()
        old_snapshot = _snapshot(TAG)
        new_snapshot = _snapshot(NEXT_TAG)
        old_formula = policy.expected_candidate_formula(template, old_snapshot)
        new_formula = policy.expected_candidate_formula(template, new_snapshot)
        self.assertNotEqual(old_formula, new_formula)
        self.assertEqual(
            policy.candidate_formula_action(template, new_snapshot, None, new_formula), "created"
        )
        self.assertEqual(
            policy.candidate_formula_action(template, new_snapshot, old_formula, new_formula),
            "updated",
        )
        self.assertEqual(
            policy.candidate_formula_action(template, new_snapshot, new_formula, new_formula),
            "unchanged",
        )
        digest = new_snapshot.assets[-1].digest.removeprefix("sha256:").encode("ascii")
        conflict_formula = new_formula.replace(digest, b"f" * 64, 1)
        cases = (
            (new_snapshot, conflict_formula, new_formula),
            (old_snapshot, new_formula, old_formula),
            (new_snapshot, b"class Chameleon < Formula\nend\n", new_formula),
            (new_snapshot, old_formula, new_formula.replace(b"0.2.0", b"0.2.1")),
        )
        for snapshot, existing, candidate in cases:
            with (
                self.subTest(tag=snapshot.release.tag),
                self.assertRaises((ReleaseLaneError, ReleaseVerificationError)),
            ):
                policy.candidate_formula_action(template, snapshot, existing, candidate)

    def test_single_formula_tree_admission_and_parent_agreement(self) -> None:
        base = _tree("a" * 40)
        head = _tree("f" * 40, formula_sha="c" * 40, dir_sha="e" * 40)
        head_leaf, base_leaf = policy.require_single_formula_change(base, head)
        self.assertEqual(
            (head_leaf.sha, base_leaf.sha if base_leaf else None), ("c" * 40, "b" * 40)
        )
        self.assertEqual(policy.formula_leaf(head), head_leaf)
        bad_entries = tuple(
            replace(entry, mode="100755") if entry.path == FORMULA_PATH else entry
            for entry in head.entries
        )
        missing_dir = tuple(entry for entry in head.entries if entry.path != FORMULA_DIR)
        extra = tuple(
            replace(entry, sha="7" * 40) if entry.path == "README.md" else entry
            for entry in head.entries
        )
        cases = (
            (base, base),
            (base, replace(head, truncated=True)),
            (base, TapTree(head.sha, False, bad_entries)),
            (base, TapTree(head.sha, False, missing_dir)),
            (base, TapTree(head.sha, False, extra)),
            (base, replace(head, entries=(*head.entries, head.entries[0]))),
        )
        for index, (base_tree, head_tree) in enumerate(cases):
            with self.subTest(case=index), self.assertRaises(ReleaseLaneError):
                policy.require_single_formula_change(base_tree, head_tree)
        policy.require_formula_unchanged(base_leaf, base_leaf, b"same", b"same")
        for args in (
            (base_leaf, None, b"same", b"same"),
            (base_leaf, base_leaf, b"same", b"other"),
        ):
            with self.assertRaises(ReleaseLaneError):
                policy.require_formula_unchanged(*args)
        policy.require_formula_match(head_leaf, b"candidate", b"candidate")
        for actual, expected in ((b"candidate", b"other"), (b"", b"candidate")):
            with self.assertRaises(ReleaseLaneError):
                policy.require_formula_match(head_leaf, actual, expected)

    def test_pull_request_identity_and_changed_file_admission(self) -> None:
        detail = _detail()
        branch = policy.branch_name(TAG)
        title = policy.pr_title(TAG)
        body = policy.audit_body(TAG, SOURCE_SHA, RUN_URL)
        policy.validate_pr_identity(detail, branch, title, body, EXPECTED_APP_SLUG)
        bad_ids = (
            replace(detail, user_id=EXPECTED_BOT_ID + 1),
            replace(detail, user_login="human"),
            replace(detail, user_type="User"),
            replace(detail, head_repository="other/tap"),
            replace(detail, base_repository="other/tap"),
            replace(detail, head_ref="other-branch"),
            replace(detail, base_ref="other"),
            replace(detail, title="other"),
            replace(detail, body=body + "extra"),
            replace(detail, draft=True),
            replace(detail, merged=True),
            replace(detail, state="merged"),
        )
        for bad in bad_ids:
            with (
                self.subTest(number=bad.number, state=bad.state),
                self.assertRaises(ReleaseLaneError),
            ):
                policy.validate_pr_identity(bad, branch, title, body, EXPECTED_APP_SLUG)
        with self.assertRaises(ReleaseLaneError):
            policy.validate_pr_identity(detail, branch, title, body, "other-automation")
        added = PullRequestFile(FORMULA_PATH, "added", "c" * 40, None)
        modified = replace(added, status="modified")
        policy.validate_pr_files((added,), "c" * 40, base_present=False)
        policy.validate_pr_files((modified,), "c" * 40, base_present=True)
        bad_files = (
            ((), False),
            ((added, added), False),
            ((replace(added, status="removed"),), False),
            ((replace(added, previous_filename="old.rb"),), False),
            ((replace(added, sha="d" * 40),), False),
            ((modified,), False),
            ((added,), True),
        )
        for files, base_present in bad_files:
            with self.subTest(files=files), self.assertRaises(ReleaseLaneError):
                policy.validate_pr_files(files, "c" * 40, base_present=base_present)

    def test_merge_ref_and_ancestry_admission(self) -> None:
        detail = replace(_detail(), state="closed", merged=True, merge_commit_sha=MERGE_SHA)
        policy.require_merged_pr(detail, HEAD_SHA, MERGE_SHA)
        for bad in (
            replace(detail, state="open"),
            replace(detail, merged=False),
            replace(detail, head_sha="d" * 40),
            replace(detail, merge_commit_sha="d" * 40),
        ):
            with self.assertRaises(ReleaseLaneError):
                policy.require_merged_pr(bad, HEAD_SHA, MERGE_SHA)
        self.assertEqual(policy.require_merge_result(MergeResult(True, MERGE_SHA, "ok")), MERGE_SHA)
        for result in (MergeResult(False, None, "conflict"), MergeResult(True, None, "missing")):
            with self.assertRaises(ReleaseLaneError):
                policy.require_merge_result(result)
        for status in ("ahead", "identical"):
            policy.require_ancestor_status(CompareResult(status), "candidate parent")
        with self.assertRaises(ReleaseLaneError):
            policy.require_ancestor_status(CompareResult("diverged"), "candidate parent")
        commit = TapCommit("a" * 40, "b" * 40, ("c" * 40,), "message")
        self.assertEqual(policy.sole_parent_sha(commit), "c" * 40)
        for parents in ((), ("c" * 40, "d" * 40)):
            with self.assertRaises(ReleaseLaneError):
                policy.sole_parent_sha(replace(commit, parent_shas=parents))
        ref = RefRecord(f"refs/heads/{TAP_DEFAULT_BRANCH}", "commit", "a" * 40)
        policy.validate_ref(ref, f"refs/heads/{TAP_DEFAULT_BRANCH}")
        for bad_ref in (replace(ref, object_type="tag"), replace(ref, ref="refs/heads/other")):
            with self.assertRaises(ReleaseLaneError):
                policy.validate_ref(bad_ref, f"refs/heads/{TAP_DEFAULT_BRANCH}")
        repo = TapRepository(
            TAP_REPOSITORY_ID, TAP_REPOSITORY, TAP_REPOSITORY_NODE_ID, TAP_DEFAULT_BRANCH
        )
        policy.validate_tap_repository(repo)
        with self.assertRaises(ReleaseLaneError):
            policy.validate_tap_repository(replace(repo, repository_id=1))


if __name__ == "__main__":
    unittest.main()
