package agent_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	agentdomain "github.com/soulcodex/chameleon/internal/domain/agent"
)

const testOldDefaultAgent = "OLD_DEFAULT_AGENT_SENTINEL\n"

func TestAddCustomAgentDraftPreservesRoutingAndMembership(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testRolesFolder)
	writeTestFile(t, root, "agents/old.md", testOldDefaultAgent)
	unrelated := draftAgent("other-role")
	writeTestFile(t, root, testRolesFolder+"/unrelated.md", unrelated)
	agentsBefore := readTestFile(t, root, testAgentsRoot)
	routerBefore := readTestFile(t, root, testRouterRoot)
	service := testAgentService(t, base)
	report, err := service.Add(context.Background(), appagent.AddRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
		ID:        testRoleID,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testAddReport, report)
	require.NotEmpty(t, report.Committed)
	sourceRel := testRolesFolder + "/" + testCustomEntry
	draft := readTestFile(t, root, sourceRel)
	for _, want := range []string{"type: Agent", "id: " + testRoleID, "status: draft", "description:", "Write the agent instructions here."} {
		assert.Contains(t, draft, want)
	}
	for _, unwanted := range []string{"model", "permission", "allow", "system:", "architect", "reviewer"} {
		assert.NotContains(t, draft, unwanted)
	}
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	assert.Empty(t, findings)
	assert.Equal(t, []string{testCustomEntry}, entryStrings(manifest.Locations.Agents.Entries))
	assert.Equal(t, testRolesFolder, string(manifest.Locations.Agents.Folder))
	assert.Equal(t, agentsBefore, readTestFile(t, root, testAgentsRoot), "agent add changed root routing files")
	assert.Equal(t, routerBefore, readTestFile(t, root, testRouterRoot), "agent add changed root routing files")
	assert.Equal(t, testOldDefaultAgent, readTestFile(t, root, "agents/old.md"), "agent add moved or changed old default container source")
	assert.Equal(t, unrelated, readTestFile(t, root, testRolesFolder+"/unrelated.md"), "agent add adopted or changed unrelated discovered source")
	checkReport, err := check.New(filesystem.New(base, validator), testPresence{}, nil).Run(context.Background(), check.Request{
		Root: source.RootSelection{Explicit: true, Path: root},
	})
	require.NoError(t, err)
	assert.False(t, checkReport.HasErrors())
	require.Len(t, checkReport.Warnings, 1)
	assert.Equal(t, "agent.draft", checkReport.Warnings[0].Code)
	assert.Equal(t, sourceRel, checkReport.Warnings[0].Path)
}

func TestAddRefusesExistingAlternateIdentityAndCollisionsWithoutWrites(t *testing.T) {
	t.Run("discovered alternate filename duplicate", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		alternate := activeAgent(testRoleID, testActiveDesc, testActiveBody)
		writeTestFile(t, root, testRolesFolder+"/alternate.md", alternate)
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Add(context.Background(), appagent.AddRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testAddReport, report)
		assert.True(t, hasConflictCode(report.Conflicts, testDuplicateCode))
		assert.Equal(t, before, treeSnapshot(t, root), "duplicate alternate identity refusal changed tree")
	})

	t.Run("registered alternate filename duplicate", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "registered/alt.md")
		writeTestFile(t, root, testRolesFolder+"/registered/alt.md", activeAgent(testRoleID, testActiveDesc, testActiveBody))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Add(context.Background(), appagent.AddRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testAddReport, report)
		assert.True(t, hasConflictCode(report.Conflicts, testDuplicateCode))
		assert.Equal(t, before, treeSnapshot(t, root), "registered duplicate identity refusal changed tree")
	})

	t.Run("case colliding target", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		writeTestFile(t, root, testRolesFolder+"/Custom-Role.md", "CASE_SENTINEL\n")
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Add(context.Background(), appagent.AddRequest{
			Selection: source.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testAddReport, report)
		assert.True(t, hasConflictCode(report.Conflicts, "agent.path_collision"))
		assert.Equal(t, before, treeSnapshot(t, root), "case collision refusal changed tree")
	})

	t.Run("reserved and invalid ids", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		for _, raw := range []string{"index", "log", "Bad Role"} {
			_, err := service.Add(context.Background(), appagent.AddRequest{
				Selection: source.RootSelection{Explicit: true, Path: root},
				ID:        raw,
			})
			assert.True(t, errors.Is(err, agentdomain.ErrAgentID), "Add(%q) error = %v, want ErrAgentID", raw, err)
		}
		assert.Equal(t, before, treeSnapshot(t, root), "invalid add invocation changed tree")
	})
}
