"""Public CLI tests for fixed release-context capture validation."""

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
CAPTURE_LIMIT = 4 * 1024 * 1024


def _repository_payload() -> dict[str, object]:
    return {"id": REPOSITORY_ID, "full_name": REPOSITORY}


def _main_ref_payload(sha: str = SOURCE_SHA, object_type: str = "commit") -> dict[str, object]:
    return {"ref": "refs/heads/main", "object": {"type": object_type, "sha": sha}}


def _event_payload() -> dict[str, object]:
    return {
        "ref": "refs/heads/main",
        "repository": {"id": REPOSITORY_ID, "full_name": REPOSITORY},
    }


def _read_outputs(path: Path) -> dict[str, str]:
    if not path.exists():
        return {}
    values: dict[str, str] = {}
    for line in path.read_text(encoding="utf-8").splitlines():
        key, separator, value = line.partition("=")
        if separator:
            values[key] = value
    return values


class ContextWorkspace:
    def __init__(self, root: Path) -> None:
        self.root = root
        self.event_path = root / "event.json"
        self.captures = root / "context-captures"
        self.home = root / "home"
        self.tmp_dir = root / "tmp"
        for directory in (self.captures, self.home, self.tmp_dir):
            directory.mkdir(mode=0o700)
        self.write_event(_event_payload())
        self.write_captures()

    def write_event(self, payload: dict[str, object]) -> None:
        self.event_path.write_text(json.dumps(payload) + "\n", encoding="utf-8")

    def write_captures(
        self,
        repository: dict[str, object] | None = None,
        main_ref: dict[str, object] | None = None,
    ) -> None:
        repository_doc = _repository_payload() if repository is None else repository
        main_doc = _main_ref_payload() if main_ref is None else main_ref
        self.write_capture("repository.json", repository_doc)
        self.write_capture("main-ref.json", main_doc)

    def write_capture(self, name: str, payload: object) -> None:
        (self.captures / name).write_text(json.dumps(payload) + "\n", encoding="utf-8")

    def env(self) -> dict[str, str]:
        return {
            "PATH": "",
            "HOME": str(self.home),
            "TMPDIR": str(self.tmp_dir),
            "PYTHONDONTWRITEBYTECODE": "1",
            "LC_ALL": "C",
            "LANG": "C",
        }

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
        return result, _read_outputs(output_path)


def _context_args(workspace: ContextWorkspace, **overrides: str) -> list[str]:
    values = {
        "event": str(workspace.event_path),
        "captures": str(workspace.captures),
        "event-name": "workflow_dispatch",
        "repository": REPOSITORY,
        "ref": "refs/heads/main",
        "sha": SOURCE_SHA,
        "automation-enabled": "true",
        "operation": "prepare",
    }
    values.update(overrides)
    arguments = ["context"]
    for key, value in values.items():
        if value != "":
            arguments.extend([f"--{key}", value])
    return arguments


def _oversized_document(payload: object) -> bytes:
    data = json.dumps(payload).encode("utf-8")
    return data + b" " * (CAPTURE_LIMIT + 1 - len(data))


