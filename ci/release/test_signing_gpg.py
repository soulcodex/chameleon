"""Container-owned GnuPG subkey-only and full-primary availability tests."""

from __future__ import annotations

import shutil
import tempfile
import unittest
from pathlib import Path

import release_signing
from test_gpg_fixtures import create_ephemeral_identity
from test_signing_fixtures import (
    capture_secret_listing,
    export_secret,
    import_secret,
    kill_gpg_home,
)


class RealGpgSigningTests(unittest.TestCase):
    @classmethod
    def setUpClass(cls) -> None:
        cls.root = Path(tempfile.mkdtemp(prefix="cv-signing-gpg-"))
        cls.addClassCleanup(shutil.rmtree, cls.root, ignore_errors=True)
        cls.identity = create_ephemeral_identity()
        cls.addClassCleanup(cls.identity.cleanup)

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
        listing = capture_secret_listing(workspace, home).read_text(encoding="utf-8")
        release_signing.validate_secret_records(
            listing,
            self.identity.primary,
            self.identity.subkey,
        )

    def test_full_primary_secret_export_is_rejected_before_signing(self) -> None:
        workspace, home = self._import_home("full-primary", subkeys_only=False)
        listing = capture_secret_listing(workspace, home).read_text(encoding="utf-8")
        with self.assertRaises(release_signing.SigningError) as raised:
            release_signing.validate_secret_records(
                listing,
                self.identity.primary,
                self.identity.subkey,
            )
        message = str(raised.exception)
        self.assertIn("private primary key material must be unavailable", message)
        self.assertNotIn(self.identity.primary, message)


if __name__ == "__main__":
    unittest.main()
