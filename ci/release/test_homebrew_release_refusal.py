"""Refusal tests for captured published-release state defects."""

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
    write_capture_directory,
)
from test_process_fixtures import base_env, run_text_process
from test_verifier_fixtures import RELEASE_DIR

CLI = RELEASE_DIR / "homebrew_release.py"


class PublishedReleaseRefusalTests(unittest.TestCase):
    def setUp(self) -> None:
        self.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-release-refusal-"))
        self.addCleanup(shutil.rmtree, self.root, ignore_errors=True)

    def _snapshot(
        self, **kwargs: object
    ) -> tuple[subprocess.CompletedProcess[str], dict[str, str]]:
        directory = self.root / "captures"
        if directory.exists():
            shutil.rmtree(directory)
        write_capture_directory(directory, snapshot_documents(**kwargs))
        output_path = self.root / "outputs.txt"
        if output_path.exists():
            output_path.unlink()
        env = base_env(self.root)
        env["PYTHONDONTWRITEBYTECODE"] = "1"
        result = run_text_process(
            [
                sys.executable,
                "-B",
                str(CLI),
                "snapshot",
                "--captures",
                str(directory),
                "--tag",
                TAG,
                "--destination",
                str(self.root / "destination"),
                "--outputs",
                str(output_path),
            ],
            env,
            self.root,
        )
        outputs: dict[str, str] = {}
        if output_path.exists():
            for line in output_path.read_text(encoding="utf-8").splitlines():
                key, separator, value = line.partition("=")
                if separator:
                    outputs[key] = value
        return result, outputs

    def test_snapshot_refuses_captured_identity_asset_and_currency_drift(self) -> None:
        cases: dict[str, dict[str, object]] = {
            "repository": {"repository": {"id": 99, "full_name": "soulcodex/chameleon"}},
            "annotated-tag": {
                "tag_ref": {
                    "ref": f"refs/tags/{TAG}",
                    "object": {"type": "tag", "sha": SOURCE_SHA},
                }
            },
            "tag-source": {
                "tag_ref": {
                    "ref": f"refs/tags/{TAG}",
                    "object": {"type": "commit", "sha": OTHER_SHA},
                }
            },
            "commit-source": {"commit": {"sha": OTHER_SHA, "commit": {"message": "x"}}},
            "by-tag-id": {
                "by_tag": release_payload(release_id=78),
                "release": release_payload(release_id=77),
            },
            "draft": {"release": release_payload(draft=True, published_at=None)},
            "prerelease": {"release": release_payload(prerelease=True)},
            "non-immutable": {"release": release_payload(immutable=False)},
            "missing-published-at": {"release": release_payload(published_at=None)},
            "missing-asset": {"assets": asset_records()[:-1]},
            "extra-asset": {
                "assets": [
                    *asset_records(),
                    {
                        "id": 1999,
                        "name": "extra.bin",
                        "state": "uploaded",
                        "size": 1,
                        "digest": "sha256:" + "0" * 64,
                    },
                ]
            },
            "duplicate-asset-id": {
                "assets": [
                    asset_records()[0],
                    {**asset_records()[1], "id": asset_records()[0]["id"]},
                    *asset_records()[2:],
                ]
            },
            "starter-asset": {
                "assets": [{**asset_records()[0], "state": "starter"}, *asset_records()[1:]]
            },
            "missing-digest": {
                "assets": [{**asset_records()[0], "digest": None}, *asset_records()[1:]]
            },
            "zero-size": {"assets": [{**asset_records()[0], "size": 0}, *asset_records()[1:]]},
            "superseded": {
                "releases": [
                    listed_payload(),
                    listed_payload(release_id=88, tag="v0.2.0"),
                ]
            },
            "newer-not-immutable": {
                "releases": [
                    listed_payload(),
                    listed_payload(release_id=88, tag="v0.2.0", immutable=False),
                ]
            },
            "duplicate-version": {
                "releases": [
                    listed_payload(),
                    listed_payload(release_id=89),
                ]
            },
            "too-many-pages": {"releases": [[] for _ in range(101)]},
            "oversized-page": {"releases": [[listed_payload() for _ in range(101)]]},
        }
        for name, overrides in cases.items():
            with self.subTest(case=name):
                result, outputs = self._snapshot(**overrides)
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
