package agent_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/source"
)

func TestDeleteResolvesCanonicalIDAtAlternatePath(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testRolesFolder, "team/notes.md", "other/keep.md")
	writeTestFile(t, root, testRolesFolder+"/"+testTeamNotes, activeAgent(testRoleID, testActiveDesc, testActiveBody))
	keepSource := activeAgent("keeper", "Keep unrelated agent.", "KEEP_BODY_SENTINEL")
	writeTestFile(t, root, testRolesFolder+"/other/keep.md", keepSource)
	decoy := activeAgent("decoy", "Unregistered decoy.", "DECOY_SENTINEL")
	writeTestFile(t, root, testRolesFolder+"/"+testCustomEntry, decoy)
	writeTestFile(t, root, "native/agents/"+testCustomEntry, "NATIVE_SENTINEL\n")
	agentsBefore := readTestFile(t, root, testAgentsRoot)
	routerBefore := readTestFile(t, root, testRouterRoot)
	service := testAgentService(t, base)
	report, err := service.Delete(context.Background(), appagent.DeleteRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
		ID:        testRoleID,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testDeleteReport, report)
	require.NotEmpty(t, report.Committed)
	_, err = os.Lstat(filepath.Join(root, testRolesFolder, testTeamDir, "notes.md"))
	assert.True(t, os.IsNotExist(err), "selected alternate source still exists: %v", err)
	info, err := os.Lstat(filepath.Join(root, testRolesFolder, testTeamDir))
	require.NoError(t, err)
	assert.True(t, info.IsDir(), "parent directory removed")
	assert.Equal(t, keepSource, readTestFile(t, root, testRolesFolder+"/other/keep.md"), "delete changed unrelated agent source")
	assert.Equal(t, decoy, readTestFile(t, root, testRolesFolder+"/"+testCustomEntry), "delete removed unregistered decoy matched by guessed filename")
	assert.Equal(t, "NATIVE_SENTINEL\n", readTestFile(t, root, "native/agents/"+testCustomEntry), "delete changed native sentinel")
	manifest, findings := validateManifest(t, testValidator(t), readTestFile(t, root, testManifest))
	assert.Empty(t, findings)
	assert.Equal(t, []string{"other/keep.md"}, entryStrings(manifest.Locations.Agents.Entries))
	assert.Equal(t, agentsBefore, readTestFile(t, root, testAgentsRoot), "agent delete changed root routing files")
	assert.Equal(t, routerBefore, readTestFile(t, root, testRouterRoot), "agent delete changed root routing files")
}

func TestDeleteRefusesUnknownMissingSymlinkAndDuplicateSources(t *testing.T) {
	t.Run("unregistered id never deletes unregistered file", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		writeTestFile(t, root, testRolesFolder+"/"+testCustomEntry, activeAgent("decoy", "Decoy role.", "DECOY"))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testDeleteReport, report)
		assert.True(t, hasConflictCode(report.Conflicts, "agent.not_registered"))
		assert.Equal(t, before, treeSnapshot(t, root), "unregistered delete refusal changed tree")
	})

	t.Run("missing registered source refuses", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "team/notes.md")
		writeTestFile(t, root, testRolesFolder+"/"+testTeamNotes, activeAgent(testRoleID, testActiveDesc, testActiveBody))
		require.NoError(t, os.Remove(filepath.Join(root, testRolesFolder, testTeamDir, "notes.md")))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testDeleteReport, report)
		assert.Equal(t, before, treeSnapshot(t, root), "missing source delete refusal changed tree")
	})

	t.Run("final symlink refuses", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "links/linked.md")
		writeTestFile(t, root, testRolesFolder+"/real/linked.md", activeAgent("linked", testActiveDesc, testActiveBody))
		require.NoError(t, os.MkdirAll(filepath.Join(root, testRolesFolder, "links"), 0o755))
		require.NoError(t, os.Symlink("../real/linked.md", filepath.Join(root, testRolesFolder, "links", "linked.md")))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			ID:        "linked",
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testDeleteReport, report)
		assert.True(t, hasConflictCode(report.Conflicts, "agent.target_not_regular"))
		assert.Equal(t, before, treeSnapshot(t, root), "final symlink delete refusal changed tree")
	})

	t.Run("duplicate canonical ids refuse", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "a.md", "b.md")
		writeTestFile(t, root, testRolesFolder+"/a.md", activeAgent(testDupRoleID, testActiveDesc, testActiveBody))
		writeTestFile(t, root, testRolesFolder+"/b.md", activeAgent(testDupRoleID, testActiveDesc, testActiveBody))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			ID:        testDupRoleID,
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testDeleteReport, report)
		assert.True(t, hasConflictCode(report.Conflicts, testDuplicateCode))
		assert.Equal(t, before, treeSnapshot(t, root), "duplicate id delete refusal changed tree")
	})
}
