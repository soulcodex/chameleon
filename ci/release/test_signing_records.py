"""Synthetic GnuPG colon-record and public fingerprint CLI tests."""

from __future__ import annotations

import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

import release_signing
from test_process_fixtures import base_env, run_text_process
from test_verifier_fixtures import RELEASE_DIR

PRIMARY = "A" * 40
SIGNING = "B" * 40
PINNED_PRIMARY = "1781C33D55EEC979A3C5594E2F60D57F220DA3DC"
PINNED_SIGNING = "30E189024E33B36CA07F2A1D7B89A1C55F72C69D"


def _key_record(kind: str, fingerprint: str, capabilities: str, token: str) -> str:
    fields = [""] * 17
    fields[0] = kind
    fields[1] = "-"
    fields[2] = "255"
    fields[3] = "22"
    fields[4] = fingerprint[-16:]
    fields[5] = "1"
    fields[6] = "2"
    fields[11] = capabilities
    fields[14] = token
    fields[16] = "ed25519"
    return ":".join(fields) + "\nfpr" + ":" * 9 + fingerprint + ":\n"


def _listing(
    *,
    fingerprints: tuple[str, str] = (PRIMARY, SIGNING),
    primary_marker: str = "#",
    signing_marker: str = "+",
    signing_caps: str = "s",
    extra: str = "",
) -> str:
    primary, signing = fingerprints
    return (
        _key_record("sec", primary, "scSC", primary_marker)
        + _key_record("ssb", signing, signing_caps, signing_marker)
        + extra
    )


class SecretRecordTests(unittest.TestCase):
    def test_accepts_unavailable_primary_and_one_usable_signing_subkey(self) -> None:
        release_signing.validate_secret_records(_listing(), PRIMARY, SIGNING)
        release_signing.validate_secret_records(
            _listing(signing_marker=""), PRIMARY.lower(), SIGNING.lower()
        )

    def test_rejects_full_primary_missing_intended_and_unrelated_material(self) -> None:
        extra_usable = _key_record("ssb", "C" * 40, "s", "+")
        extra_primary = _key_record("sec", "D" * 40, "scSC", "#")
        cases = {
            "full-primary": _listing(primary_marker="+"),
            "missing-primary": _key_record("ssb", SIGNING, "s", "+"),
            "missing-fingerprint": _key_record("sec", PRIMARY, "scSC", "#").split("\n")[0]
            + "\n"
            + _key_record("ssb", SIGNING, "s", "+"),
            "wrong-primary": _key_record("sec", "E" * 40, "scSC", "#")
            + _key_record("ssb", SIGNING, "s", "+"),
            "duplicate-primary": _listing(extra=extra_primary),
            "missing-subkey": _key_record("sec", PRIMARY, "scSC", "#"),
            "stub-subkey": _listing(signing_marker="#"),
            "no-signing-capability": _listing(signing_caps="e"),
            "extra-usable-subkey": _listing(extra=extra_usable),
            "empty-listing": "",
        }
        for name, output in cases.items():
            with self.subTest(case=name):
                with self.assertRaises(release_signing.SigningError):
                    release_signing.validate_secret_records(output, PRIMARY, SIGNING)


def _cli_environment(workspace: Path) -> dict[str, str]:
    empty_bin = workspace / "empty-bin"
    empty_bin.mkdir(exist_ok=True)
    env = base_env(workspace)
    env["PATH"] = str(empty_bin)
    env["HOME"] = str(workspace / "absent-home")
    env.pop("GNUPGHOME", None)
    return env


def _check_secret(
    script: Path,
    listing: Path,
    env: dict[str, str],
) -> subprocess.CompletedProcess[str]:
    return run_text_process(
        [
            sys.executable,
            "-B",
            str(script),
            "check-secret",
            "--secret-listing",
            str(listing),
            "--primary-fingerprint",
            PINNED_PRIMARY,
            "--signing-fingerprint",
            PINNED_SIGNING,
        ],
        env,
    )


