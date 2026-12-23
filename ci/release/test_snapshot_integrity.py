"""Snapshot bundle identity, integrity, layout, and manifest command tests."""

from __future__ import annotations

import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

from test_archive_fixtures import (
    Member,
    MemberBuilder,
    read_checksum_lines,
    write_bundle,
    write_checksum_lines,
)
from test_go_fixtures import TinyProject, archive_name, create_tiny_project
from test_verifier_fixtures import REPO_ROOT, run_verify, write_build_info_captures


def _swap_binary_builder(project: TinyProject) -> MemberBuilder:
    def mutate(target: tuple[str, str], members: list[Member]) -> list[Member]:
        if target != ("linux", "amd64"):
            return members
        wrong_binary = project.binaries[("darwin", "amd64")].read_bytes()
        return [
            (name, kind, wrong_binary if name == "chameleon" else payload)
            for name, kind, payload in members
        ]

    return mutate


class SnapshotBundleTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-bundle-tests-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.project = create_tiny_project(cls.root / "tiny-project")
        cls.version = f"0.0.0-SNAPSHOT-{cls.project.commit[:7]}"

    def _make_bundle(
        self,
        name: str,
        *,
        version: str | None = None,
        member_builder: MemberBuilder | None = None,
    ) -> tuple[Path, Path, Path]:
        work = self.root / f"{self._testMethodName}-{name}"
        work.mkdir()
        bundle = work / "bundle"
        write_bundle(
            bundle,
            self.project,
            version or self.version,
            member_builder=member_builder,
        )
        return work, bundle, work / "cli-tmp"

    def _run_snapshot(
        self,
        bundle: Path,
        cli_tmp: Path,
        *,
        version: str | None = None,
        sha: str | None = None,
        source_root: Path = REPO_ROOT,
    ) -> subprocess.CompletedProcess[str]:
        captures = write_build_info_captures(bundle.parent / "build-info", self.project)
        return run_verify(
            source_root,
            [
                "snapshot",
                "--bundle",
                str(bundle),
                "--version",
                version or self.version,
                "--sha",
                sha or self.project.commit,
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

    def test_valid_snapshot_bundle_succeeds(self) -> None:
        _, bundle, cli_tmp = self._make_bundle("valid")
        result = self._run_snapshot(bundle, cli_tmp)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")
        self.assertEqual(list(cli_tmp.iterdir()), [])

    def test_snapshot_rejects_wrong_source_and_target(self) -> None:
        other_sha = "f" * 40
        other_version = f"0.0.0-SNAPSHOT-{other_sha[:7]}"
        _, bundle, cli_tmp = self._make_bundle("wrong-source", version=other_version)
        result = self._run_snapshot(
            bundle,
            cli_tmp,
            version=other_version,
            sha=other_sha,
        )
        self.assert_cli_failed(result, cli_tmp)

        builder = _swap_binary_builder(self.project)
        _, bundle, cli_tmp = self._make_bundle("wrong-target", member_builder=builder)
        result = self._run_snapshot(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

    def test_snapshot_rejects_changed_archive_bytes(self) -> None:
        _, bundle, cli_tmp = self._make_bundle("changed-bytes")
        archive = bundle / archive_name(self.version, "linux", "arm64")
        with archive.open("ab") as handle:
            handle.write(b"x")
        result = self._run_snapshot(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

    def test_snapshot_rejects_layout_defects(self) -> None:
        cases: dict[str, tuple[Path, Path, Path]] = {}

        work, bundle, cli_tmp = self._make_bundle("missing-archive")
        (bundle / archive_name(self.version, "linux", "amd64")).unlink()
        cases["missing-archive"] = (work, bundle, cli_tmp)

        work, bundle, cli_tmp = self._make_bundle("extra-entry")
        (bundle / "SHA256SUMS.sig").write_bytes(b"unexpected\n")
        cases["extra-entry"] = (work, bundle, cli_tmp)

        work, bundle, cli_tmp = self._make_bundle("symlink-asset")
        target_name = archive_name(self.version, "darwin", "arm64")
        real_archive = work / "real-archive.tar.gz"
        (bundle / target_name).rename(real_archive)
        os.symlink(real_archive, bundle / target_name)
        cases["symlink-asset"] = (work, bundle, cli_tmp)

        for name, (_, bundle, cli_tmp) in cases.items():
            with self.subTest(case=name):
                result = self._run_snapshot(bundle, cli_tmp)
                self.assert_cli_failed(result, cli_tmp)

    def test_snapshot_rejects_manifest_defects(self) -> None:
        cases: dict[str, tuple[Path, Path]] = {}

        _, bundle, cli_tmp = self._make_bundle("duplicate-row")
        lines = read_checksum_lines(bundle)
        lines.append(lines[0])
        write_checksum_lines(bundle, lines)
        cases["duplicate-row"] = (bundle, cli_tmp)

        _, bundle, cli_tmp = self._make_bundle("malformed-row")
        lines = read_checksum_lines(bundle)
        digest, name = lines[0].split("  ", 1)
        lines[0] = f"{digest.upper()}  {name}"
        write_checksum_lines(bundle, lines)
        cases["malformed-row"] = (bundle, cli_tmp)

        _, bundle, cli_tmp = self._make_bundle("missing-row")
        lines = read_checksum_lines(bundle)
        write_checksum_lines(bundle, lines[:-1])
        cases["missing-row"] = (bundle, cli_tmp)

        for name, (bundle, cli_tmp) in cases.items():
            with self.subTest(case=name):
                result = self._run_snapshot(bundle, cli_tmp)
                self.assert_cli_failed(result, cli_tmp)

    def test_cli_identity_arguments_must_be_canonical(self) -> None:
        _, bundle, cli_tmp = self._make_bundle("identity")
        bad_versions = (
            self.version.replace(self.project.commit[:7], "0000000"),
            f"1.2.3-SNAPSHOT-{self.project.commit[:7]}",
        )
        for index, version in enumerate(bad_versions):
            with self.subTest(case=f"snapshot-version-{index}"):
                result = self._run_snapshot(bundle, cli_tmp, version=version)
                self.assert_cli_failed(result, cli_tmp)
        for sha in (self.project.commit.upper(), self.project.commit[:12]):
            with self.subTest(case="snapshot-sha"):
                result = self._run_snapshot(bundle, cli_tmp, sha=sha)
                self.assert_cli_failed(result, cli_tmp)
        for tag in ("0.1.0", "v01.2.3"):
            with self.subTest(case=f"bundle-tag-{tag}"):
                captures = write_build_info_captures(bundle.parent / "build-info", self.project)
                result = run_verify(
                    REPO_ROOT,
                    [
                        "bundle",
                        "--bundle",
                        str(bundle),
                        "--tag",
                        tag,
                        "--sha",
                        self.project.commit,
                        "--goroot",
                        str(self.project.goroot),
                        "--build-info-dir",
                        str(captures),
                        "--gpg-captures",
                        str(cli_tmp / "gpg"),
                    ],
                    tmp_dir=cli_tmp,
                )
                self.assert_cli_failed(result, cli_tmp)


if __name__ == "__main__":
    unittest.main()
