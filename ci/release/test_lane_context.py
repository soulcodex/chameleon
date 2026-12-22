"""Public CLI tests for release metadata draft selection."""

from __future__ import annotations

import json
import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from test_process_fixtures import run_text_process

RELEASE_CLI = Path(__file__).resolve().parent / "release_lane.py"
REPOSITORY = "soulcodex/chameleon"
REPOSITORY_ID = 1169489663
SOURCE_SHA = "1" * 40
OTHER_SHA = "2" * 40
TAG = "v0.1.0"
VERSION = "0.1.0"
RELEASE_ID = 77
ASSET: dict[str, object] = {
    "id": 1,
    "name": "unexpected.txt",
    "state": "uploaded",
    "size": 1,
    "digest": "sha256:" + "c" * 64,
}


def _main_ref(sha: str = SOURCE_SHA, object_type: str = "commit") -> dict[str, object]:
    return {"ref": "refs/heads/main", "object": {"type": object_type, "sha": sha}}


def _tag_ref(
    tag: str = TAG, sha: str = SOURCE_SHA, object_type: str = "commit"
) -> dict[str, object]:
    return {"ref": f"refs/tags/{tag}", "object": {"type": object_type, "sha": sha}}


def _release(**fields: object) -> dict[str, object]:
    document: dict[str, object] = {
        "id": RELEASE_ID,
        "tag_name": TAG,
        "draft": True,
        "prerelease": False,
        "published_at": None,
    }
    document.update(fields)
    return document


