"""Public command scenarios for the verified-bundle-to-formula boundary."""

from __future__ import annotations

import os
import shutil
import stat
import subprocess
import tempfile
import unittest
from pathlib import Path

from test_go_fixtures import create_tiny_project, file_sha256
from test_gpg_fixtures import create_ephemeral_identity
from test_homebrew_fixtures import (
    FIXED_MTIME_NS,
    SENTINEL_BYTES,
    SENTINEL_MODE,
    HomebrewFixture,
    copy_homebrew_source,
    create_tap,
    expected_formula_lines,
    expected_platform_blocks,
    freeze_mtime,
    read_outputs,
    write_file,
    write_sentinel,
)


class HomebrewFormulaCommandTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-homebrew-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        project = create_tiny_project(cls.root / "tiny-project")
        identity = create_ephemeral_identity()
        cls.addClassCleanup(identity.cleanup)
        source = copy_homebrew_source(cls.root / "source", identity=identity)
        cls.cli = HomebrewFixture(cls.root, source, project, identity)

    def _assert_refused(self, result: subprocess.CompletedProcess[str], outputs: Path) -> None:
        self.assertEqual(result.returncode, 1)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertEqual(result.stdout, "")
        self.assertFalse(outputs.exists())

    def _assert_unchanged(self, path: Path, data: bytes, mode: int) -> None:
        self.assertEqual(path.read_bytes(), data)
        self.assertEqual(stat.S_IMODE(path.stat().st_mode), mode)

    def _assert_outputs(self, path: Path, action: str, version: str, tag: str) -> None:
        self.assertEqual(read_outputs(path), self.cli.expected_outputs(action, version, tag))

    def _assert_formula_contract(self, formula: str, version: str, bundle: Path) -> None:
        for expected in expected_formula_lines(version, bundle):
            self.assertIn(expected, formula)
        for block in expected_platform_blocks(version, bundle):
            self.assertIn(block, formula)
        self.assertNotIn("LICENSE-MIT", formula)
        self.assertNotIn("latest", formula)
        self.assertEqual(formula.count('url "'), 4)
        self.assertEqual(formula.count('sha256 "'), 4)

    def test_verified_bundle_creates_only_formula_with_safe_outputs(self) -> None:
        work = self.cli.work("verified-create")
        tap, sentinel = create_tap(work / "tap")
        bundle = self.cli.bundle(work / "bundle", "0.1.0")
        outputs = work / "outputs.txt"
        result = self.cli.invoke(work, bundle, "v0.1.0", tap, outputs)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertEqual(result.stderr, "")
        formula = tap / "Formula" / "chameleon.rb"
        self.assertTrue(formula.is_file())
        self.assertEqual(stat.S_IMODE(formula.stat().st_mode), 0o644)
        self._assert_formula_contract(formula.read_text(encoding="utf-8"), "0.1.0", bundle)
        self.assertEqual(
            sorted(path.relative_to(tap).as_posix() for path in tap.rglob("*")),
            ["Formula", "Formula/chameleon.rb", "sentinel.txt"],
        )
        self._assert_unchanged(sentinel, SENTINEL_BYTES, SENTINEL_MODE)
        self._assert_outputs(outputs, "created", "0.1.0", "v0.1.0")

    def test_version_progression_create_noop_update_and_downgrade_refusal(self) -> None:
        work = self.cli.work("version-progression")
        tap, sentinel = create_tap(work / "tap")
        bundle_010 = self.cli.bundle(work / "bundle-0.1.0", "0.1.0")
        bundle_100 = self.cli.bundle(work / "bundle-0.10.0", "0.10.0")
        bundle_020 = self.cli.bundle(work / "bundle-0.2.0", "0.2.0")
        created = self.cli.invoke(work, bundle_010, "v0.1.0", tap, work / "create.txt")
        self.assertEqual(created.returncode, 0, created.stderr)
        self._assert_outputs(work / "create.txt", "created", "0.1.0", "v0.1.0")
        formula = tap / "Formula" / "chameleon.rb"
        freeze_mtime(formula)
        before_stat = formula.stat()
        before_bytes = formula.read_bytes()
        unchanged = self.cli.invoke(work, bundle_010, "v0.1.0", tap, work / "noop.txt")
        self.assertEqual(unchanged.returncode, 0, unchanged.stderr)
        self._assert_outputs(work / "noop.txt", "unchanged", "0.1.0", "v0.1.0")
        self.assertEqual(formula.read_bytes(), before_bytes)
        after_stat = formula.stat()
        self.assertEqual(after_stat.st_mtime_ns, FIXED_MTIME_NS)
        self.assertEqual(after_stat.st_ino, before_stat.st_ino)
        self.assertEqual(stat.S_IMODE(after_stat.st_mode), 0o644)
        updated = self.cli.invoke(work, bundle_100, "v0.10.0", tap, work / "update.txt")
        self.assertEqual(updated.returncode, 0, updated.stderr)
        self._assert_outputs(work / "update.txt", "updated", "0.10.0", "v0.10.0")
        updated_bytes = formula.read_bytes()
        self._assert_formula_contract(updated_bytes.decode("utf-8"), "0.10.0", bundle_100)
        self.assertNotIn("chameleon_0.1.0_", updated_bytes.decode("utf-8"))
        updated_stat = formula.stat()
        refused = self.cli.invoke(work, bundle_020, "v0.2.0", tap, work / "refuse.txt")
        self._assert_refused(refused, work / "refuse.txt")
        self.assertEqual(formula.read_bytes(), updated_bytes)
        self.assertEqual(formula.stat().st_mtime_ns, updated_stat.st_mtime_ns)
        self.assertEqual(stat.S_IMODE(formula.stat().st_mode), 0o644)
        self._assert_unchanged(sentinel, SENTINEL_BYTES, SENTINEL_MODE)

    def test_same_version_altered_formula_conflicts_without_rewrite(self) -> None:
        work = self.cli.work("same-version-conflict")
        tap, sentinel = create_tap(work / "tap")
        bundle = self.cli.bundle(work / "bundle", "0.1.0")
        created = self.cli.invoke(work, bundle, "v0.1.0", tap, work / "create.txt")
        self.assertEqual(created.returncode, 0, created.stderr)
        formula = tap / "Formula" / "chameleon.rb"
        original = file_sha256(bundle / "chameleon_0.1.0_darwin_arm64.tar.gz")
        altered = original[:-1] + ("0" if original[-1] != "0" else "1")
        text = formula.read_text(encoding="utf-8")
        self.assertEqual(text.count(original), 1)
        formula.write_bytes(text.replace(original, altered).encode("utf-8"))
        freeze_mtime(formula)
        altered_bytes = formula.read_bytes()
        result = self.cli.invoke(work, bundle, "v0.1.0", tap, work / "conflict.txt")
        self._assert_refused(result, work / "conflict.txt")
        self.assertEqual(formula.read_bytes(), altered_bytes)
        self.assertEqual(formula.stat().st_mtime_ns, FIXED_MTIME_NS)
        self.assertEqual(stat.S_IMODE(formula.stat().st_mode), 0o644)
        self._assert_unchanged(sentinel, SENTINEL_BYTES, SENTINEL_MODE)

    def test_unknown_and_mixed_formula_layouts_conflict_without_overwrite(self) -> None:
        work = self.cli.work("layout-conflict")
        bundle = self.cli.bundle(work / "bundle", "0.1.0")
        seed, _ = create_tap(work / "seed")
        seeded = self.cli.invoke(work, bundle, "v0.1.0", seed, work / "seed.txt")
        self.assertEqual(seeded.returncode, 0, seeded.stderr)
        canonical = (seed / "Formula" / "chameleon.rb").read_text(encoding="utf-8")
        first_url = (
            "https://github.com/soulcodex/chameleon/releases/download/v0.1.0/"
            "chameleon_0.1.0_darwin_arm64.tar.gz"
        )
        mixed_url = first_url.replace("v0.1.0", "v0.2.0").replace("_0.1.0_", "_0.2.0_")
        cases = {
            "unknown-ruby": f'class Chameleon < Formula\n  url "{first_url}"\nend\n',
            "mixed-versions": canonical.replace(first_url, mixed_url, 1),
            "latest-urls": canonical.replace(
                "releases/download/v0.1.0/", "releases/download/latest/"
            ),
        }
        for name, content in cases.items():
            with self.subTest(case=name):
                case_work = self.cli.work(name)
                tap, sentinel = create_tap(case_work / "tap")
                parent = tap / "Formula"
                parent.mkdir()
                sibling = parent / "other.rb"
                write_file(sibling, b"other formula\n")
                formula = parent / "chameleon.rb"
                write_file(formula, content.encode("utf-8"))
                freeze_mtime(formula)
                outputs = case_work / "outputs.txt"
                result = self.cli.invoke(case_work, bundle, "v0.1.0", tap, outputs)
                self._assert_refused(result, outputs)
                self._assert_unchanged(formula, content.encode("utf-8"), SENTINEL_MODE)
                self.assertEqual(formula.stat().st_mtime_ns, FIXED_MTIME_NS)
                self._assert_unchanged(sibling, b"other formula\n", SENTINEL_MODE)
                self._assert_unchanged(sentinel, SENTINEL_BYTES, SENTINEL_MODE)
                names = sorted(path.name for path in parent.iterdir())
                self.assertEqual(names, ["chameleon.rb", "other.rb"])

    def test_untrusted_bundles_refuse_before_formula_creation_or_mutation(self) -> None:
        work = self.cli.work("untrusted")
        valid_010 = self.cli.bundle(work / "valid-0.1.0", "0.1.0")
        valid_020 = self.cli.bundle(work / "valid-0.2.0", "0.2.0")
        existing_tap, sentinel = create_tap(work / "existing-tap")
        created = self.cli.invoke(work, valid_010, "v0.1.0", existing_tap, work / "create.txt")
        self.assertEqual(created.returncode, 0, created.stderr)
        existing_formula = existing_tap / "Formula" / "chameleon.rb"
        freeze_mtime(existing_formula)
        existing_bytes = existing_formula.read_bytes()
        changed = work / "changed-bundle"
        shutil.copytree(valid_020, changed)
        archive = changed / "chameleon_0.2.0_linux_arm64.tar.gz"
        archive.write_bytes(archive.read_bytes() + b"tamper")
        invalid = work / "invalid-signature-bundle"
        shutil.copytree(valid_020, invalid)
        write_file(invalid / "SHA256SUMS.sig", b"invalid signature\n")
        for name, bundle in (("changed-archive", changed), ("invalid-signature", invalid)):
            with self.subTest(case=f"{name}-fresh"):
                case_work = self.cli.work(f"fresh-{name}")
                tap, fresh_sentinel = create_tap(case_work / "tap")
                outputs = case_work / "outputs.txt"
                result = self.cli.invoke(case_work, bundle, "v0.2.0", tap, outputs)
                self._assert_refused(result, outputs)
                names = [path.name for path in sorted(tap.iterdir())]
                self.assertEqual(names, ["sentinel.txt"])
                self._assert_unchanged(fresh_sentinel, SENTINEL_BYTES, SENTINEL_MODE)
            with self.subTest(case=f"{name}-existing"):
                outputs = work / f"{name}-outputs.txt"
                result = self.cli.invoke(work, bundle, "v0.2.0", existing_tap, outputs)
                self._assert_refused(result, outputs)
                self._assert_unchanged(existing_formula, existing_bytes, 0o644)
                self.assertEqual(existing_formula.stat().st_mtime_ns, FIXED_MTIME_NS)
                self._assert_unchanged(sentinel, SENTINEL_BYTES, SENTINEL_MODE)
                names = sorted(path.name for path in (existing_tap / "Formula").iterdir())
                self.assertEqual(names, ["chameleon.rb"])

    def test_destination_symlinks_refuse_without_touching_targets(self) -> None:
        work = self.cli.work("destination-symlinks")
        bundle = self.cli.bundle(work / "bundle", "0.10.0")
        tap, root_sentinel = create_tap(work / "tap-parent")
        outside = work / "outside-parent"
        outside.mkdir()
        outside_formula = outside / "chameleon.rb"
        write_file(outside_formula, b"outside formula\n")
        outside_sentinel = outside / "keep.txt"
        write_sentinel(outside_sentinel)
        parent_link = tap / "Formula"
        parent_link.symlink_to(outside, target_is_directory=True)
        outputs = work / "parent-outputs.txt"
        result = self.cli.invoke(work, bundle, "v0.10.0", tap, outputs)
        self._assert_refused(result, outputs)
        self.assertEqual(os.readlink(parent_link), str(outside))
        self._assert_unchanged(outside_formula, b"outside formula\n", SENTINEL_MODE)
        self._assert_unchanged(outside_sentinel, SENTINEL_BYTES, SENTINEL_MODE)
        self._assert_unchanged(root_sentinel, SENTINEL_BYTES, SENTINEL_MODE)
        names = sorted(path.name for path in tap.iterdir())
        self.assertEqual(names, ["Formula", "sentinel.txt"])
        tap, root_sentinel = create_tap(work / "tap-file")
        parent = tap / "Formula"
        parent.mkdir()
        sibling = parent / "other.rb"
        write_file(sibling, b"other formula\n")
        outside_file = work / "outside-target.rb"
        write_file(outside_file, b"outside target\n")
        formula_link = parent / "chameleon.rb"
        formula_link.symlink_to(outside_file)
        outputs = work / "file-outputs.txt"
        result = self.cli.invoke(work, bundle, "v0.10.0", tap, outputs)
        self._assert_refused(result, outputs)
        self.assertEqual(os.readlink(formula_link), str(outside_file))
        self._assert_unchanged(outside_file, b"outside target\n", SENTINEL_MODE)
        self._assert_unchanged(sibling, b"other formula\n", SENTINEL_MODE)
        self._assert_unchanged(root_sentinel, SENTINEL_BYTES, SENTINEL_MODE)
        names = sorted(path.name for path in parent.iterdir())
        self.assertEqual(names, ["chameleon.rb", "other.rb"])

    def test_invalid_tap_root_and_non_directory_or_non_regular_paths_refuse(self) -> None:
        work = self.cli.work("destination-invalid")
        bundle = self.cli.bundle(work / "bundle", "0.10.0")
        missing = work / "missing"
        outputs = work / "missing.txt"
        result = self.cli.invoke(work, bundle, "v0.10.0", missing, outputs)
        self._assert_refused(result, outputs)
        self.assertFalse(missing.exists())
        real, target_sentinel = create_tap(work / "real")
        root_link = work / "tap-link"
        root_link.symlink_to(real, target_is_directory=True)
        outputs = work / "link.txt"
        result = self.cli.invoke(work, bundle, "v0.10.0", root_link, outputs)
        self._assert_refused(result, outputs)
        self.assertTrue(root_link.is_symlink())
        self._assert_unchanged(target_sentinel, SENTINEL_BYTES, SENTINEL_MODE)
        self.assertEqual([path.name for path in sorted(real.iterdir())], ["sentinel.txt"])
        tap = work / "tap-parent-file"
        tap.mkdir()
        parent_file = tap / "Formula"
        write_file(parent_file, b"parent file\n")
        outputs = work / "parent-file.txt"
        result = self.cli.invoke(work, bundle, "v0.10.0", tap, outputs)
        self._assert_refused(result, outputs)
        self._assert_unchanged(parent_file, b"parent file\n", SENTINEL_MODE)
        self.assertEqual([path.name for path in sorted(tap.iterdir())], ["Formula"])
        tap, _ = create_tap(work / "tap-formula-dir")
        parent = tap / "Formula"
        parent.mkdir()
        formula_dir = parent / "chameleon.rb"
        formula_dir.mkdir()
        inner = formula_dir / "keep.txt"
        write_sentinel(inner)
        outputs = work / "formula-dir.txt"
        result = self.cli.invoke(work, bundle, "v0.10.0", tap, outputs)
        self._assert_refused(result, outputs)
        self.assertTrue(formula_dir.is_dir())
        self._assert_unchanged(inner, SENTINEL_BYTES, SENTINEL_MODE)
        self.assertEqual([path.name for path in sorted(parent.iterdir())], ["chameleon.rb"])


if __name__ == "__main__":
    unittest.main()
