"""Archive member-safety and attribution regression command tests."""

from __future__ import annotations

import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

from test_archive_fixtures import (
    GENERATED_MEMBER,
    Member,
    MemberBuilder,
    write_bundle,
)
from test_go_fixtures import create_tiny_project
from test_verifier_fixtures import REPO_ROOT, run_verify, write_build_info_captures

BOUNDARY_TARGET = ("linux", "amd64")
ATTRIBUTION_TARGET = ("darwin", "amd64")


def _append_member_builder(entry: Member) -> MemberBuilder:
    def mutate(target: tuple[str, str], members: list[Member]) -> list[Member]:
        if target != BOUNDARY_TARGET:
            return members
        return [*members, entry]

    return mutate


def _without_member_builder(name: str) -> MemberBuilder:
    def mutate(target: tuple[str, str], members: list[Member]) -> list[Member]:
        if target != ATTRIBUTION_TARGET:
            return members
        return [member for member in members if member[0] != name]

    return mutate


def _replace_member_builder(name: str, payload: bytes) -> MemberBuilder:
    def mutate(target: tuple[str, str], members: list[Member]) -> list[Member]:
        if target != ATTRIBUTION_TARGET:
            return members
        return [
            (member_name, kind, payload if member_name == name else old_payload)
            for member_name, kind, old_payload in members
        ]

    return mutate


class ArchiveValidationTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-archive-tests-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.project = create_tiny_project(cls.root / "tiny-project")
        cls.version = f"0.0.0-SNAPSHOT-{cls.project.commit[:7]}"

    def _make_bundle(
        self,
        name: str,
        member_builder: MemberBuilder | None = None,
    ) -> tuple[Path, Path, Path]:
        work = self.root / f"{self._testMethodName}-{name}"
        work.mkdir()
        bundle = work / "bundle"
        write_bundle(
            bundle,
            self.project,
            self.version,
            member_builder=member_builder,
        )
        return work, bundle, work / "cli-tmp"

    def _run_snapshot(
        self,
        bundle: Path,
        cli_tmp: Path,
    ) -> subprocess.CompletedProcess[str]:
        captures = write_build_info_captures(
            bundle.parent.parent / f"build-info-{bundle.parent.name}", self.project
        )
        return run_verify(
            REPO_ROOT,
            [
                "snapshot",
                "--bundle",
                str(bundle),
                "--version",
                self.version,
                "--sha",
                self.project.commit,
                "--goroot",
                str(self.project.goroot),
                "--build-info-dir",
                str(captures),
            ],
            tmp_dir=cli_tmp,
        )

    def assert_cli_failed(
        self,
        result: subprocess.CompletedProcess[str],
        cli_tmp: Path,
    ) -> None:
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip(), "expected a stderr diagnostic")
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(list(cli_tmp.iterdir()), [])

    def _assert_boundary_case(self, name: str, entry: Member) -> None:
        work, bundle, cli_tmp = self._make_bundle(
            name,
            member_builder=_append_member_builder(entry),
        )
        sentinel = work / "sentinel.txt"
        sentinel.write_bytes(b"protected sentinel\n")
        bundle_before = sorted(path.name for path in bundle.iterdir())
        result = self._run_snapshot(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)
        self.assertEqual(sentinel.read_bytes(), b"protected sentinel\n")
        self.assertEqual(
            sorted(path.name for path in work.iterdir()),
            ["bundle", "cli-home", "cli-tmp", "sentinel.txt"],
        )
        self.assertEqual(sorted(path.name for path in bundle.iterdir()), bundle_before)

    def test_archive_boundary_rejects_unsafe_members_without_escape(self) -> None:
        work = self.root / "sentinel-anchor"
        work.mkdir()
        sentinel = work / "sentinel.txt"
        sentinel.write_bytes(b"protected sentinel\n")
        entries: tuple[tuple[str, Member], ...] = (
            ("traversal", ("../sentinel.txt", "file", b"OVERWRITTEN\n")),
            ("absolute", (str(sentinel), "file", b"OVERWRITTEN\n")),
            ("non-canonical", ("./LICENSE", "file", b"OVERWRITTEN\n")),
            (
                "symlink",
                ("third_party/licenses/example.test/escape", "symlink", b"/etc/passwd"),
            ),
            ("special-fifo", ("third_party/licenses/example.test/fifo", "fifo", b"")),
            ("duplicate", ("LICENSE", "file", b"duplicate license\n")),
        )
        for name, entry in entries:
            with self.subTest(case=name):
                self._assert_boundary_case(name, entry)
                self.assertEqual(sentinel.read_bytes(), b"protected sentinel\n")

    def test_archive_attribution_and_payload_regressions_fail(self) -> None:
        builders: tuple[tuple[str, MemberBuilder], ...] = (
            ("missing-project-notice", _without_member_builder("NOTICE")),
            (
                "modified-project-license",
                _replace_member_builder("LICENSE", b"tampered project license\n"),
            ),
            ("missing-go-patents", _without_member_builder("third_party/licenses/go/PATENTS")),
            (
                "obsolete-license-mit",
                _append_member_builder(("LICENSE-MIT", "file", b"MIT text\n")),
            ),
            ("missing-generated-payload", _without_member_builder(GENERATED_MEMBER)),
            ("empty-generated-payload", _replace_member_builder(GENERATED_MEMBER, b"")),
        )
        for name, builder in builders:
            with self.subTest(case=name):
                _, bundle, cli_tmp = self._make_bundle(name, member_builder=builder)
                result = self._run_snapshot(bundle, cli_tmp)
                self.assert_cli_failed(result, cli_tmp)


if __name__ == "__main__":
    unittest.main()
