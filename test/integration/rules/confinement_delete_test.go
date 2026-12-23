package rules_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	testSideDir           = "sibling"
	testOutsideSecret     = "OUTSIDE_SECRET_SENTINEL"
	testInsideSentinel    = "INSIDE_SENTINEL"
	testRootAntiSentinel  = "ROOT_ANTI_SENTINEL\n"
	testLinkedRules       = "linked-rules"
	testCaseFile          = "guidance/Go.md"
	testCaseSource        = "---\ntype: Guidance\nstatus: draft\ndescription: Case fixture\n---\nCASE_SENTINEL\n"
	testGhostEntry        = "ddd/ghost.md"
	testLinkEntry         = "ddd/link.md"
	testDeleteRuleEntry   = "ddd/go.md"
	testDeleteRulePath    = "guidance/ddd/go.md"
	testDeleteOutside     = "outside.md"
	testDeleteOutsidePath = "guidance/outside.md"
	testDeleteBody        = "DELETE_BODY_SENTINEL"
	testOutsideBodyKeep   = "OUTSIDE_KEEP_BODY"
)

func TestRuleConfinementRejectsEscapingLinksBeforeMutation(t *testing.T) {
	t.Run("selected scan escape", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300")
		writeTestFile(t, base, filepath.Join(testSideDir, testSecretFile), testOutsideSecret)
		writeTestFile(t, root, testRootAntiSlop, testRootAntiSentinel)
		writeTestFile(t, root, "safekeep.txt", testInsideSentinel)
		require.NoError(t, os.MkdirAll(filepath.Join(root, testGuidance), 0o755))
		require.NoError(t, os.Symlink("../../sibling/secret.md", filepath.Join(root, testGuidance, "escape.md")))
		before := treeSnapshot(t, root)
		beforeOutside := treeSnapshot(t, filepath.Join(base, testSideDir))
		service := testRuleService(t, base)
		report, err := service.Sync(context.Background(), rule.SyncRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
		})
		require.NoError(t, err)
		require.Len(t, report.Conflicts, 1)
		assert.Equal(t, "path.escape", report.Conflicts[0].Code)
		assert.Equal(t, testGuidance+"/escape.md", report.Conflicts[0].Path)
		assert.Equal(t, before, treeSnapshot(t, root), "escaping scan changed tree")
		assert.Equal(t, beforeOutside, treeSnapshot(t, filepath.Join(base, testSideDir)))
		assert.Equal(t, testOutsideSecret, readTestFile(t, base, filepath.Join(testSideDir, testSecretFile)))
		assert.NotContains(t, report.Conflicts[0].Message, testOutsideSecret)
	})

	t.Run("category root symlink", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testLinkedRules, "300")
		writeTestFile(t, base, filepath.Join(testSideDir, testSecretFile), testOutsideSecret)
		require.NoError(t, os.Symlink(filepath.Join("..", testSideDir), filepath.Join(root, testLinkedRules)))
		before := treeSnapshot(t, root)
		beforeOutside := treeSnapshot(t, filepath.Join(base, testSideDir))
		service := testRuleService(t, base)
		report, err := service.Add(context.Background(), rule.AddRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			Name:      testLeafName, Format: rule.SourceFormatMarkdown,
		})
		require.NoError(t, err)
		require.Len(t, report.Conflicts, 1)
		assert.Equal(t, "location.symlink", report.Conflicts[0].Code)
		assert.Equal(t, testLinkedRules, report.Conflicts[0].Path)
		assert.Equal(t, before, treeSnapshot(t, root), "category symlink refusal changed tree")
		assert.Equal(t, beforeOutside, treeSnapshot(t, filepath.Join(base, testSideDir)))
		info, statErr := os.Lstat(filepath.Join(root, testLinkedRules))
		require.NoError(t, statErr)
		assert.NotZero(t, info.Mode()&os.ModeSymlink)
	})

	t.Run("target directory symlink and case collision", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300")
		writeTestFile(t, base, filepath.Join(testSideDir, testSecretFile), testOutsideSecret)
		require.NoError(t, os.MkdirAll(filepath.Join(root, testGuidance), 0o755))
		linkPath := filepath.Join(root, testGuidance, "linked")
		require.NoError(t, os.Symlink(filepath.Join("..", "..", testSideDir), linkPath))
		service := testRuleService(t, base)
		before := treeSnapshot(t, root)
		beforeOutside := treeSnapshot(t, filepath.Join(base, testSideDir))
		report, err := service.Add(context.Background(), rule.AddRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			Name:      testGoName, Path: "linked", Format: rule.SourceFormatMarkdown,
		})
		require.NoError(t, err)
		require.Len(t, report.Conflicts, 1)
		assert.Equal(t, "path.symlink", report.Conflicts[0].Code)
		assert.Equal(t, "guidance/linked", report.Conflicts[0].Path)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Empty(t, report.Failed)
		assert.Empty(t, report.Remaining)
		assert.Equal(t, before, treeSnapshot(t, root), "linked target refusal changed tree")
		assert.Equal(t, beforeOutside, treeSnapshot(t, filepath.Join(base, testSideDir)))
		info, statErr := os.Lstat(linkPath)
		require.NoError(t, statErr)
		assert.NotZero(t, info.Mode()&os.ModeSymlink)
		gotLink, readErr := os.Readlink(linkPath)
		require.NoError(t, readErr)
		assert.Equal(t, filepath.Join("..", "..", testSideDir), gotLink)

		writeTestFile(t, root, testCaseFile, testCaseSource)
		beforeCase := treeSnapshot(t, root)
		report, err = service.Add(context.Background(), rule.AddRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			Name:      testGoName, Format: rule.SourceFormatMarkdown,
		})
		require.NoError(t, err)
		require.NotEmpty(t, report.Conflicts)
		collisionFound := false
		for _, conflict := range report.Conflicts {
			assert.Equal(t, "guidance/go.md", conflict.Path)
			if conflict.Code == "rule.path_collision" {
				collisionFound = true
			}
		}
		assert.True(t, collisionFound, "conflicts = %#v, want rule.path_collision", report.Conflicts)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Empty(t, report.Failed)
		assert.Empty(t, report.Remaining)
		assert.Equal(t, beforeCase, treeSnapshot(t, root), "case collision refusal changed tree")
		assert.Equal(t, beforeOutside, treeSnapshot(t, filepath.Join(base, testSideDir)))
	})
}

