"""Container-owned GnuPG subkey-only and full-primary availability tests."""

from __future__ import annotations

import shutil
import tempfile
import unittest
from pathlib import Path

from test_gpg_fixtures import create_ephemeral_identity
from test_signing_fixtures import (
    copy_signing_source,
    export_secret,
    import_secret,
    kill_gpg_home,
    run_signing_check,
)


class RealGpgSigningTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-signing-gpg-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.identity = create_ephemeral_identity()
        cls.addClassCleanup(cls.identity.cleanup)
        cls.source = copy_signing_source(
            cls.root / "synthetic-source",
            cls.identity.primary,
            cls.identity.subkey,
        )

    def _import_home(self, name: str, *, subkeys_only: bool) -> tuple[Path, Path]:
        workspace = self.root / name
        workspace.mkdir()
        export_path = workspace / "secret-export.gpg"
        data = export_secret(self.identity, workspace, subkeys_only=subkeys_only)
        export_path.write_bytes(data)
        home = workspace / "gnupg"
        import_secret(workspace, home, export_path)
        self.addCleanup(kill_gpg_home, workspace, home)
        return workspace, home

    def test_subkey_only_secret_listing_passes_isolated_availability_check(self) -> None:
        workspace, home = self._import_home("subkey-only", subkeys_only=True)
        result = run_signing_check(
            self.source,
            workspace,
            home,
            self.identity.primary,
            self.identity.subkey,
        )
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertIn("check-secret verified", result.stdout)
        self.assertEqual(list(workspace.rglob("__pycache__")), [])

    def test_full_primary_secret_export_is_rejected_before_signing(self) -> None:
        workspace, home = self._import_home("full-primary", subkeys_only=False)
        result = run_signing_check(
            self.source,
            workspace,
            home,
            self.identity.primary,
            self.identity.subkey,
        )
        self.assertNotEqual(result.returncode, 0)
        self.assertTrue(result.stderr.strip())
        self.assertNotIn("Traceback", result.stderr)
        self.assertNotIn(self.identity.primary, result.stdout)


if __name__ == "__main__":
    unittest.main()
