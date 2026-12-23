"""Public retained-release retry behavior for signed-family consumption."""

from __future__ import annotations

import io
import os
import shutil
import stat
import subprocess
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path
from unittest import mock

import verify
from test_go_fixtures import create_tiny_project
from test_gpg_fixtures import create_ephemeral_identity
from test_homebrew_fixtures import (
    FIXED_MTIME_NS,
    SENTINEL_BYTES,
    SENTINEL_MODE,
    HomebrewFixture,
    create_tap,
    freeze_mtime,
    read_outputs,
)
from test_verifier_fixtures import (
    cli_env,
    patched_trust_inputs,
    write_build_info_captures,
    write_gpg_captures,
)


class HomebrewRetainedReleaseRetryTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-retry-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        project = create_tiny_project(cls.root / "tiny-project")
        identity = create_ephemeral_identity()
        cls.addClassCleanup(identity.cleanup)
        cls.cli = HomebrewFixture(cls.root, project, identity)

    def _verify_bundle(self, bundle: Path, tmp_dir: Path) -> subprocess.CompletedProcess[str]:
        captures = tmp_dir.parent / f"verify-captures-{tmp_dir.name}"
        gpg_captures = captures / "gpg"
        write_gpg_captures(
            gpg_captures,
            self.cli.identity,
            bundle / "SHA256SUMS",
            bundle / "SHA256SUMS.sig",
        )
        build_info = write_build_info_captures(captures / "build-info", self.cli.project)
        arguments = [
            "bundle",
            "--bundle",
            str(bundle),
            "--tag",
            "v0.1.0",
            "--sha",
            self.cli.project.commit,
            "--goroot",
            str(self.cli.project.goroot),
            "--build-info-dir",
            str(build_info),
            "--gpg-captures",
            str(gpg_captures),
        ]
        tmp_dir.mkdir(parents=True, exist_ok=True)
        env = cli_env(tmp_dir)
        stdout = io.StringIO()
        stderr = io.StringIO()
        with (
            patched_trust_inputs(
                primary=self.cli.identity.primary,
                subkey=self.cli.identity.subkey,
                public_key=self.cli.identity.public_key,
                trust_anchor_path=self.cli.certificate,
                source_root=self.cli.source,
            ),
            mock.patch.dict(os.environ, env, clear=True),
            redirect_stdout(stdout),
            redirect_stderr(stderr),
        ):
            code = verify.main(arguments)
        return subprocess.CompletedProcess(arguments, code, stdout.getvalue(), stderr.getvalue())

    def test_retained_family_retry_succeeds_while_complete_verifier_rejects_notice_drift(
        self,
    ) -> None:
        work = self.cli.work("retained-retry")
        tap, sentinel = create_tap(work / "tap")
        bundle = self.cli.bundle(work / "retained-bundle", "0.1.0")
        verify_before = self._verify_bundle(bundle, work / "verify-before")
        self.assertEqual(verify_before.returncode, 0, verify_before.stderr)
        self.assertEqual(verify_before.stderr, "")
        created = self.cli.invoke(work, bundle, "v0.1.0", tap, work / "create.txt")
        self.assertEqual(created.returncode, 0, created.stderr)
        self.assertEqual(
            read_outputs(work / "create.txt"),
            self.cli.expected_outputs("created", "0.1.0", "v0.1.0"),
        )
        formula = tap / "Formula" / "chameleon.rb"
        freeze_mtime(formula)
        before_bytes = formula.read_bytes()
        before_stat = formula.stat()
        notice = self.cli.source / "NOTICE"
        original_notice = notice.read_bytes()
        notice.write_bytes(original_notice + b"\nRetained-release current-main amendment.\n")
        self.assertNotEqual(notice.read_bytes(), original_notice)
        retry = self.cli.invoke(work, bundle, "v0.1.0", tap, work / "retry.txt")
        self.assertEqual(retry.returncode, 0, retry.stderr)
        self.assertEqual(retry.stderr, "")
        self.assertEqual(
            read_outputs(work / "retry.txt"),
            self.cli.expected_outputs("unchanged", "0.1.0", "v0.1.0"),
        )
        self.assertEqual(formula.read_bytes(), before_bytes)
        retry_stat = formula.stat()
        self.assertEqual(retry_stat.st_mtime_ns, FIXED_MTIME_NS)
        self.assertEqual(retry_stat.st_ino, before_stat.st_ino)
        self.assertEqual(stat.S_IMODE(retry_stat.st_mode), 0o644)
        self.assertEqual(sentinel.read_bytes(), SENTINEL_BYTES)
        self.assertEqual(stat.S_IMODE(sentinel.stat().st_mode), SENTINEL_MODE)
        self.assertEqual(
            sorted(path.relative_to(tap).as_posix() for path in tap.rglob("*")),
            ["Formula", "Formula/chameleon.rb", "sentinel.txt"],
        )
        verify_after = self._verify_bundle(bundle, work / "verify-after")
        self.assertEqual(verify_after.returncode, 1)
        self.assertIn(
            "archive member does not match current project attribution: NOTICE",
            verify_after.stderr,
        )
        self.assertNotIn("Traceback", verify_after.stderr)
        self.assertEqual(verify_after.stdout, "")


if __name__ == "__main__":
    unittest.main()
