"""Captured trust-anchor, detached-signature, and GPG-status verifier tests."""

from __future__ import annotations

import hashlib
import io
import os
import shutil
import subprocess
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
    write_marker_gpg,
)
from test_verifier_fixtures import (
    REPO_ROOT,
    cli_env,
    create_attribution_source,
    patched_trust_inputs,
    write_build_info_captures,
    write_gpg_capture_files,
    write_gpg_captures,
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

    def _gpg_captures(
        self,
        work: Path,
        bundle: Path,
        identity: EphemeralIdentity | None = None,
    ) -> Path:
        captures = work / "gpg-captures"
        write_gpg_captures(
            captures,
            identity or self.identity,
            bundle / "SHA256SUMS",
            bundle / "SHA256SUMS.sig",
        )
        return captures

    def _run_bundle(
        self,
        bundle: Path,
        cli_tmp: Path,
        *,
        gpg_captures: Path | None = None,
        extra_path: Path | None = None,
    ) -> subprocess.CompletedProcess[str]:
        cli_tmp.mkdir(parents=True, exist_ok=True)
        env = cli_env(cli_tmp, extra_path)
        captures = gpg_captures or self._gpg_captures(bundle.parent, bundle)
        build_info = write_build_info_captures(bundle.parent / "build-info", self.project)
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
            "--goroot",
            str(self.project.goroot),
            "--build-info-dir",
            str(build_info),
            "--gpg-captures",
            str(captures),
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

    def test_real_trust_anchor_matches_pinned_digest(self) -> None:
        data = release_gpg.load_pinned_public_key()
        self.assertEqual(
            hashlib.sha256(data).hexdigest(),
            release_gpg.EXPECTED_PUBLIC_KEY_SHA256,
        )
        self.assertEqual(gpg_temp_directories(), [])

    def test_wrong_public_certificate_is_rejected_before_reading_gpg_captures(self) -> None:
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
        build_info = write_build_info_captures(work / "build-info", self.project)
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
            "--goroot",
            str(self.project.goroot),
            "--build-info-dir",
            str(build_info),
            "--gpg-captures",
            str(work / "absent-gpg"),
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
        work, bundle, cli_tmp = self._make_signed_bundle("valid")
        result = self._run_bundle(bundle, cli_tmp)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")
        self.assertEqual(list(cli_tmp.iterdir()), [])
        self.assertFalse((cli_tmp.parent / "inherited-owner-gnupg").exists())
        self.assertEqual(gpg_temp_directories(), [])

    def test_signed_bundle_rejects_changed_manifest(self) -> None:
        work, bundle, cli_tmp = self._make_signed_bundle("changed-manifest")
        lines = read_checksum_lines(bundle)
        digest, name = lines[0].split("  ", 1)
        replacement = "0" if digest[0] != "0" else "1"
        lines[0] = f"{replacement}{digest[1:]}  {name}"
        write_checksum_lines(bundle, lines)
        captures = self._gpg_captures(work, bundle)
        result = self._run_bundle(bundle, cli_tmp, gpg_captures=captures)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_changed_archive(self) -> None:
        work, bundle, cli_tmp = self._make_signed_bundle("changed-archive")
        archive = bundle / archive_name("0.1.0", "darwin", "amd64")
        with archive.open("ab") as handle:
            handle.write(b"x")
        captures = self._gpg_captures(work, bundle)
        result = self._run_bundle(bundle, cli_tmp, gpg_captures=captures)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_missing_signature(self) -> None:
        _, bundle, cli_tmp = self._make_signed_bundle("missing-signature")
        (bundle / "SHA256SUMS.sig").unlink()
        result = self._run_bundle(bundle, cli_tmp)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_primary_signer(self) -> None:
        work, bundle, cli_tmp = self._make_signed_bundle(
            "primary-signer",
            signing_fingerprint=self.identity.primary,
        )
        captures = self._gpg_captures(work, bundle)
        result = self._run_bundle(bundle, cli_tmp, gpg_captures=captures)
        self.assert_cli_failed(result, cli_tmp)

    def test_signed_bundle_rejects_unrelated_signer(self) -> None:
        other_identity = create_ephemeral_identity()
        try:
            work, bundle, cli_tmp = self._make_signed_bundle(
                "unrelated-signer",
                identity=other_identity,
            )
            captures = self._gpg_captures(work, bundle, other_identity)
            result = self._run_bundle(bundle, cli_tmp, gpg_captures=captures)
            self.assert_cli_failed(result, cli_tmp)
        finally:
            other_identity.cleanup()

    def test_gpg_status_and_exit_failures_never_succeed(self) -> None:
        work, bundle, cli_tmp = self._make_signed_bundle("statuses")
        good = write_gpg_captures(
            work / "good-captures",
            self.identity,
            bundle / "SHA256SUMS",
            bundle / "SHA256SUMS.sig",
        )
        valid_validsig = (
            f"[GNUPG:] VALIDSIG {self.identity.subkey} 2026-01-01 1767225600 "
            f"0 4 0 22 8 00 {self.identity.primary}\n"
        )
        cases = {
            "missing-validsig": (
                "[GNUPG:] NEWSIG\n[GNUPG:] GOODSIG 0000000000000000 Test\n",
                "0\n",
            ),
            "duplicate-validsig": (valid_validsig + valid_validsig, "0\n"),
            "nonzero-gpg": (valid_validsig, "2\n"),
            "expired-status": (
                valid_validsig + "[GNUPG:] EXPKEYSIG 0000000000000000 Test\n",
                "0\n",
            ),
            "revoked-status": (
                valid_validsig + "[GNUPG:] REVKEYSIG 0000000000000000 Test\n",
                "0\n",
            ),
        }
        for name, (status, returncode) in cases.items():
            with self.subTest(case=name):
                captures = write_gpg_capture_files(
                    work / f"captures-{name}",
                    public_key_check=good["public_key_check"],
                    status=status,
                    returncode=returncode,
                )
                result = self._run_bundle(bundle, cli_tmp, gpg_captures=captures)
                self.assert_cli_failed(result, cli_tmp)


if __name__ == "__main__":
    unittest.main()
