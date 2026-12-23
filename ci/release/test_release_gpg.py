"""Trust-anchor, detached-signature, and GPG-status command tests."""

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

import release_gpg
import verify
from test_archive_fixtures import read_checksum_lines, write_bundle, write_checksum_lines
from test_go_fixtures import archive_name, create_tiny_project
from test_gpg_fixtures import (
    EphemeralIdentity,
    create_ephemeral_identity,
    gpg_temp_directories,
    sign_manifest,
    write_fake_gpg,
    write_marker_gpg,
)
from test_process_fixtures import require_tool, run_text_process
from test_verifier_fixtures import (
    RELEASE_DIR,
    REPO_ROOT,
    cli_env,
    create_attribution_source,
    patched_trust_inputs,
)


class SignedBundleTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-signed-suite-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.project = create_tiny_project(cls.root / "tiny-project")
        cls.identity = create_ephemeral_identity()
        cls.addClassCleanup(cls.identity.cleanup)
        cls.source = create_attribution_source(cls.root / "synthetic-source")
        cls.certificate = cls.root / "public.asc"
        cls.certificate.write_bytes(cls.identity.public_key)

    def _make_signed_bundle(
        self,
        name: str,
        *,
        identity: EphemeralIdentity | None = None,
        signing_fingerprint: str | None = None,
    ) -> tuple[Path, Path, Path]:
        work = self.root / f"{self._testMethodName}-{name}"
        work.mkdir()
        bundle = work / "bundle"
        write_bundle(bundle, self.project, "0.1.0", source_root=self.source)
        sign_manifest(
            identity or self.identity,
            bundle / "SHA256SUMS",
            bundle / "SHA256SUMS.sig",
            signing_fingerprint,
        )
        return work, bundle, work / "cli-tmp"

    def _run_bundle(
        self,
        bundle: Path,
        cli_tmp: Path,
        *,
        extra_path: Path | None = None,
    ) -> subprocess.CompletedProcess[str]:
        cli_tmp.mkdir(parents=True, exist_ok=True)
        env = cli_env(cli_tmp, extra_path)
        stdout = io.StringIO()
        stderr = io.StringIO()
        arguments = [
            "bundle",
            "--bundle",
            str(bundle),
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
        return subprocess.CompletedProcess(arguments, code, stdout.getvalue(), stderr.getvalue())

    def assert_cli_failed(
        self,
        result: subprocess.CompletedProcess[str],
        cli_tmp: Path,
    ) -> None:
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip(), "expected a stderr diagnostic")
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(list(cli_tmp.iterdir()), [])
        self.assertFalse((cli_tmp.parent / "inherited-owner-gnupg").exists())
        self.assertEqual(gpg_temp_directories(), [])

    def test_real_trust_anchor_validates_in_isolated_gpg(self) -> None:
        work = self.root / self._testMethodName
        work.mkdir()
        cli_tmp = work / "tmp"
        cli_tmp.mkdir()
        inherited_home = work / "inherited-owner-gnupg"
        env = {
            "PATH": require_tool("python3").rsplit("/", 1)[0] + ":/usr/bin:/bin",
            "HOME": str(work / "home"),
            "TMPDIR": str(cli_tmp),
            "PYTHONPATH": str(RELEASE_DIR),
            "PYTHONDONTWRITEBYTECODE": "1",
            "LC_ALL": "C",
            "LANG": "C",
            "GNUPGHOME": str(inherited_home),
        }
        result = run_text_process(
            [
                sys.executable,
                "-B",
                "-c",
                "import release_gpg; release_gpg.validate_trust_anchor()",
            ],
            env,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(list(cli_tmp.iterdir()), [])
        self.assertFalse(inherited_home.exists())
        self.assertEqual(gpg_temp_directories(), [])

    def test_wrong_public_certificate_is_rejected_before_gpg(self) -> None:
        work = self.root / self._testMethodName
        work.mkdir()
        original_certificate = (REPO_ROOT / "release" / "public.asc").read_bytes()
        certificate = work / "public.asc"
        certificate.write_bytes(original_certificate + b"\n")
        source = create_attribution_source(work / "source")
        bundle = work / "bundle"
        write_bundle(bundle, self.project, "0.1.0", source_root=source)
        (bundle / "SHA256SUMS.sig").write_bytes(b"unused signature\n")
        marker = work / "gpg-invoked"
        fake_bin = work / "fake-bin"
        write_marker_gpg(fake_bin, marker)
        cli_tmp = work / "cli-tmp"
        cli_tmp.mkdir()
        env = cli_env(cli_tmp, fake_bin)
        stdout = io.StringIO()
        stderr = io.StringIO()
        arguments = [
            "bundle",
            "--bundle",
            str(bundle),
            "--tag",
            "v0.1.0",
            "--sha",
            self.project.commit,
        ]
        with (
            patched_trust_inputs(
                primary=release_gpg.EXPECTED_PRIMARY_FINGERPRINT,
                subkey=release_gpg.EXPECTED_SIGNING_SUBKEY_FINGERPRINT,
                public_key=original_certificate,
                trust_anchor_path=certificate,
                source_root=source,
            ),
            mock.patch.dict(os.environ, env, clear=True),
            redirect_stdout(stdout),
            redirect_stderr(stderr),
        ):
            code = verify.main(arguments)
        result = subprocess.CompletedProcess(arguments, code, stdout.getvalue(), stderr.getvalue())
        self.assert_cli_failed(result, cli_tmp)
        self.assertFalse(marker.exists())
        self.assertIn("SHA256", result.stderr)

    def test_synthetic_signed_bundle_succeeds(self) -> None:
        _, bundle, cli_tmp = self._make_signed_bundle("valid")
        result = self._run_bundle(bundle, cli_tmp)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")
        self.assertEqual(list(cli_tmp.iterdir()), [])
        self.assertFalse((cli_tmp.parent / "inherited-owner-gnupg").exists())
        self.assertEqual(gpg_temp_directories(), [])

    def test_signed_bundle_rejects_changed_manifest(self) -> None:
        _, bundle, cli_tmp = self._make_signed_bundle("changed-manifest")
        lines = read_checksum_lines(bundle)
        digest, name = lines[0].split("  ", 1)
        replacement = "0" if digest[0] != "0" else "1"
        lines[0] = f"{replacement}{digest[1:]}  {name}"
        write_checksum_lines(bundle, lines)
        result = self._run_bundle(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_changed_archive(self) -> None:
        _, bundle, cli_tmp = self._make_signed_bundle("changed-archive")
        archive = bundle / archive_name("0.1.0", "darwin", "amd64")
        with archive.open("ab") as handle:
            handle.write(b"x")
        result = self._run_bundle(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_missing_signature(self) -> None:
        _, bundle, cli_tmp = self._make_signed_bundle("missing-signature")
        (bundle / "SHA256SUMS.sig").unlink()
        result = self._run_bundle(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_primary_signer(self) -> None:
        _, bundle, cli_tmp = self._make_signed_bundle(
            "primary-signer",
            signing_fingerprint=self.identity.primary,
        )
        result = self._run_bundle(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_unrelated_signer(self) -> None:
        other_identity = create_ephemeral_identity()
        try:
            _, bundle, cli_tmp = self._make_signed_bundle(
                "unrelated-signer",
                identity=other_identity,
            )
            result = self._run_bundle(bundle, cli_tmp)
            self.assert_cli_failed(result, cli_tmp)
        finally:
            other_identity.cleanup()

    def test_gpg_status_and_exit_failures_never_succeed(self) -> None:
        _, bundle, _ = self._make_signed_bundle("statuses")
        real_gpg = require_tool("gpg")
        valid_validsig = (
            f"[GNUPG:] VALIDSIG {self.identity.subkey} 2026-01-01 1767225600 "
            f"0 4 0 22 8 00 {self.identity.primary}"
        )
        cases = {
            "missing-validsig": (
                ["[GNUPG:] NEWSIG", "[GNUPG:] GOODSIG 0000000000000000 Test"],
                0,
            ),
            "duplicate-validsig": ([valid_validsig, valid_validsig], 0),
            "nonzero-gpg": ([valid_validsig], 2),
            "expired-status": (
                [valid_validsig, "[GNUPG:] EXPKEYSIG 0000000000000000 Test"],
                0,
            ),
            "revoked-status": (
                [valid_validsig, "[GNUPG:] REVKEYSIG 0000000000000000 Test"],
                0,
            ),
        }
        for name, (lines, exit_code) in cases.items():
            with self.subTest(case=name):
                work = self.root / f"{self._testMethodName}-{name}"
                work.mkdir()
                fake_bin = work / "fake-bin"
                write_fake_gpg(
                    fake_bin,
                    real_gpg=real_gpg,
                    verify_lines=lines,
                    exit_code=exit_code,
                )
                cli_tmp = work / "cli-tmp"
                result = self._run_bundle(bundle, cli_tmp, extra_path=fake_bin)
                self.assert_cli_failed(result, cli_tmp)


if __name__ == "__main__":
    unittest.main()
