"""Public CLI tests for unsigned and signed artifact identity binding."""

from __future__ import annotations

import hashlib
import json
import os
import unittest
from pathlib import Path

from test_lane_capture_fixtures import write_retained_release_captures
from test_lane_fixtures import (
    RELEASE_ID,
    REPOSITORY_ID,
    RUN_ATTEMPT,
    RUN_ID,
    SIGNED_FILES,
    SOURCE_SHA,
    TAG,
    UNSIGNED_ARTIFACT_DIGEST,
    UNSIGNED_ARTIFACT_ID,
    create_workspace,
    lane_artifact_name,
    write_bundle_files,
)
from test_lane_helpers import (
    bind_signed_args,
    bind_unsigned_args,
    cleanup_workspace,
    dist_files,
    make_unsigned,
    verify_artifact_args,
)


class BindUnsignedTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)

    def test_bind_unsigned_selects_exact_five_and_verifies_identity(self) -> None:
        dist = self.workspace.root / "dist"
        write_bundle_files(dist, dist_files())
        (dist / "metadata.json").write_text("{}", encoding="utf-8")
        (dist / "chameleon").write_text("binary", encoding="utf-8")
        unsigned_dir = self.workspace.root / "unsigned-artifact"
        result, outputs = self.workspace.invoke(bind_unsigned_args(dist, unsigned_dir), "bind.txt")
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(outputs["artifact_name"], lane_artifact_name("unsigned"))
        self.assertEqual(outputs["bundle_path"], str(unsigned_dir / "bundle"))
        self.assertEqual(outputs["identity_path"], str(unsigned_dir / "identity.json"))
        self.assertEqual(
            sorted(p.name for p in unsigned_dir.iterdir()), ["bundle", "identity.json"]
        )
        self.assertEqual(
            sorted(p.name for p in (unsigned_dir / "bundle").iterdir()),
            sorted(dist_files()),
        )
        identity = json.loads((unsigned_dir / "identity.json").read_text(encoding="utf-8"))
        self.assertEqual(identity["state"], "unsigned")
        self.assertEqual(identity["repository_id"], REPOSITORY_ID)
        self.assertEqual(identity["source_sha"], SOURCE_SHA)
        self.assertEqual(identity["tag"], TAG)
        self.assertEqual(identity["release_id"], RELEASE_ID)
        self.assertEqual(identity["producer_run_id"], RUN_ID)
        self.assertEqual(identity["producer_run_attempt"], RUN_ATTEMPT)
        for name, content in dist_files().items():
            self.assertEqual(identity["files"][name]["size"], len(content))
            self.assertEqual(identity["files"][name]["sha256"], hashlib.sha256(content).hexdigest())
        verified, verified_outputs = self.workspace.invoke(
            verify_artifact_args(unsigned_dir, outputs["artifact_name"], "unsigned"),
            "verify.txt",
        )
        self.assertEqual(verified.returncode, 0, verified.stderr)
        self.assertEqual(
            verified_outputs,
            {
                "tag": TAG,
                "release_id": str(RELEASE_ID),
                "version": "0.1.0",
                "source_sha": SOURCE_SHA,
            },
        )

    def test_bind_unsigned_refuses_missing_symlink_and_existing_output(self) -> None:
        dist = self.workspace.root / "dist"
        write_bundle_files(dist, dist_files())
        missing = self.workspace.root / "missing-dist"
        write_bundle_files(missing, dist_files())
        (missing / "chameleon_0.1.0_linux_amd64.tar.gz").unlink()
        symlinked = self.workspace.root / "symlink-dist"
        write_bundle_files(symlinked, dist_files())
        target = symlinked / "chameleon_0.1.0_darwin_arm64.tar.gz"
        real = symlinked / "real.tar.gz"
        target.rename(real)
        os.symlink(real, target)
        existing = self.workspace.root / "existing"
        existing.mkdir()
        cases = {
            "missing": bind_unsigned_args(missing, self.workspace.root / "out-missing"),
            "symlink": bind_unsigned_args(symlinked, self.workspace.root / "out-symlink"),
            "existing": bind_unsigned_args(dist, existing),
        }
        for name, arguments in cases.items():
            with self.subTest(case=name):
                result, outputs = self.workspace.invoke(arguments, f"{name}.txt")
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})