class ContextTests(unittest.TestCase):
    def setUp(self) -> None:
        root = Path(tempfile.mkdtemp(prefix="cv-context-captures-"))
        self.addCleanup(shutil.rmtree, root, ignore_errors=True)
        self.workspace = ContextWorkspace(root)

    def test_context_accepts_exact_prepare_promote_and_reusable_call(self) -> None:
        repository_path = self.workspace.captures / "repository.json"
        main_ref_path = self.workspace.captures / "main-ref.json"
        repository_bytes = repository_path.read_bytes()
        main_ref_bytes = main_ref_path.read_bytes()
        prepare, outputs = self.workspace.invoke(_context_args(self.workspace))
        self.assertEqual(prepare.returncode, 0, prepare.stderr)
        self.assertEqual(outputs, {"operation": "prepare", "source_sha": SOURCE_SHA})
        promote, outputs = self.workspace.invoke(
            _context_args(
                self.workspace,
                operation="promote",
                **{"source-run-id": "1200", "signed-artifact-id": "3400"},
            )
        )
        self.assertEqual(promote.returncode, 0, promote.stderr)
        self.assertEqual(
            outputs,
            {
                "operation": "promote",
                "source_sha": SOURCE_SHA,
                "source_run_id": "1200",
                "signed_artifact_id": "3400",
            },
        )
        reusable, outputs = self.workspace.invoke(
            _context_args(
                self.workspace,
                operation="",
                **{"source-run-id": "1200", "signed-artifact-id": "3400"},
            )
        )
        self.assertEqual(reusable.returncode, 0, reusable.stderr)
        self.assertEqual(
            outputs,
            {
                "source_sha": SOURCE_SHA,
                "source_run_id": "1200",
                "signed_artifact_id": "3400",
            },
        )
        self.assertEqual(repository_path.read_bytes(), repository_bytes)
        self.assertEqual(main_ref_path.read_bytes(), main_ref_bytes)

    def test_context_refuses_wrong_dispatch_identity_and_inputs(self) -> None:
        cases: dict[str, tuple[list[str], dict[str, object] | None]] = {
            "event-name": (_context_args(self.workspace, **{"event-name": "push"}), None),
            "ref": (_context_args(self.workspace, ref="refs/heads/feature"), None),
            "repository": (_context_args(self.workspace, repository="someone/else"), None),
            "opt-in": (_context_args(self.workspace, **{"automation-enabled": "TRUE"}), None),
            "sha": (_context_args(self.workspace, sha=SOURCE_SHA[:12]), None),
            "prepare-ids": (_context_args(self.workspace, **{"source-run-id": "12"}), None),
            "promote-missing": (
                _context_args(self.workspace, operation="promote"),
                None,
            ),
            "promote-leading-zero": (
                _context_args(
                    self.workspace,
                    operation="promote",
                    **{"source-run-id": "012", "signed-artifact-id": "34"},
                ),
                None,
            ),
            "operation": (_context_args(self.workspace, operation="recover"), None),
            "event-repo": (
                _context_args(self.workspace),
                {"repository": {"id": 99, "full_name": REPOSITORY}},
            ),
            "event-ref": (_context_args(self.workspace), {"ref": "refs/heads/dev"}),
        }
        for name, (arguments, event_overrides) in cases.items():
            with self.subTest(case=name):
                self.workspace.write_captures()
                event = _event_payload()
                if event_overrides:
                    event.update(event_overrides)
                self.workspace.write_event(event)
                result, outputs = self.workspace.invoke(arguments)
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})

    def test_context_refuses_capture_identity_and_main_drift(self) -> None:
        cases: dict[str, tuple[dict[str, object] | None, dict[str, object] | None]] = {
            "capture-repository": ({"id": 99, "full_name": REPOSITORY}, None),
            "main-drift": (None, _main_ref_payload(OTHER_SHA)),
            "main-annotated": (None, _main_ref_payload(SOURCE_SHA, "tag")),
        }
        for name, (repository, main_ref) in cases.items():
            with self.subTest(case=name):
                self.workspace.write_event(_event_payload())
                self.workspace.write_captures(repository=repository, main_ref=main_ref)
                result, outputs = self.workspace.invoke(_context_args(self.workspace))
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})

    def test_context_refuses_missing_and_unreadable_captures(self) -> None:
        for name in ("repository.json", "main-ref.json"):
            with self.subTest(case=f"missing-{name}"):
                self.workspace.write_captures()
                (self.workspace.captures / name).unlink()
                result, outputs = self.workspace.invoke(_context_args(self.workspace))
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
        self.workspace.write_captures()
        self.workspace.write_event(_event_payload())
        result, outputs = self.workspace.invoke(
            _context_args(self.workspace, captures=str(self.workspace.root / "absent"))
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        self.workspace.write_captures()
        unreadable = self.workspace.captures / "repository.json"
        unreadable.unlink()
        unreadable.mkdir()
        result, outputs = self.workspace.invoke(_context_args(self.workspace))
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})

    def test_context_refuses_malformed_and_oversized_captures(self) -> None:
        malformed = (
            ("repository.json", b"{"),
            ("main-ref.json", b'{"ref":'),
        )
        for name, content in malformed:
            with self.subTest(case=f"malformed-{name}"):
                self.workspace.write_captures()
                (self.workspace.captures / name).write_bytes(content)
                result, outputs = self.workspace.invoke(_context_args(self.workspace))
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})
        oversized = (
            ("repository.json", _oversized_document(_repository_payload())),
            ("main-ref.json", _oversized_document(_main_ref_payload())),
        )
        for name, content in oversized:
            with self.subTest(case=f"oversized-{name}"):
                self.workspace.write_captures()
                (self.workspace.captures / name).write_bytes(content)
                result, outputs = self.workspace.invoke(_context_args(self.workspace))
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