func TestDeleteRemovesOnlyRegisteredRegularSource(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testGuidance, "300", testDeleteRuleEntry, testDeleteOutside)
	goSource := activeRule("Delete target", testDeleteBody)
	outsideSource := activeRule("Outside keep", testOutsideBodyKeep)
	writeTestFile(t, root, testDeleteRulePath, goSource)
	writeTestFile(t, root, testDeleteOutsidePath, outsideSource)
	service := testRuleService(t, base)
	report, err := service.Delete(context.Background(), rule.DeleteRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
		Name:      testGoName, Path: testPathDdd,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "Delete() report=%#v", report)
	require.NotEmpty(t, report.Committed)
	_, err = os.Lstat(filepath.Join(root, filepath.FromSlash(testDeleteRulePath)))
	assert.True(t, os.IsNotExist(err), "deleted source still exists: %v", err)
	info, err := os.Lstat(filepath.Join(root, testGuidance, testPathDdd))
	require.NoError(t, err)
	assert.True(t, info.IsDir(), "parent directory removed")
	assert.Equal(t, outsideSource, readTestFile(t, root, testDeleteOutsidePath), "unrelated rule source changed")
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	assert.Empty(t, findings)
	assert.Equal(t, []string{testDeleteOutside}, entryStrings(manifest.Locations.Rules.Entries))
	routerText := readTestFile(t, root, testRouter)
	assert.NotContains(t, routerText, "ddd/go.md")
	assert.Contains(t, routerText, "[guidance/outside.md](guidance/outside.md)")
}

func TestDeleteRefusesMissingOrSymlinkTarget(t *testing.T) {
	t.Run("unregistered existing source refused", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300")
		writeTestFile(t, root, testGuidancePrefix+"ddd/unregistered.md", activeRule("Unregistered", testDeleteBody))
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Delete(context.Background(), rule.DeleteRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			Name:      "unregistered", Path: testPathDdd,
		})
		require.NoError(t, err)
		require.Len(t, report.Conflicts, 1)
		assert.Equal(t, "rule.not_registered", report.Conflicts[0].Code)
		assert.Equal(t, before, treeSnapshot(t, root), "unregistered delete refusal changed tree")
	})

	t.Run("missing target keeps membership", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		manifest := writeManifest(t, root, testGuidance, "300", testGhostEntry)
		writeTestFile(t, root, testDeleteOutsidePath, activeRule("Outside keep", testOutsideBodyKeep))
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Delete(context.Background(), rule.DeleteRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			Name:      "ghost", Path: testPathDdd,
		})
		require.NoError(t, err)
		require.Len(t, report.Conflicts, 1)
		assert.Equal(t, "rule.target_missing", report.Conflicts[0].Code)
		assert.Equal(t, manifest, readTestFile(t, root, testManifest), "missing target delete rewrote manifest membership")
		assert.Equal(t, before, treeSnapshot(t, root), "missing target delete changed tree")
	})

	t.Run("symlink target refused", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300", testLinkEntry)
		writeTestFile(t, root, testGuidancePrefix+"ddd/real.md", activeRule("Real target", testDeleteBody))
		require.NoError(t, os.Symlink("real.md", filepath.Join(root, testGuidance, testPathDdd, "link.md")))
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Delete(context.Background(), rule.DeleteRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			Name:      "link", Path: testPathDdd,
		})
		require.NoError(t, err)
		require.Len(t, report.Conflicts, 1)
		assert.Equal(t, "rule.target_not_regular", report.Conflicts[0].Code)
		assert.Equal(t, before, treeSnapshot(t, root), "symlink delete refusal changed tree")
	})
}
