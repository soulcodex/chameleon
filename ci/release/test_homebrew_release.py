"""Public CLI tests for captured published-release validation and retained bytes."""

from __future__ import annotations

import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

from test_homebrew_release_fixtures import (
    OTHER_SHA,
    SOURCE_SHA,
    TAG,
    asset_records,
    listed_payload,
    release_payload,
    snapshot_documents,
    tree_snapshot,
    write_bundle,
    write_capture_directory,
)
from test_process_fixtures import base_env, run_text_process
from test_verifier_fixtures import RELEASE_DIR

CLI = RELEASE_DIR / "homebrew_release.py"


def _invoke(
    root: Path, arguments: list[str]
) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
    output_path = root / "outputs.txt"
    if output_path.exists():
        output_path.unlink()
    env = base_env(root)
    env["PYTHONDONTWRITEBYTECODE"] = "1"
    result = run_text_process(
        [sys.executable, "-B", str(CLI), *arguments, "--outputs", str(output_path)],
        env,
        root,
    )
    outputs: dict[str, str] = {}
    if output_path.exists():
        for line in output_path.read_text(encoding="utf-8").splitlines():
            key, separator, value = line.partition("=")
            if separator:
                outputs[key] = value
    return result, outputs


class PublishedReleaseCaptureTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-release-"))
        self.addCleanup(shutil.rmtree, self.root, ignore_errors=True)
        self.before = self.root / "before"
        self.after = self.root / "after"
        write_capture_directory(self.before, snapshot_documents())
        write_capture_directory(self.after, snapshot_documents())

    def _snapshot(
        self, **kwargs: object
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        directory = self.root / "captures"
        if directory.exists():
            shutil.rmtree(directory)
        write_capture_directory(directory, snapshot_documents(**kwargs))
        return _invoke(
            self.root,
            [
                "snapshot",
                "--captures",
                str(directory),
                "--tag",
                TAG,
                "--destination",
                str(self.root / "destination"),
            ],
        )

    def _verify(
        self,
        before: Path,
        after: Path,
        bundle: Path,
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        return _invoke(
            self.root,
            [
                "verify",
                "--captures",
                str(before),
                "--fresh-captures",
                str(after),
                "--bundle",
                str(bundle),
                "--tag",
                TAG,
            ],
        )

    def _assert_failed(
        self,
        result: subprocess.CompletedProcess[str],
        outputs: dict[str, str],
    ) -> None:
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})

    def test_snapshot_and_verify_accept_exact_capture_and_preserve_bytes(self) -> None:
        result, outputs = self._snapshot()
        self.assertEqual(result.returncode, 0, result.stderr)
        expected = {
            "tag": TAG,
            "version": "0.1.0",
            "release_id": "77",
            "source_sha": SOURCE_SHA,
        }
        self.assertEqual(outputs, expected)
        destination = self.root / "destination"
        self.assertFalse(destination.exists())
        write_bundle(destination / "bundle")
        bundle_before = tree_snapshot(destination)
        before_tree = tree_snapshot(self.before)
        result, outputs = self._verify(self.before, self.after, destination / "bundle")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs, expected)
        self.assertEqual(tree_snapshot(destination), bundle_before)
        self.assertEqual(tree_snapshot(self.before), before_tree)

    def test_snapshot_uses_lightweight_tag_source_not_target_commitish(self) -> None:
        for target in ("main", OTHER_SHA):
            with self.subTest(target=target):
                payload = release_payload(target_commitish=target)
                result, outputs = self._snapshot(release=payload)
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertEqual(outputs["source_sha"], SOURCE_SHA)

    def test_snapshot_refuses_existing_destination_and_invalid_identity(self) -> None:
        destination = self.root / "existing"
        destination.mkdir()
        owned = destination / "owned.txt"
        owned.write_bytes(b"existing\n")
        directory = self.root / "captures"
        write_capture_directory(directory, snapshot_documents())
        result, outputs = _invoke(
            self.root,
            [
                "snapshot",
                "--captures",
                str(directory),
                "--tag",
                TAG,
                "--destination",
                str(destination),
            ],
        )
        self._assert_failed(result, outputs)
        self.assertEqual(owned.read_bytes(), b"existing\n")
        self.assertEqual([path.name for path in destination.iterdir()], ["owned.txt"])

        noncanonical = self.root / "bad-tag"
        write_capture_directory(noncanonical, snapshot_documents())
        result, outputs = _invoke(
            self.root,
            [
                "snapshot",
                "--captures",
                str(noncanonical),
                "--tag",
                "0.1.0",
                "--destination",
                str(self.root / "unused"),
            ],
        )
        self._assert_failed(result, outputs)

    def test_snapshot_accepts_draft_prelease_list_entries_and_rejects_oversized_capture(
        self,
    ) -> None:
        draft = listed_payload(
            release_id=90, tag="v0.9.0", draft=True, immutable=False, published_at=None
        )
        pre = listed_payload(
            release_id=91, tag="v0.8.0", prerelease=True, immutable=False, published_at=None
        )
        result, outputs = self._snapshot(releases=[draft, pre, listed_payload()])
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["source_sha"], SOURCE_SHA)

        directory = self.root / "oversized"
        write_capture_directory(directory, snapshot_documents())
        path = directory / "releases.json"
        data = path.read_bytes()
        path.write_bytes(data + b" " * (4 * 1024 * 1024 + 1 - len(data)))
        result, outputs = _invoke(
            self.root,
            [
                "snapshot",
                "--captures",
                str(directory),
                "--tag",
                TAG,
                "--destination",
                str(self.root / "unused2"),
            ],
        )
        self._assert_failed(result, outputs)
        self.assertIn("bounded read", result.stderr)

    def test_verify_refuses_remote_drift_and_local_tamper_without_rewriting(self) -> None:
        destination = self.root / "destination"
        write_bundle(destination / "bundle")
        bundle = destination / "bundle"
        drifted = self.root / "drifted"
        write_capture_directory(drifted, snapshot_documents(source_sha=OTHER_SHA))
        bundle_before = tree_snapshot(bundle)
        before_tree = tree_snapshot(self.before)
        result, outputs = self._verify(self.before, drifted, bundle)
        self._assert_failed(result, outputs)
        self.assertEqual(tree_snapshot(bundle), bundle_before)
        self.assertEqual(tree_snapshot(self.before), before_tree)
        self.assertEqual(list(self.root.glob(".homebrew-release-*")), [])

        drifted_assets = asset_records()
        drifted_assets[0]["digest"] = "sha256:" + "0" * 64
        directory = self.root / "drifted-assets"
        write_capture_directory(directory, snapshot_documents(assets=drifted_assets))
        result, outputs = self._verify(self.before, directory, bundle)
        self._assert_failed(result, outputs)
        self.assertEqual(tree_snapshot(bundle), bundle_before)

        formula = bundle / "SHA256SUMS"
        original = formula.read_bytes()
        formula.write_bytes(b"tampered\n")
        tampered_tree = tree_snapshot(bundle)
        result, outputs = self._verify(self.before, self.after, bundle)
        self._assert_failed(result, outputs)
        self.assertEqual(tree_snapshot(bundle), tampered_tree)
        self.assertNotEqual(formula.read_bytes(), original)
        formula.write_bytes(original)

        (bundle / "extra.txt").write_bytes(b"extra\n")
        extra_tree = tree_snapshot(bundle)
        result, outputs = self._verify(self.before, self.after, bundle)
        self._assert_failed(result, outputs)
        self.assertEqual(tree_snapshot(bundle), extra_tree)
        self.assertIn("extra.txt", [path.name for path in bundle.iterdir()])


if __name__ == "__main__":
    unittest.main()