class CapturedListingCliTests(unittest.TestCase):
    def _prepare(self) -> tuple[Path, Path, Path]:
        workspace = Path(tempfile.mkdtemp(prefix="cv-signing-captured-"))
        self.addCleanup(shutil.rmtree, workspace, True)
        script = RELEASE_DIR / "release_signing.py"
        return workspace, script, workspace / "secret-listing.colon"

    def test_accepts_captured_listing_without_gpg_executable_or_secret_home(self) -> None:
        workspace, script, listing = self._prepare()
        listing.write_text(
            _listing(fingerprints=(PINNED_PRIMARY, PINNED_SIGNING)),
            encoding="utf-8",
        )
        before = listing.read_bytes()
        env = _cli_environment(workspace)
        result = _check_secret(script, listing, env)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("check-secret verified", result.stdout)
        self.assertEqual(listing.read_bytes(), before)
        self.assertFalse((workspace / "absent-home").exists())

    def test_refuses_missing_malformed_and_unavailable_captures_without_dump(self) -> None:
        workspace, script, listing = self._prepare()
        env = _cli_environment(workspace)
        missing_result = _check_secret(script, workspace / "missing.colon", env)
        self.assertNotEqual(missing_result.returncode, 0)
        self.assertTrue(missing_result.stderr.strip())
        self.assertNotIn("Traceback", missing_result.stderr)
        sentinel = "SENTINEL-RECORD-MATERIAL"
        malformed = (
            _key_record("sec", PINNED_PRIMARY, "scSC", "#").split("\n")[0]
            + f"\nfpr:::{sentinel}:\n"
            + _key_record("ssb", PINNED_SIGNING, "s", "+")
        )
        public_pair = (PINNED_PRIMARY, PINNED_SIGNING)
        cases = {
            "full-primary": _listing(fingerprints=public_pair, primary_marker="+"),
            "unrelated-usable-subkey": _listing(
                fingerprints=public_pair,
                extra=_key_record("ssb", "C" * 40, "s", "+"),
            ),
            "malformed-record": malformed,
            "empty-capture": "",
        }
        for name, content in cases.items():
            with self.subTest(case=name):
                listing.write_text(content, encoding="utf-8")
                before = listing.read_bytes()
                result = _check_secret(script, listing, env)
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertNotIn(sentinel, result.stdout + result.stderr)
                self.assertEqual(listing.read_bytes(), before)


class FingerprintCliTests(unittest.TestCase):
    def test_public_fingerprints_must_match_fixed_pins(self) -> None:
        workspace = Path(tempfile.mkdtemp(prefix="cv-signing-tests-"))
        self.addCleanup(shutil.rmtree, workspace, True)
        env = base_env(workspace)
        script = str(RELEASE_DIR / "release_signing.py")
        good: subprocess.CompletedProcess[str] = run_text_process(
            [
                sys.executable,
                "-B",
                script,
                "fingerprints",
                "--primary-fingerprint",
                PINNED_PRIMARY,
                "--signing-fingerprint",
                PINNED_SIGNING,
            ],
            env,
        )
        self.assertEqual(good.returncode, 0, good.stderr)
        self.assertIn("fingerprints verified", good.stdout)

        cases = {
            "wrong-primary": ("F" * 40, PINNED_SIGNING),
            "wrong-signing": (PINNED_PRIMARY, "F" * 40),
            "lowercase": (PINNED_PRIMARY.lower(), PINNED_SIGNING),
            "whitespace": (PINNED_PRIMARY + " ", PINNED_SIGNING),
        }
        for name, (primary, signing) in cases.items():
            with self.subTest(case=name):
                result = run_text_process(
                    [
                        sys.executable,
                        "-B",
                        script,
                        "fingerprints",
                        "--primary-fingerprint",
                        primary,
                        "--signing-fingerprint",
                        signing,
                    ],
                    env,
                )
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)


if __name__ == "__main__":
    unittest.main()
