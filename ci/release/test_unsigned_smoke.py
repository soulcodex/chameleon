"""Linux release-binary smoke contract success and refusal tests."""

from __future__ import annotations

import io
import os
import platform
import shutil
import subprocess
import sys
import tarfile
import tempfile
import unittest
from contextlib import nullcontext, redirect_stderr, redirect_stdout
from pathlib import Path
from unittest import mock

import smoke
from test_process_fixtures import base_env, require_tool, run_text_process
from test_verifier_fixtures import RELEASE_DIR, REPO_ROOT

SMOKE = RELEASE_DIR / "smoke.py"
TAG = "v0.1.0"
VERSION = "0.1.0"
SHA = "1" * 40
ARCHES = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}
GO_MODULE_CACHE = REPO_ROOT / ".tools" / "go-test" / "gomodcache"
BUILDVERSION_PACKAGE = "github.com/soulcodex/chameleon/internal/pkg/buildversion"


def _go_arch() -> str:
    return ARCHES[platform.machine().lower()]


def _build_binary(workspace: Path, *, channel: str) -> Path:
    if not GO_MODULE_CACHE.is_dir() or not os.access(GO_MODULE_CACHE, os.R_OK | os.X_OK):
        raise RuntimeError(f"prepared Go module cache is missing or unreadable: {GO_MODULE_CACHE}")
    binary = workspace / f"chameleon-{channel}"
    env = base_env(workspace)
    env.update(
        {
            "GOENV": "off",
            "GOTOOLCHAIN": "local",
            "GOPROXY": "off",
            "GOSUMDB": "off",
            "GOTELEMETRY": "off",
            "GOWORK": "off",
            "GOFLAGS": "-mod=readonly",
            "CGO_ENABLED": "0",
            "GOMAXPROCS": "2",
            "GOMODCACHE": str(GO_MODULE_CACHE),
            "GOCACHE": str(workspace / "gocache"),
            "GOPATH": str(workspace / "gopath"),
            "GOOS": "linux",
            "GOARCH": _go_arch(),
        }
    )
    ldflags = " ".join(
        f"-X {BUILDVERSION_PACKAGE}.{name}={value}"
        for name, value in (
            ("version", VERSION),
            ("source", SHA),
            ("channel", channel),
            ("schemaSourceRef", SHA),
        )
    )
    result = run_text_process(
        [
            require_tool("go"),
            "build",
            "-trimpath",
            "-buildvcs=false",
            "-p=2",
            "-ldflags",
            ldflags,
            "-o",
            str(binary),
            "./cmd/chameleon",
        ],
        env,
        REPO_ROOT,
    )
    if result.returncode != 0:
        raise RuntimeError(f"fixture build failed: {result.stderr}")
    return binary


def _write_archive(workspace: Path, binary: Path, arch: str, *, version: str = VERSION) -> Path:
    bundle = workspace / "bundle"
    bundle.mkdir()
    archive_path = bundle / f"chameleon_{version}_linux_{arch}.tar.gz"
    data = binary.read_bytes()
    with tarfile.open(archive_path, "w:gz") as archive:
        info = tarfile.TarInfo("chameleon")
        info.type = tarfile.REGTYPE
        info.mode = 0o755
        info.size = len(data)
        archive.addfile(info, io.BytesIO(data))
    return bundle


def _run_smoke(
    workspace: Path,
    binary: Path,
    *,
    version: str = VERSION,
    tag: str = TAG,
    sha: str = SHA,
) -> subprocess.CompletedProcess[str]:
    workspace.mkdir()
    bundle = _write_archive(workspace, binary, _go_arch(), version=version)
    env = base_env(workspace)
    return run_text_process(
        [
            sys.executable,
            "-B",
            str(SMOKE),
            "--bundle",
            str(bundle),
            "--tag",
            tag,
            "--sha",
            sha,
        ],
        env,
    )


class SmokeContractTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-smoke-tests-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        build = cls.root / "build"
        build.mkdir()
        cls.release_binary = _build_binary(build, channel="release")
        cls.dev_binary = _build_binary(build, channel="dev")

    def _work(self, name: str) -> Path:
        return self.root / f"{self._testMethodName}-{name}"

    def test_matching_release_identity_passes_smoke(self) -> None:
        result = _run_smoke(self._work("valid"), self.release_binary)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")

    def test_real_release_binary_rejects_identity_tag_and_version_mismatch(self) -> None:
        cases = {
            "wrong-expected-sha": (
                _run_smoke(self._work("wrong-sha"), self.release_binary, sha="2" * 40),
                "version output does not match",
            ),
            "tag-version-mismatch": (
                _run_smoke(
                    self._work("tag-version"),
                    self.release_binary,
                    version="0.2.0",
                    tag="v0.2.0",
                ),
                "version output does not match",
            ),
            "noncanonical-tag": (
                _run_smoke(self._work("noncanonical"), self.release_binary, tag="0.1.0"),
                "canonical release tag",
            ),
        }
        for name, (result, diagnostic) in cases.items():
            with self.subTest(case=name):
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertIn(diagnostic, result.stderr)
                self.assertNotIn("Traceback", result.stderr)

    def test_dev_channel_binary_reaches_canonical_header_refusal(self) -> None:
        result = _run_smoke(self._work("dev"), self.dev_binary)
        self.assertEqual(result.returncode, 1)
        self.assertIn(
            "generated manifest schema header does not use the canonical release tag",
            result.stderr,
        )
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(result.stdout, "")

    def test_check_failure_maps_to_public_diagnostic(self) -> None:
        work = self._work("check-failure")
        workspace = work / "smoke-workspace"
        harness = workspace / "harness"
        harness.mkdir(parents=True)
        header = (
            "# yaml-language-server: $schema="
            "https://raw.githubusercontent.com/soulcodex/chameleon/"
            f"{TAG}/schemas/chameleon.schema.json"
        )
        (harness / "chameleon.yaml").write_text(
            f"{header}\napi_version: chameleon/v1\n",
            encoding="utf-8",
        )
        bundle = _write_archive(work, self.release_binary, _go_arch())
        results = [
            subprocess.CompletedProcess(["version"], 0, f"chameleon {VERSION} ({SHA})\n", ""),
            subprocess.CompletedProcess(["init"], 0, "", ""),
            subprocess.CompletedProcess(["check"], 1, "", "check dependency unavailable\n"),
        ]
        stdout = io.StringIO()
        stderr = io.StringIO()
        with (
            mock.patch.object(subprocess, "run", side_effect=results),
            mock.patch.object(
                tempfile,
                "TemporaryDirectory",
                return_value=nullcontext(str(workspace)),
            ),
            redirect_stdout(stdout),
            redirect_stderr(stderr),
        ):
            code = smoke.main(["--bundle", str(bundle), "--tag", TAG, "--sha", SHA])
        self.assertEqual(code, 1)
        self.assertEqual(stdout.getvalue(), "")
        self.assertIn(
            "release binary check failed after generic init: check dependency unavailable",
            stderr.getvalue(),
        )
        self.assertNotIn("Traceback", stderr.getvalue())


if __name__ == "__main__":
    unittest.main()
