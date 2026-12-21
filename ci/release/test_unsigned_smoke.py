"""Linux release-binary smoke contract success and refusal tests."""

from __future__ import annotations

import io
import platform
import shutil
import subprocess
import sys
import tarfile
import tempfile
import unittest
from dataclasses import dataclass
from pathlib import Path

from test_process_fixtures import base_env, require_tool, run_text_process
from test_verifier_fixtures import RELEASE_DIR

SMOKE = RELEASE_DIR / "smoke.py"
TAG = "v0.1.0"
VERSION = "0.1.0"
SHA = "1" * 40
ARCHES = {"x86_64": "amd64", "amd64": "amd64", "aarch64": "arm64", "arm64": "arm64"}


@dataclass(frozen=True)
class SmokeCase:
    name: str
    version: str = VERSION
    binary_sha: str = SHA
    schema_ref: str = TAG
    fail_check: bool = False
    tag: str = TAG
    sha: str = SHA


def _go_source(version: str, sha: str, schema_ref: str, fail_check: bool) -> str:
    check_line = "os.Exit(1)" if fail_check else "return"
    return f"""package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {{
	if len(os.Args) > 1 && os.Args[1] == "version" {{
		fmt.Println("chameleon {version} ({sha})")
		return
	}}
	if len(os.Args) > 2 && os.Args[1] == "init" {{
		if err := os.MkdirAll(os.Args[2], 0o755); err != nil {{
			os.Exit(2)
		}}
		schemaURL := "https://raw.githubusercontent.com/soulcodex/chameleon/" +
			"{schema_ref}/schemas/chameleon.schema.json"
		data := "# yaml-language-server: $schema=" + schemaURL + "\\napi_version: fixture\\n"
		path := filepath.Join(os.Args[2], "chameleon.yaml")
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {{
			os.Exit(2)
		}}
		return
	}}
	if len(os.Args) > 1 && os.Args[1] == "check" {{
		{check_line}
	}}
	os.Exit(2)
}}
"""


def _build_binary(workspace: Path, source: str) -> Path:
    project = workspace / "go-fixture"
    project.mkdir()
    (project / "go.mod").write_text("module example.test/smoke\n\ngo 1.27.5\n", encoding="utf-8")
    (project / "main.go").write_text(source, encoding="utf-8")
    binary = workspace / "chameleon"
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
            "GOCACHE": str(workspace / "gocache"),
            "GOPATH": str(workspace / "gopath"),
        }
    )
    result = run_text_process(
        [require_tool("go"), "build", "-trimpath", "-o", str(binary), "."],
        env,
        project,
    )
    if result.returncode != 0:
        raise RuntimeError(f"fixture build failed: {result.stderr}")
    return binary


def _write_archive(workspace: Path, binary: Path, arch: str) -> Path:
    bundle = workspace / "bundle"
    bundle.mkdir()
    archive_path = bundle / f"chameleon_{VERSION}_linux_{arch}.tar.gz"
    data = binary.read_bytes()
    with tarfile.open(archive_path, "w:gz") as archive:
        info = tarfile.TarInfo("chameleon")
        info.type = tarfile.REGTYPE
        info.mode = 0o755
        info.size = len(data)
        archive.addfile(info, io.BytesIO(data))
    return bundle


class SmokeContractTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp(prefix="cv-smoke-tests-"))
        self.addCleanup(shutil.rmtree, self.root, ignore_errors=True)

    def _run_case(self, case: SmokeCase) -> subprocess.CompletedProcess[str]:
        workspace = self.root / case.name
        workspace.mkdir()
        arch = ARCHES[platform.machine().lower()]
        binary = _build_binary(
            workspace,
            _go_source(case.version, case.binary_sha, case.schema_ref, case.fail_check),
        )
        bundle = _write_archive(workspace, binary, arch)
        env = base_env(workspace)
        return run_text_process(
            [
                sys.executable,
                "-B",
                str(SMOKE),
                "--bundle",
                str(bundle),
                "--tag",
                case.tag,
                "--sha",
                case.sha,
            ],
            env,
        )

    def test_matching_release_identity_passes_smoke(self) -> None:
        result = self._run_case(SmokeCase("valid"))
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")

    def test_wrong_version_schema_check_and_identity_fail_smoke(self) -> None:
        results = {
            "wrong-version": self._run_case(SmokeCase("wrong-version", version="0.1.1")),
            "wrong-binary-sha": self._run_case(SmokeCase("wrong-binary-sha", binary_sha="2" * 40)),
            "wrong-schema-ref": self._run_case(SmokeCase("wrong-schema-ref", schema_ref=SHA)),
            "failed-check": self._run_case(SmokeCase("failed-check", fail_check=True)),
            "wrong-cli-sha": self._run_case(SmokeCase("wrong-cli-sha", sha="2" * 40)),
            "noncanonical-tag": self._run_case(SmokeCase("noncanonical-tag", tag="0.1.0")),
        }
        for name, result in results.items():
            with self.subTest(case=name):
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)


if __name__ == "__main__":
    unittest.main()
