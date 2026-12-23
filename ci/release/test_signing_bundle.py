"""Synthetic signing byte-preservation and six-file signed-bundle tests."""

from __future__ import annotations

import io
import os
import shutil
import subprocess
import sys
import tempfile
import unittest
from contextlib import redirect_stderr, redirect_stdout
from pathlib import Path
from unittest import mock

import verify
from test_archive_fixtures import write_bundle
from test_go_fixtures import create_tiny_project, file_sha256
from test_gpg_fixtures import create_ephemeral_identity, sign_manifest
from test_process_fixtures import base_env, run_text_process
from test_verifier_fixtures import (
    RELEASE_DIR,
    cli_env,
    create_attribution_source,
    patched_trust_inputs,
)

LANE_CLI = RELEASE_DIR / "release_lane.py"
FIVE_NAMES = (
    "SHA256SUMS",
    "chameleon_0.1.0_darwin_amd64.tar.gz",
    "chameleon_0.1.0_darwin_arm64.tar.gz",
    "chameleon_0.1.0_linux_amd64.tar.gz",
    "chameleon_0.1.0_linux_arm64.tar.gz",
)


def _run_lane(workspace: Path, arguments: list[str]) -> subprocess.CompletedProcess[str]:
    env = base_env(workspace)
    env["PYTHONDONTWRITEBYTECODE"] = "1"
    env["LC_ALL"] = "C"
    env["LANG"] = "C"
    return run_text_process(
        [sys.executable, "-B", str(LANE_CLI), *arguments],
        env,
        workspace,
    )


def _hash_bundle(directory: Path) -> dict[str, str]:
    return {path.name: file_sha256(path) for path in sorted(directory.iterdir())}


def _bind_unsigned(
    work: Path, dist: Path, unsigned_dir: Path, commit: str
) -> subprocess.CompletedProcess[str]:
    return _run_lane(
        work,
        [
            "bind-unsigned",
            "--dist",
            str(dist),
            "--output-dir",
            str(unsigned_dir),
            "--tag",
            "v0.1.0",
            "--sha",
            commit,
            "--release-id",
            "77",
            "--repository-id",
            "1169489663",
            "--run-id",
            "9001",
            "--run-attempt",
            "2",
            "--outputs",
            str(work / "unsigned.txt"),
        ],
    )


class SignedBundlePreservationTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-signing-bundle-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.project = create_tiny_project(cls.root / "tiny-project")
        cls.identity = create_ephemeral_identity()
        cls.addClassCleanup(cls.identity.cleanup)
        cls.source = create_attribution_source(cls.root / "synthetic-source")
        cls.certificate = cls.root / "public.asc"
        cls.certificate.write_bytes(cls.identity.public_key)

    def test_signing_preserves_five_unsigned_files_and_verifies_six_file_bundle(self) -> None:
        work = self.root / self._testMethodName
        work.mkdir()
        dist = work / "dist"
        write_bundle(dist, self.project, "0.1.0", source_root=self.source)
        unsigned_dir = work / "unsigned-artifact"
        bind_unsigned = _bind_unsigned(work, dist, unsigned_dir, self.project.commit)
        self.assertEqual(bind_unsigned.returncode, 0, bind_unsigned.stderr)
        unsigned_bundle = unsigned_dir / "bundle"
        before = _hash_bundle(unsigned_bundle)
        self.assertEqual(set(before), set(FIVE_NAMES))
        signature = work / "SHA256SUMS.sig"
        sign_manifest(
            self.identity,
            unsigned_bundle / "SHA256SUMS",
            signature,
        )
        self.assertEqual(_hash_bundle(unsigned_bundle), before)
        signed_dir = work / "signed-artifact"
        bind_signed = _run_lane(
            work,
            [
                "bind-signed",
                "--unsigned-artifact-dir",
                str(unsigned_dir),
                "--signature",
                str(signature),
                "--output-dir",
                str(signed_dir),
                "--unsigned-artifact-id",
                "450",
                "--unsigned-artifact-digest",
                "sha256:" + "b" * 64,
                "--run-id",
                "9001",
                "--run-attempt",
                "2",
                "--outputs",
                str(work / "signed.txt"),
            ],
        )
        self.assertEqual(bind_signed.returncode, 0, bind_signed.stderr)
        after = _hash_bundle(signed_dir / "bundle")
        self.assertEqual(set(after), set(FIVE_NAMES) | {"SHA256SUMS.sig"})
        for name in FIVE_NAMES:
            self.assertEqual(after[name], before[name])
        cli_tmp = work / "cli-tmp"
        cli_tmp.mkdir()
        env = cli_env(cli_tmp)
        stdout = io.StringIO()
        stderr = io.StringIO()
        arguments = [
            "bundle",
            "--bundle",
            str(signed_dir / "bundle"),
            "--tag",
            "v0.1.0",
            "--sha",
            self.project.commit,
        ]
        with (
            patched_trust_inputs(
                primary=self.identity.primary,
                subkey=self.identity.subkey,
                public_key=self.identity.public_key,
                trust_anchor_path=self.certificate,
                source_root=self.source,
            ),
            mock.patch.dict(os.environ, env, clear=True),
            redirect_stdout(stdout),
            redirect_stderr(stderr),
        ):
            code = verify.main(arguments)
        self.assertEqual(code, 0, stderr.getvalue())
        self.assertEqual(stderr.getvalue(), "")


if __name__ == "__main__":
    unittest.main()
