"""Public CLI tests for dispatch context and release metadata draft selection."""

from __future__ import annotations

import unittest

from test_lane_fixtures import (
    OTHER_SHA,
    RELEASE_ID,
    REPOSITORY,
    SOURCE_SHA,
    TAG,
    VERSION,
    LaneWorkspace,
    base_state,
    create_workspace,
    event_payload,
)
from test_lane_helpers import cleanup_workspace, nested_obj, requests


def _context_args(workspace: LaneWorkspace, **overrides: str) -> list[str]:
    values = {
        "event": str(workspace.event_path),
        "event-name": "workflow_dispatch",
        "repository": REPOSITORY,
        "ref": "refs/heads/main",
        "sha": SOURCE_SHA,
        "automation-enabled": "true",
        "operation": "prepare",
    }
    values.update(overrides)
    arguments = ["context"]
    for key, value in values.items():
        if value != "":
            arguments.extend([f"--{key}", value])
    return arguments


def _release_args(**overrides: str) -> list[str]:
    values = {
        "app-slug": "chameleon-s-automation",
        "release-created": "true",
        "releases-created": "true",
        "paths-released": '["."]',
        "prs-created": "false",
        "release-id": str(RELEASE_ID),
        "tag-name": TAG,
        "release-sha": SOURCE_SHA,
        "version": VERSION,
        "source-sha": SOURCE_SHA,
    }
    values.update(overrides)
    arguments = ["select-release"]
    for key, value in values.items():
        arguments.extend([f"--{key}", value])
    return arguments


class ContextTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)

    def test_context_accepts_exact_prepare_promote_and_reusable_call(self) -> None:
        prepare, outputs = self.workspace.invoke(_context_args(self.workspace))
        self.assertEqual(prepare.returncode, 0, prepare.stderr)
        self.assertEqual(outputs, {"operation": "prepare", "source_sha": SOURCE_SHA})
        promote, outputs = self.workspace.invoke(
            _context_args(
                self.workspace,
                operation="promote",
                **{"source-run-id": "1200", "signed-artifact-id": "3400"},
            )
        )
        self.assertEqual(promote.returncode, 0, promote.stderr)
        self.assertEqual(
            outputs,
            {
                "operation": "promote",
                "source_sha": SOURCE_SHA,
                "source_run_id": "1200",
                "signed_artifact_id": "3400",
            },
        )
        reusable, outputs = self.workspace.invoke(
            _context_args(
                self.workspace,
                operation="",
                **{"source-run-id": "1200", "signed-artifact-id": "3400"},
            )
        )
        self.assertEqual(reusable.returncode, 0, reusable.stderr)
        self.assertEqual(
            outputs,
            {
                "source_sha": SOURCE_SHA,
                "source_run_id": "1200",
                "signed_artifact_id": "3400",
            },
        )
        self.assertTrue(all(item["method"] == "GET" for item in requests(self.workspace)))

    def test_context_refuses_wrong_dispatch_identity_and_inputs(self) -> None:
        cases: dict[str, tuple[list[str], dict[str, object] | None, dict[str, object] | None]] = {
            "event-name": (_context_args(self.workspace, **{"event-name": "push"}), None, None),
            "ref": (_context_args(self.workspace, ref="refs/heads/feature"), None, None),
            "repository": (_context_args(self.workspace, repository="someone/else"), None, None),
            "opt-in": (_context_args(self.workspace, **{"automation-enabled": "TRUE"}), None, None),
            "sha": (_context_args(self.workspace, sha=SOURCE_SHA[:12]), None, None),
            "prepare-ids": (_context_args(self.workspace, **{"source-run-id": "12"}), None, None),
            "promote-missing": (
                _context_args(self.workspace, operation="promote"),
                None,
                None,
            ),
            "promote-leading-zero": (
                _context_args(
                    self.workspace,
                    operation="promote",
                    **{"source-run-id": "012", "signed-artifact-id": "34"},
                ),
                None,
                None,
            ),
            "operation": (_context_args(self.workspace, operation="recover"), None, None),
            "event-repo": (
                _context_args(self.workspace),
                {"repository": {"id": 99, "full_name": REPOSITORY}},
                None,
            ),
            "event-ref": (_context_args(self.workspace), {"ref": "refs/heads/dev"}, None),
            "main-drift": (
                _context_args(self.workspace),
                None,
                {"main_ref": {"type": "commit", "sha": OTHER_SHA}},
            ),
            "main-annotated": (
                _context_args(self.workspace),
                None,
                {"main_ref": {"type": "tag", "sha": SOURCE_SHA}},
            ),
        }
        for name, (arguments, event_overrides, state_overrides) in cases.items():
            with self.subTest(case=name):
                self.workspace.set_state(base_state())
                event = event_payload()
                if event_overrides:
                    event.update(event_overrides)
                self.workspace.write_event(event)
                if state_overrides:
                    state = base_state()
                    state.update(state_overrides)
                    self.workspace.set_state(state)
                result, outputs = self.workspace.invoke(arguments, f"{name}.txt")
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
                self.assertTrue(all(item["method"] == "GET" for item in requests(self.workspace)))


class SelectReleaseTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)

    def test_select_release_accepts_draft_and_skips_no_release(self) -> None:
        result, outputs = self.workspace.invoke(_release_args())
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(
            outputs,
            {
                "release_created": "true",
                "release_id": str(RELEASE_ID),
                "tag": TAG,
                "version": VERSION,
                "source_sha": SOURCE_SHA,
            },
        )
        self.assertTrue(all(item["method"] == "GET" for item in requests(self.workspace)))
        empty = {
            "release-created": "",
            "releases-created": "false",
            "paths-released": "[]",
            "release-id": "",
            "tag-name": "",
            "release-sha": "",
            "version": "",
        }
        pr_only, outputs = self.workspace.invoke(
            _release_args(**{**empty, "prs-created": "true"}), "pr-only.txt"
        )
        self.assertEqual(pr_only.returncode, 0, pr_only.stderr)
        self.assertEqual(outputs, {"release_created": "false"})
        no_op, outputs = self.workspace.invoke(
            _release_args(**{**empty, "prs-created": "false", "paths-released": ""}),
            "no-op.txt",
        )
        self.assertEqual(no_op.returncode, 0, no_op.stderr)
        self.assertEqual(outputs, {"release_created": "false"})

    def test_select_release_refuses_mixed_or_inconsistent_outputs(self) -> None:
        cases = {
            "mixed-pr-release": {"prs-created": "true"},
            "missing-pr-output": {"prs-created": ""},
            "non-root-path": {"paths-released": '[".", "sub"]'},
            "missing-releases-created": {"releases-created": "false"},
            "version-mismatch": {"version": "0.1.1"},
            "sha-mismatch": {"release-sha": OTHER_SHA},
            "noncanonical-tag": {"tag-name": "0.1.0"},
            "zero-release-id": {"release-id": "0"},
            "wrong-app-slug": {"app-slug": "other-app"},
            "missing-root-with-release": {"release-created": "", "releases-created": "true"},
            "root-without-release": {
                "release-created": "",
                "releases-created": "false",
                "paths-released": "[]",
            },
            "unexpected-release-flag": {"release-created": "yes"},
        }
        for name, overrides in cases.items():
            with self.subTest(case=name):
                self.workspace.set_state(base_state())
                result, outputs = self.workspace.invoke(_release_args(**overrides), f"{name}.txt")
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})

    def test_select_release_refuses_draft_tag_and_source_drift(self) -> None:
        def release_state(**fields: object) -> dict[str, object]:
            state = base_state()
            nested_obj(state, "releases", str(RELEASE_ID)).update(fields)
            return state

        def state_with(**updates: object) -> dict[str, object]:
            state = base_state()
            state.update(updates)
            return state

        asset = {
            "id": 1,
            "name": "unexpected.txt",
            "state": "uploaded",
            "size": 1,
            "digest": "sha256:" + "c" * 64,
        }
        cases = {
            "published": release_state(draft=False, published_at="2026-12-21T00:00:00Z"),
            "prerelease": release_state(prerelease=True),
            "published-at": release_state(published_at="2026-12-21T00:00:00Z"),
            "existing-assets": state_with(assets={str(RELEASE_ID): [asset]}),
            "annotated-tag": state_with(tag_refs={TAG: {"type": "tag", "sha": SOURCE_SHA}}),
            "tag-sha": state_with(tag_refs={TAG: {"type": "commit", "sha": OTHER_SHA}}),
            "main-sha": state_with(main_ref={"type": "commit", "sha": OTHER_SHA}),
            "release-id": release_state(id=78),
            "release-tag": release_state(tag_name="v0.2.0"),
        }
        for name, state in cases.items():
            with self.subTest(case=name):
                self.workspace.set_state(state)
                result, outputs = self.workspace.invoke(_release_args(), f"{name}.txt")
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
                self.assertTrue(all(item["method"] == "GET" for item in requests(self.workspace)))


if __name__ == "__main__":
    unittest.main()
