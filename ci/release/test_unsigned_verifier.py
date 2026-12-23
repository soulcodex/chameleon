"""Unsigned release-layout verifier CLI success and refusal tests."""

from __future__ import annotations

import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

from test_archive_fixtures import write_bundle
from test_go_fixtures import archive_name, create_tiny_project
from test_gpg_fixtures import write_marker_gpg
from test_verifier_fixtures import REPO_ROOT, run_verify, write_build_info_captures


class UnsignedReleaseVerifierTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-unsigned-suite-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.project = create_tiny_project(cls.root / "tiny-project")
        cls.version = "0.1.0"
        cls.tag = "v0.1.0"

    def _make_bundle(self, name: str) -> tuple[Path, Path, Path]:
        work = self.root / f"{self._testMethodName}-{name}"
        work.mkdir()
        bundle = work / "bundle"
        write_bundle(bundle, self.project, self.version)
        return work, bundle, work / "cli-tmp"

    def _run_unsigned(
        self,
        bundle: Path,
        cli_tmp: Path,
        *,
        tag: str | None = None,
        sha: str | None = None,
        extra_path: Path | None = None,
    ) -> subprocess.CompletedProcess[str]:
        captures = write_build_info_captures(bundle.parent / "build-info", self.project)
        return run_verify(
            REPO_ROOT,
            [
                "unsigned",
                "--bundle",
                str(bundle),
                "--tag",
                tag or self.tag,
                "--sha",
                sha or self.project.commit,
                "--goroot",
                str(self.project.goroot),
                "--build-info-dir",
                str(captures),
            ],
            tmp_dir=cli_tmp,
            extra_path=extra_path,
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

    def test_unsigned_release_bundle_succeeds_without_gpg(self) -> None:
        work, bundle, cli_tmp = self._make_bundle("valid")
        marker = work / "gpg-invoked"
        fake_bin = work / "fake-bin"
        write_marker_gpg(fake_bin, marker)
        result = self._run_unsigned(bundle, cli_tmp, extra_path=fake_bin)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")
        self.assertEqual(list(cli_tmp.iterdir()), [])
        self.assertFalse(marker.exists())

    def test_unsigned_release_bundle_refuses_wrong_identity(self) -> None:
        _, bundle, cli_tmp = self._make_bundle("identity")
        for name, tag, sha in (
            ("wrong-tag", "v0.2.0", self.project.commit),
            ("noncanonical-tag", "0.1.0", self.project.commit),
            ("wrong-sha", self.tag, "f" * 40),
            ("uppercase-sha", self.tag, self.project.commit.upper()),
        ):
            with self.subTest(case=name):
                result = self._run_unsigned(bundle, cli_tmp, tag=tag, sha=sha)
                self.assert_cli_failed(result, cli_tmp)

    def test_unsigned_release_bundle_refuses_layout_and_byte_defects(self) -> None:
        _, bundle, cli_tmp = self._make_bundle("defects")
        (bundle / "SHA256SUMS.sig").write_bytes(b"unexpected signature\n")
        result = self._run_unsigned(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)
        (bundle / "SHA256SUMS.sig").unlink()

        archive = bundle / archive_name(self.version, "linux", "amd64")
        with archive.open("ab") as handle:
            handle.write(b"x")
        result = self._run_unsigned(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

        signed_result = run_verify(
            REPO_ROOT,
            [
                "bundle",
                "--bundle",
                str(bundle),
                "--tag",
                self.tag,
                "--sha",
                self.project.commit,
                "--goroot",
                str(self.project.goroot),
                "--build-info-dir",
                str(write_build_info_captures(bundle.parent / "build-info", self.project)),
                "--gpg-captures",
                str(cli_tmp / "gpg"),
            ],
            tmp_dir=cli_tmp,
        )
        self.assert_cli_failed(signed_result, cli_tmp)


if __name__ == "__main__":
    unittest.main()
