"""Public CLI policy outcomes for trusted base classification."""

from __future__ import annotations

import io
import os
import shutil
import tempfile
import unittest
from pathlib import Path
from unittest import mock

from release_policy import main
from test_policy_fixtures import (
    AUTH_VALUE,
    FIXTURE_BOT_ID,
    FIXTURE_BOT_LOGIN,
    FIXTURE_CHANGELOG_PATH,
    FIXTURE_INSTALLER_PATH,
    FIXTURE_MANIFEST_PATH,
    IdentitySpec,
    file_record,
    installer_bytes,
    json_response,
    pull_url,
)
from test_policy_harness import (
    PolicyFixture,
    PolicyInvoker,
    PolicyResult,
    first_release_fixture,
    later_release_fixture,
)


class ReleasePolicyClassifierTests(unittest.TestCase):
    def setUp(self) -> None:
        self.tmp_dir = Path(tempfile.mkdtemp(prefix="cv-policy-"))
        self.addCleanup(shutil.rmtree, self.tmp_dir, ignore_errors=True)

    def _run(self, fixture: PolicyFixture) -> PolicyResult:
        return PolicyInvoker(fixture, self.tmp_dir).run()

    def _assert_decision(
        self, fixture: PolicyFixture, expected: str, head_sha: str | None = None
    ) -> None:
        result = self._run(fixture)
        head = fixture.head_commit if head_sha is None else head_sha
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stderr, "")
        self.assertEqual(result.stdout, f"metadata_only={expected} head_sha={head}\n")
        self.assertEqual(result.output, f"metadata_only={expected}\nhead_sha={head}\n")
        self.assertNotIn(AUTH_VALUE, result.stdout + result.stderr + result.output)

    def _assert_policy_failure(self, result: PolicyResult, message: str) -> None:
        self.assertEqual(result.returncode, 1)
        self.assertEqual(result.stdout, "")
        self.assertEqual(result.output, "")
        self.assertIn("release_policy: ", result.stderr)
        self.assertIn(message, result.stderr)
        self.assertNotIn(AUTH_VALUE, result.stderr)

    def test_first_and_later_release_metadata_succeed(self) -> None:
        self._assert_decision(first_release_fixture(), "true")
        self._assert_decision(later_release_fixture(), "true")

    def test_eligibility_rejections_return_full_selection(self) -> None:
        cases = (
            "fork",
            "sender-spoof",
            "author-spoof",
            "wrong-base-branch",
            "wrong-head-branch",
            "closed",
            "wrong-context-repository",
            "other-event",
        )
        for case in cases:
            with self.subTest(case=case):
                fixture = first_release_fixture()
                invoker = PolicyInvoker(fixture, self.tmp_dir)
                invoker.responses = {}
                if case == "fork":
                    fixture.head_repo_id = 100
                    fixture.head_repo_name = "fork/chameleon"
                elif case == "sender-spoof":
                    fixture.sender = IdentitySpec(123, FIXTURE_BOT_LOGIN, "Bot")
                elif case == "author-spoof":
                    fixture.author = IdentitySpec(FIXTURE_BOT_ID, "other[bot]", "Bot")
                elif case == "wrong-base-branch":
                    fixture.base_ref = "develop"
                elif case == "wrong-head-branch":
                    fixture.head_ref = "feature"
                elif case == "closed":
                    fixture.state = "closed"
                elif case == "other-event":
                    invoker.event_name = "push"
                else:
                    invoker.repository = "other/chameleon"
                result = invoker.run()
                self.assertEqual(result.returncode, 0)
                self.assertEqual(result.stderr, "")
                expected = f"metadata_only=false head_sha={fixture.head_commit}\n"
                self.assertEqual(result.stdout, expected)
                self.assertEqual(
                    result.output,
                    f"metadata_only=false\nhead_sha={fixture.head_commit}\n",
                )

    def test_stale_event_head_routes_full_with_event_head(self) -> None:
        fixture = first_release_fixture()
        event_head = "e" * 40
        invoker = PolicyInvoker(fixture, self.tmp_dir)
        invoker.event_payload = fixture.event_payload(head_sha=event_head)
        result = invoker.run()
        self.assertEqual(result.returncode, 0)
        self.assertEqual(result.stdout, f"metadata_only=false head_sha={event_head}\n")
        self.assertEqual(result.output, f"metadata_only=false\nhead_sha={event_head}\n")

    def test_event_api_identity_and_repository_drift_fail(self) -> None:
        fixture = first_release_fixture()
        fixture.repository_id = 100
        fixture.repository_name = "other/chameleon"
        self._assert_policy_failure(self._run(fixture), "repository identity")
        fixture = first_release_fixture()
        fixture.api_author = IdentitySpec(1, "other[bot]", "Bot")
        self._assert_policy_failure(self._run(fixture), "author drifted")

    def test_before_after_pull_drift_fails_without_output(self) -> None:
        fixture = first_release_fixture()
        responses = fixture.responses()
        before = json_response(fixture.pull_payload())
        after = json_response(fixture.pull_payload(head_sha="f" * 40))
        responses[pull_url(fixture.number)] = [before, after]
        invoker = PolicyInvoker(fixture, self.tmp_dir)
        invoker.responses = responses
        self._assert_policy_failure(invoker.run(), "drifted during policy reads")

    def test_file_count_cap_mismatch_and_duplicates_fail_closed(self) -> None:
        fixture = first_release_fixture()
        fixture.changed_files = 3000
        self._assert_policy_failure(self._run(fixture), "API cap")
        fixture = first_release_fixture()
        fixture.changed_files = len(fixture.changed) + 1
        self._assert_policy_failure(self._run(fixture), "files count")
        fixture = first_release_fixture()
        fixture.event_changed_files = len(fixture.changed) + 1
        self._assert_policy_failure(self._run(fixture), "changed_files does not match event")
        fixture = first_release_fixture()
        fixture.changed.append(fixture.changed[0])
        self._assert_policy_failure(self._run(fixture), "duplicate path")

    def test_content_path_and_mode_shortcuts_return_full_selection(self) -> None:
        fixture = first_release_fixture()
        fixture.changed.append(file_record("internal/x.go", "added", b"package x\n"))
        self._assert_decision(fixture, "false")
        fixture = first_release_fixture()
        fixture.changed[1] = file_record(
            FIXTURE_CHANGELOG_PATH,
            "renamed",
            fixture.head_files[FIXTURE_CHANGELOG_PATH][0],
            "OLD.md",
        )
        self._assert_decision(fixture, "false")
        base = {
            FIXTURE_MANIFEST_PATH: (b"{}\n", "100644"),
            FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "100644"),
        }
        normal = {
            FIXTURE_MANIFEST_PATH: (b'{".": "0.1.0"}\n', "100644"),
            FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "100644"),
            FIXTURE_CHANGELOG_PATH: (b"# Changelog\n", "100644"),
        }
        cases = (
            ("manifest-mode", {**normal, FIXTURE_MANIFEST_PATH: (b'{".": "0.1.0"}\n', "100755")}),
            ("changelog-mode", {**normal, FIXTURE_CHANGELOG_PATH: (b"# Changelog\n", "100755")}),
            ("changelog-link", {**normal, FIXTURE_CHANGELOG_PATH: (b"# Changelog\n", "120000")}),
            (
                "install-mode",
                {**normal, FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "100755")},
            ),
            (
                "install-link",
                {**normal, FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "120000")},
            ),
            (
                "install-submodule",
                {**normal, FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "160000")},
            ),
        )
        for name, head in cases:
            with self.subTest(case=name):
                self._assert_decision(PolicyFixture(base, head), "false")

    def test_installer_and_manifest_content_shortcuts_return_full_selection(self) -> None:
        base = {
            FIXTURE_MANIFEST_PATH: (b"{}\n", "100644"),
            FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "100644"),
        }
        head = {
            FIXTURE_MANIFEST_PATH: (b'{".": "0.1.0"}\n', "100644"),
            FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0") + b"# drift\n", "100644"),
            FIXTURE_CHANGELOG_PATH: (b"# Changelog\n", "100644"),
        }
        self._assert_decision(PolicyFixture(base, head), "false")
        wrong_literal = {
            **head,
            FIXTURE_INSTALLER_PATH: (installer_bytes("0.0.9"), "100644"),
        }
        self._assert_decision(PolicyFixture(base, wrong_literal), "false")
        cases = (
            b'{".": "0.1.0", ".": "0.1.0"}\n',
            b'{".": "0.1.0", "pkg": "0.1.0"}\n',
            b'{".": "v0.1.0"}\n',
            b"not json\n",
        )
        for manifest in cases:
            with self.subTest(manifest=manifest):
                head_case = {
                    **head,
                    FIXTURE_MANIFEST_PATH: (manifest, "100644"),
                    FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "100644"),
                }
                self._assert_decision(PolicyFixture(base, head_case), "false")
        later_base = {
            FIXTURE_MANIFEST_PATH: (b'{".": "0.1.0"}\n', "100644"),
            FIXTURE_INSTALLER_PATH: (installer_bytes("0.1.0"), "100644"),
        }
        later_head = {
            FIXTURE_MANIFEST_PATH: (b'{".": "0.0.9"}\n', "100644"),
            FIXTURE_INSTALLER_PATH: (installer_bytes("0.0.9"), "100644"),
            FIXTURE_CHANGELOG_PATH: (b"# Changelog\n", "100644"),
        }
        self._assert_decision(PolicyFixture(later_base, later_head), "false")

    def test_hidden_tree_change_without_file_record_fails_closed(self) -> None:
        base = {
            FIXTURE_MANIFEST_PATH: (b"{}\n", "100644"),
            "install.sh": (installer_bytes("0.1.0"), "100644"),
        }
        head = {
            FIXTURE_MANIFEST_PATH: (b'{".": "0.1.0"}\n', "100644"),
            "install.sh": (installer_bytes("0.1.0"), "100644"),
            FIXTURE_CHANGELOG_PATH: (b"# Changelog\n", "100644"),
            "internal/x.go": (b"package x\n", "100644"),
        }
        fixture = PolicyFixture(base, head)
        fixture.changed = [
            record for record in fixture.changed if record["filename"] != "internal/x.go"
        ]
        self._assert_policy_failure(self._run(fixture), "commit trees")

    def test_cli_help_missing_token_and_malformed_event(self) -> None:
        help_stdout = io.StringIO()
        with mock.patch("sys.stdout", help_stdout), self.assertRaises(SystemExit) as help_exit:
            main(["--help"])
        self.assertEqual(help_exit.exception.code, 0)
        self.assertIn("usage: release_policy.py", help_stdout.getvalue())
        event_path = self.tmp_dir / "event.json"
        event_path.write_text("{}", encoding="utf-8")
        output_path = self.tmp_dir / "missing-token-output.txt"
        arguments = [
            "--event",
            str(event_path),
            "--event-name",
            "pull_request",
            "--repository",
            "soulcodex/chameleon",
            "--output",
            str(output_path),
        ]
        stdout = io.StringIO()
        stderr = io.StringIO()
        with (
            mock.patch.dict(os.environ, {"GITHUB_TOKEN": ""}),
            mock.patch("sys.stdout", stdout),
            mock.patch("sys.stderr", stderr),
        ):
            self.assertEqual(main(arguments), 1)
        self.assertEqual(stdout.getvalue(), "")
        self.assertIn("GITHUB_TOKEN", stderr.getvalue())
        self.assertFalse(output_path.exists())
        fixture = first_release_fixture()
        invoker = PolicyInvoker(fixture, self.tmp_dir)
        invoker.event_payload = {"bad": "event"}
        result = invoker.run()
        self.assertEqual(result.returncode, 1)
        self.assertEqual(result.output, "")
        self.assertIn("release_policy: ", result.stderr)


if __name__ == "__main__":
    unittest.main()