class CaptureWorkspace:
    def __init__(self, root: Path) -> None:
        self.root = root
        self.captures = root / "metadata-captures"
        self.home = root / "home"
        self.tmp_dir = root / "tmp"
        for directory in (self.captures, self.home, self.tmp_dir):
            directory.mkdir(mode=0o700)
        self.write_captures()

    def write_captures(self, overrides: dict[str, object] | None = None) -> None:
        documents: dict[str, object] = {
            "repository.json": {"id": REPOSITORY_ID, "full_name": REPOSITORY},
            "main-ref.json": _main_ref(),
            "release.json": _release(),
            "assets.json": [],
            "tag-ref.json": _tag_ref(),
        }
        if overrides:
            documents.update(overrides)
        for name, payload in documents.items():
            (self.captures / name).write_text(json.dumps(payload) + "\n", encoding="utf-8")

    def snapshot(self) -> dict[str, bytes]:
        return {path.name: path.read_bytes() for path in sorted(self.captures.iterdir())}

    def invoke(
        self, arguments: list[str]
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        output_path = self.root / "outputs.txt"
        if output_path.exists():
            output_path.unlink()
        command = [
            sys.executable,
            "-B",
            str(RELEASE_CLI),
            *arguments,
            "--outputs",
            str(output_path),
        ]
        result = run_text_process(command, self.env(), self.root)
        if not output_path.exists():
            return result, {}
        values: dict[str, str] = {}
        for line in output_path.read_text(encoding="utf-8").splitlines():
            key, separator, value = line.partition("=")
            if separator:
                values[key] = value
        return result, values

    def env(self) -> dict[str, str]:
        return {
            "PATH": "",
            "HOME": str(self.home),
            "TMPDIR": str(self.tmp_dir),
            "PYTHONDONTWRITEBYTECODE": "1",
            "LC_ALL": "C",
            "LANG": "C",
        }


def _release_args(
    workspace: CaptureWorkspace,
    *,
    candidate_only: bool = False,
    captures: bool = True,
    **overrides: str,
) -> list[str]:
    values = {
        "app-slug": "chameleon-s-automation",
        "release-created": "true",
        "releases-created": "true",
        "paths-released": '["."]',
        "prs-created": "false",
        "release-id": str(RELEASE_ID),
        "tag-name": TAG,
        "release-sha": SOURCE_SHA,
        "version": VERSION,
        "source-sha": SOURCE_SHA,
    }
    values.update(overrides)
    arguments = ["select-release"]
    if candidate_only:
        arguments.append("--candidate-only")
    if captures:
        arguments.extend(["--captures", str(workspace.captures)])
    for key, value in values.items():
        arguments.extend([f"--{key}", value])
    return arguments


class SelectReleaseTests(unittest.TestCase):
    def setUp(self) -> None:
        root = Path(tempfile.mkdtemp(prefix="cv-lane-captures-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        self.workspace = CaptureWorkspace(root)

    def test_select_release_accepts_draft_and_skips_no_release(self) -> None:
        expected = {
            "release_created": "true",
            "release_id": str(RELEASE_ID),
            "tag": TAG,
            "version": VERSION,
            "source_sha": SOURCE_SHA,
        }
        before = self.workspace.snapshot()
        candidate, outputs = self.workspace.invoke(
            _release_args(self.workspace, candidate_only=True, captures=False)
        )
        self.assertEqual(candidate.returncode, 0, candidate.stderr)
        self.assertEqual(outputs, expected)
        selected, outputs = self.workspace.invoke(_release_args(self.workspace))
        self.assertEqual(selected.returncode, 0, selected.stderr)
        self.assertEqual(outputs, expected)
        self.assertEqual(self.workspace.snapshot(), before)
        empty = {
            "release-created": "",
            "releases-created": "false",
            "paths-released": "[]",
            "release-id": "",
            "tag-name": "",
            "release-sha": "",
            "version": "",
        }
        cases = {
            "pr-only": {**empty, "prs-created": "true"},
            "no-op": {**empty, "prs-created": "false", "paths-released": ""},
        }
        for name, overrides in cases.items():
            for candidate_only in (True, False):
                with self.subTest(case=name, candidate_only=candidate_only):
                    result, outputs = self.workspace.invoke(
                        _release_args(
                            self.workspace,
                            candidate_only=candidate_only,
                            captures=False,
                            **overrides,
                        )
                    )
                    self.assertEqual(result.returncode, 0, result.stderr)
                    self.assertEqual(outputs, {"release_created": "false"})

    def test_select_release_refuses_mixed_or_inconsistent_outputs(self) -> None:
        cases = {
            "mixed-pr-release": {"prs-created": "true"},
            "missing-pr-output": {"prs-created": ""},
            "non-root-path": {"paths-released": '[".", "sub"]'},
            "missing-releases-created": {"releases-created": "false"},
            "version-mismatch": {"version": "0.1.1"},
            "sha-mismatch": {"release-sha": OTHER_SHA},
            "noncanonical-tag": {"tag-name": "0.1.0"},
            "zero-release-id": {"release-id": "0"},
            "wrong-app-slug": {"app-slug": "other-app"},
            "missing-root-with-release": {"release-created": "", "releases-created": "true"},
            "root-without-release": {
                "release-created": "",
                "releases-created": "false",
                "paths-released": "[]",
            },
            "unexpected-release-flag": {"release-created": "yes"},
        }
        for name, overrides in cases.items():
            for candidate_only in (True, False):
                with self.subTest(case=name, candidate_only=candidate_only):
                    self.workspace.write_captures()
                    result, outputs = self.workspace.invoke(
                        _release_args(
                            self.workspace,
                            candidate_only=candidate_only,
                            captures=not candidate_only,
                            **overrides,
                        )
                    )
                    self.assertNotEqual(result.returncode, 0)
                    self.assertTrue(result.stderr.strip())
                    self.assertNotIn("Traceback", result.stderr)
                    self.assertEqual(outputs, {})

    def test_select_release_refuses_draft_tag_and_source_drift(self) -> None:
        cases: dict[str, dict[str, object]] = {
            "repository": {"repository.json": {"id": 99, "full_name": REPOSITORY}},
            "published": {
                "release.json": _release(draft=False, published_at="2026-12-21T00:00:00Z")
            },
            "prerelease": {"release.json": _release(prerelease=True)},
            "published-at": {"release.json": _release(published_at="2026-12-21T00:00:00Z")},
            "existing-assets": {"assets.json": [ASSET]},
            "annotated-tag": {"tag-ref.json": _tag_ref(object_type="tag")},
            "tag-sha": {"tag-ref.json": _tag_ref(sha=OTHER_SHA)},
            "main-sha": {"main-ref.json": _main_ref(sha=OTHER_SHA)},
            "release-id": {"release.json": _release(id=78)},
            "release-tag": {"release.json": _release(tag_name="v0.2.0")},
        }
        for name, overrides in cases.items():
            with self.subTest(case=name):
                self.workspace.write_captures(overrides)
                result, outputs = self.workspace.invoke(_release_args(self.workspace))
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})

    def test_select_release_requires_and_binds_captures(self) -> None:
        missing, outputs = self.workspace.invoke(_release_args(self.workspace, captures=False))
        self.assertNotEqual(missing.returncode, 0)
        self.assertTrue(missing.stderr.strip())
        self.assertNotIn("Traceback", missing.stderr)
        self.assertEqual(outputs, {})
        candidate, outputs = self.workspace.invoke(
            _release_args(self.workspace, candidate_only=True, captures=False)
        )
        self.assertEqual(candidate.returncode, 0, candidate.stderr)
        self.assertEqual(outputs["release_created"], "true")
        self.assertEqual(outputs["release_id"], str(RELEASE_ID))
        self.assertEqual(outputs["tag"], TAG)
        self.assertEqual(outputs["source_sha"], SOURCE_SHA)
        mutations: dict[str, dict[str, object]] = {
            "release-capture": {"release.json": _release(id=78)},
            "source-capture": {"main-ref.json": _main_ref(sha=OTHER_SHA)},
            "tag-capture": {"tag-ref.json": _tag_ref(object_type="tag")},
        }
        for name, overrides in mutations.items():
            with self.subTest(case=name):
                self.workspace.write_captures(overrides)
                result, outputs = self.workspace.invoke(_release_args(self.workspace))
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