class BindSignedTests(unittest.TestCase):
    def setUp(self) -> None:
        self.workspace = create_workspace()
        self.addCleanup(cleanup_workspace, self.workspace)

    def _bind_signed_fixture(self, signed_dir: Path) -> tuple[Path, str]:
        unsigned_dir, _ = make_unsigned(self.workspace)
        signature = self.workspace.root / "SHA256SUMS.sig"
        signature.write_bytes(SIGNED_FILES["SHA256SUMS.sig"])
        result, outputs = self.workspace.invoke(
            bind_signed_args(unsigned_dir, signature, signed_dir), "signed.txt"
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        return unsigned_dir, outputs["artifact_name"]

    def test_bind_signed_preserves_unsigned_bytes_and_binds_actual_signer_attempt(self) -> None:
        unsigned_dir, unsigned_name = make_unsigned(
            self.workspace, "unsigned-attempt1", **{"run-attempt": "1"}
        )
        self.assertEqual(unsigned_name, lane_artifact_name("unsigned", attempt=1))
        before = {
            path.name: hashlib.sha256(path.read_bytes()).hexdigest()
            for path in (unsigned_dir / "bundle").iterdir()
        }
        signature = self.workspace.root / "SHA256SUMS.sig"
        signature.write_bytes(SIGNED_FILES["SHA256SUMS.sig"])
        signed_dir = self.workspace.root / "signed-artifact"
        result, outputs = self.workspace.invoke(
            bind_signed_args(unsigned_dir, signature, signed_dir, run_attempt=2),
            "signed.txt",
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        expected_name = lane_artifact_name("signed", attempt=2)
        self.assertEqual(outputs["artifact_name"], expected_name)
        after = {
            path.name: hashlib.sha256(path.read_bytes()).hexdigest()
            for path in (signed_dir / "bundle").iterdir()
        }
        self.assertEqual(set(after), set(SIGNED_FILES))
        for name, digest in before.items():
            self.assertEqual(after[name], digest)
        identity = json.loads((signed_dir / "identity.json").read_text(encoding="utf-8"))
        self.assertEqual(identity["state"], "signed")
        self.assertEqual(identity["artifact_name"], expected_name)
        self.assertEqual(identity["producer_run_id"], RUN_ID)
        self.assertEqual(identity["producer_run_attempt"], 2)
        self.assertEqual(identity["unsigned_artifact_id"], UNSIGNED_ARTIFACT_ID)
        self.assertEqual(identity["unsigned_artifact_digest"], UNSIGNED_ARTIFACT_DIGEST)
        self.assertEqual(
            identity["files"]["SHA256SUMS.sig"]["size"],
            len(SIGNED_FILES["SHA256SUMS.sig"]),
        )
        captures = self.workspace.root / "release-captures"
        write_retained_release_captures(captures)
        verified, verified_outputs = self.workspace.invoke(
            verify_artifact_args(signed_dir, expected_name, "signed", release_captures=captures),
            "verify.txt",
        )
        self.assertEqual(verified.returncode, 0, verified.stderr)
        self.assertEqual(verified_outputs["release_id"], str(RELEASE_ID))
        stale_args = verify_artifact_args(signed_dir, expected_name, "signed")
        stale_args[stale_args.index("--producer-run-attempt") + 1] = "1"
        stale, outputs = self.workspace.invoke(stale_args, "stale.txt")
        self.assertNotEqual(stale.returncode, 0)
        self.assertTrue(stale.stderr.strip())
        self.assertNotIn("Traceback", stale.stderr)
        self.assertEqual(outputs, {})

    def test_bind_signed_refuses_defects_and_bad_producer_provenance(self) -> None:
        for name in (
            "changed-file",
            "empty-signature",
            "existing-output",
            "wrong-run",
            "stale-attempt",
        ):
            unsigned_dir, _ = make_unsigned(self.workspace, f"{name}-unsigned")
            signature = self.workspace.root / f"{name}.sig"
            signature.write_bytes(SIGNED_FILES["SHA256SUMS.sig"])
            output_dir = self.workspace.root / f"{name}-signed"
            if name == "changed-file":
                (unsigned_dir / "bundle" / "SHA256SUMS").write_bytes(b"changed\n")
            elif name == "empty-signature":
                signature.write_bytes(b"")
            elif name == "existing-output":
                output_dir.mkdir()
            arguments = bind_signed_args(unsigned_dir, signature, output_dir)
            if name == "wrong-run":
                arguments = bind_signed_args(unsigned_dir, signature, output_dir, run_id=RUN_ID + 1)
            elif name == "stale-attempt":
                arguments = bind_signed_args(unsigned_dir, signature, output_dir, run_attempt=1)
            with self.subTest(case=name):
                result, outputs = self.workspace.invoke(arguments, f"{name}.txt")
                self.assertNotEqual(result.returncode, 0)
                self.assertTrue(result.stderr.strip())
                self.assertNotIn("Traceback", result.stderr)
                self.assertEqual(outputs, {})

    def test_verify_artifact_refuses_identity_tampering(self) -> None:
        signed_dir = self.workspace.root / "signed-artifact"
        _, good_name = self._bind_signed_fixture(signed_dir)
        original = (signed_dir / "identity.json").read_text(encoding="utf-8")
        payload = json.loads(original)
        payload["source_sha"] = "2" * 40
        (signed_dir / "identity.json").write_text(json.dumps(payload), encoding="utf-8")
        result, outputs = self.workspace.invoke(
            verify_artifact_args(signed_dir, good_name, "signed"), "identity-source.txt"
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        payload = json.loads(original)
        payload["producer_run_attempt"] = 9
        (signed_dir / "identity.json").write_text(json.dumps(payload), encoding="utf-8")
        result, outputs = self.workspace.invoke(
            verify_artifact_args(signed_dir, good_name, "signed"), "identity-attempt.txt"
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        (signed_dir / "identity.json").write_text(original, encoding="utf-8")
        result, outputs = self.workspace.invoke(
            verify_artifact_args(signed_dir, good_name, "signed", source_sha="2" * 40),
            "wrong-source.txt",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        result, outputs = self.workspace.invoke(
            verify_artifact_args(
                signed_dir,
                lane_artifact_name("signed", source_sha="2" * 40),
                "signed",
            ),
            "wrong-name.txt",
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})

    def test_verify_artifact_refuses_layout_tampering(self) -> None:
        signed_dir = self.workspace.root / "signed-artifact"
        _, good_name = self._bind_signed_fixture(signed_dir)
        extra = signed_dir / "extra.txt"
        extra.write_text("extra\n", encoding="utf-8")
        result, outputs = self.workspace.invoke(
            verify_artifact_args(signed_dir, good_name, "signed"), "extra-root.txt"
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        extra.unlink()
        bundle_extra = signed_dir / "bundle" / "extra.txt"
        bundle_extra.write_text("extra\n", encoding="utf-8")
        result, outputs = self.workspace.invoke(
            verify_artifact_args(signed_dir, good_name, "signed"), "extra-bundle.txt"
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})
        bundle_extra.unlink()
        (signed_dir / "bundle" / "SHA256SUMS.sig").unlink()
        result, outputs = self.workspace.invoke(
            verify_artifact_args(signed_dir, good_name, "signed"), "missing-sig.txt"
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(outputs, {})


if __name__ == "__main__":
    unittest.main()
