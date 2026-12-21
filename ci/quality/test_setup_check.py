"""Public setup.sh check-mode, telemetry-state and conflict tests."""

from __future__ import annotations

import unittest
from pathlib import Path

from .test_quality_fixtures import (
    cleanup_root,
    current_host_id,
    tree_snapshot,
    write_fake_sw_vers,
    write_fake_uname,
)
from .test_setup_fixtures import (
    SetupWorkspace,
    create_go_state,
    create_setup_workspace,
    install_go_links,
    install_just_fixture,
    prepare_ready_workspace,
    run_setup,
    setup_mode_path,
    write_go_wrapper,
)


class SetupCheckTests(unittest.TestCase):
    def _ready(self, name: str) -> SetupWorkspace:
        workspace = prepare_ready_workspace(f"cv-setup-check-{name}-")
        self.addCleanup(cleanup_root, workspace.fixture)
        return workspace

    def _owner_sentinel(self, workspace: SetupWorkspace) -> Path:
        owner_mode = (
            workspace.fixture.owner_home
            / "Library"
            / "Application Support"
            / "go"
            / "telemetry"
            / "mode"
        )
        owner_mode.parent.mkdir(parents=True, exist_ok=True)
        owner_mode.write_text("local 2026-12-21", encoding="utf-8")
        return owner_mode

    def test_ready_check_is_offline_read_only_and_leaves_owner_state(self) -> None:
        workspace = self._ready("ready")
        self._owner_sentinel(workspace)
        before_repo = tree_snapshot(workspace.repo)
        before_owner = tree_snapshot(workspace.fixture.owner_home)
        result = run_setup(workspace, ["--check"])
        self.assertEqual(result.returncode, 0, result.stdout + result.stderr)
        self.assertIn("ready    go", result.stdout)
        self.assertIn("ready    deadcode", result.stdout)
        self.assertEqual(tree_snapshot(workspace.repo), before_repo)
        self.assertEqual(tree_snapshot(workspace.fixture.owner_home), before_owner)
        self.assertFalse(workspace.curl_marker.exists())

    def test_missing_check_does_not_create_tools_or_fetch(self) -> None:
        workspace = create_setup_workspace("cv-setup-check-missing-", current_host_id())
        self.addCleanup(cleanup_root, workspace.fixture)
        before = tree_snapshot(workspace.repo)
        result = run_setup(workspace, ["--check"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing  go", result.stdout)
        self.assertIn("pinned 1.27.5 not found", result.stdout)
        self.assertEqual(tree_snapshot(workspace.repo), before)
        self.assertFalse((workspace.repo / ".tools").exists())
        self.assertFalse(workspace.curl_marker.exists())

    def test_missing_or_invalid_mode_fails_without_repair_or_writes(self) -> None:
        workspace = self._ready("mode")
        self._owner_sentinel(workspace)
        mode = setup_mode_path(workspace.repo, workspace.host_id)
        mode.unlink()
        before = tree_snapshot(workspace.repo)
        result = run_setup(workspace, ["--check"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing owned Go telemetry off state", result.stdout)
        self.assertEqual(tree_snapshot(workspace.repo), before)
        self.assertFalse(mode.exists())
        mode.write_text("local 2026-12-21", encoding="utf-8")
        before = tree_snapshot(workspace.repo)
        result = run_setup(workspace, ["--check"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("missing owned Go telemetry off state", result.stdout)
        self.assertEqual(tree_snapshot(workspace.repo), before)
        self.assertEqual(mode.read_text(encoding="utf-8"), "local 2026-12-21")
        self.assertFalse(workspace.curl_marker.exists())

    def test_darwin_check_uses_home_library_mode_path(self) -> None:
        workspace = create_setup_workspace("cv-setup-check-darwin-", "darwin-arm64")
        self.addCleanup(cleanup_root, workspace.fixture)
        write_fake_uname(workspace.fake_bin, "Darwin", "arm64")
        write_fake_sw_vers(workspace.fake_bin, "14.5")
        write_go_wrapper(workspace)
        install_go_links(workspace)
        install_just_fixture(workspace)
        create_go_state(workspace, mode=None)
        linux_style_mode = (
            workspace.repo / ".tools" / "go-state" / "xdg-config" / "go" / "telemetry" / "mode"
        )
        linux_style_mode.parent.mkdir(parents=True, exist_ok=True)
        linux_style_mode.write_text("off 2026-12-21", encoding="utf-8")
        result = run_setup(workspace, ["--check"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("conflict go", result.stdout)
        darwin_mode = setup_mode_path(workspace.repo, workspace.host_id)
        darwin_mode.parent.mkdir(parents=True, exist_ok=True)
        darwin_mode.write_text("off 2026-12-21", encoding="utf-8")
        result = run_setup(workspace, ["--check"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("ready    go", result.stdout)
        self.assertNotIn("conflict go", result.stdout)
        self.assertFalse(workspace.curl_marker.exists())

    def test_unmanaged_deadcode_link_conflict_preserves_existing_state(self) -> None:
        workspace = self._ready("link-conflict")
        link = workspace.repo / ".tools" / "bin" / "deadcode"
        link.unlink()
        link.write_text("unmanaged\n", encoding="utf-8")
        before = tree_snapshot(workspace.repo)
        result = run_setup(workspace, ["--install"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("incompatible path", result.stderr)
        self.assertEqual(link.read_text(encoding="utf-8"), "unmanaged\n")
        self.assertEqual(tree_snapshot(workspace.repo), before)
        self.assertFalse(workspace.curl_marker.exists())
        self.assertEqual(list((workspace.repo / ".tools").glob(".scratch.*")), [])

    def test_mismatched_deadcode_marker_conflict_makes_no_writes(self) -> None:
        workspace = self._ready("marker-conflict")
        marker = workspace.repo / ".tools" / "tools" / "deadcode-0.54.0" / ".chameleon-tool"
        marker.write_text("0.54.0 fixture wrong-provenance\n", encoding="utf-8")
        before = tree_snapshot(workspace.repo)
        result = run_setup(workspace, ["--install"])
        self.assertNotEqual(result.returncode, 0)
        self.assertIn("mismatched tool state marker", result.stderr)
        self.assertEqual(tree_snapshot(workspace.repo), before)
        self.assertFalse(workspace.curl_marker.exists())


if __name__ == "__main__":
    unittest.main()
