"""Public setup.sh install, source-build and partial-failure tests."""

from __future__ import annotations

import shutil
import unittest
from pathlib import Path

from .test_quality_fixtures import (
    cleanup_root,
    current_host_id,
    module_proxy_dir,
    tree_snapshot,
)
from .test_setup_fixtures import (
    SetupWorkspace,
    create_go_state,
    create_setup_workspace,
    install_go_links,
    install_just_fixture,
    run_setup,
    setup_mode_path,
    setup_path,
    write_external_go_wrapper,
    write_go_wrapper,
)


class SetupInstallTests(unittest.TestCase):
    def _cold(self, name: str, proxy_dir: Path | None = None) -> SetupWorkspace:
        workspace = create_setup_workspace(f"cv-setup-install-{name}-", current_host_id())
        self.addCleanup(cleanup_root, workspace.fixture)
        write_go_wrapper(workspace, proxy_dir=proxy_dir)
        install_just_fixture(workspace)
        return workspace

    def test_install_without_go_on_path_builds_deadcode_from_managed_go(self) -> None:
        workspace = self._cold("cold", module_proxy_dir())
        self.assertIsNone(shutil.which("go", path=setup_path(workspace)))
        before_owner = tree_snapshot(workspace.fixture.owner_home)
        result = run_setup(workspace, ["--install"])
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertRegex(result.stdout, r"relinked go\s+1\.27\.5")
        self.assertRegex(result.stdout, r"installed deadcode\s+0\.54\.0")
        self.assertEqual(tree_snapshot(workspace.fixture.owner_home), before_owner)
        self.assertFalse(workspace.curl_marker.exists())
        self.assertEqual(list((workspace.repo / ".tools").glob(".scratch.*")), [])
        mode = setup_mode_path(workspace.repo, workspace.host_id)
        self.assertTrue(mode.read_text(encoding="utf-8").startswith("off "))
        link = workspace.repo / ".tools" / "bin" / "deadcode"
        self.assertTrue(link.is_symlink())
        self.assertEqual(link.readlink(), Path("../tools/deadcode-0.54.0/deadcode"))
        binary = workspace.repo / ".tools" / "tools" / "deadcode-0.54.0" / "deadcode"
        self.assertTrue(binary.is_file())
        marker = binary.parent / ".chameleon-tool"
        self.assertIn("source:golang.org/x/tools@v0.54.0:h1:", marker.read_text(encoding="utf-8"))
        check = run_setup(workspace, ["--check"])
        self.assertEqual(check.returncode, 0, check.stdout + check.stderr)
        self.assertIn("ready    deadcode", check.stdout)
        before = tree_snapshot(workspace.repo)
        again = run_setup(workspace, ["--install"])
        self.assertEqual(again.returncode, 0, again.stdout + again.stderr)
        self.assertIn("All pinned tools ready", again.stdout)
        self.assertEqual(tree_snapshot(workspace.repo), before)

    def test_install_reuses_verified_external_go_for_deadcode_build(self) -> None:
        workspace = create_setup_workspace("cv-setup-install-external-", current_host_id())
        self.addCleanup(cleanup_root, workspace.fixture)
        write_external_go_wrapper(workspace)
        install_just_fixture(workspace)
        self.assertIsNotNone(shutil.which("go", path=f"{workspace.fake_bin}:/usr/bin:/bin"))
        result = run_setup(workspace, ["--install"])
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("external", result.stdout)
        self.assertFalse((workspace.repo / ".tools" / "tools" / "go-1.27.5").exists())
        self.assertTrue((workspace.repo / ".tools" / "bin" / "deadcode").is_symlink())
        self.assertFalse(workspace.curl_marker.exists())

    def test_deadcode_build_failure_retains_existing_tools_and_reports_partial(self) -> None:
        missing_proxy = Path("/nonexistent/chameleon-test-proxy")
        workspace = self._cold("failure", missing_proxy)
        install_go_links(workspace)
        create_go_state(workspace)
        tools_before = tree_snapshot(workspace.repo / ".tools" / "tools")
        result = run_setup(workspace, ["--install"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("Failed: deadcode. Remaining: none", result.stderr)
        self.assertIn("Prepared: go, golangci-lint, rumdl, shellcheck, just", result.stderr)
        self.assertEqual(tree_snapshot(workspace.repo / ".tools" / "tools"), tools_before)
        self.assertFalse((workspace.repo / ".tools" / "bin" / "deadcode").exists())
        self.assertEqual(list((workspace.repo / ".tools").glob(".scratch.*")), [])
        self.assertFalse(workspace.curl_marker.exists())
        mode = setup_mode_path(workspace.repo, workspace.host_id)
        self.assertTrue(mode.read_text(encoding="utf-8").startswith("off "))


if __name__ == "__main__":
    unittest.main()
