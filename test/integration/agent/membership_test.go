package agent_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	testAliasCode      = "agent.membership_alias"
	testManifestPrefix = "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n"
	testManifestTail   = "mcp:\n  servers: []\n"
)

func TestAgentAddRefusesAffectedAliasMembershipBeforeSourceWrite(t *testing.T) {
	const aliasedManifest = testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries: &shared []\n" +
		"  agents:\n    folder: " + testRolesFolder + "\n    entries: *shared\n" + testManifestTail
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeTestFile(t, root, testManifest, aliasedManifest)
	before := treeSnapshot(t, root)
	service := testAgentService(t, base)
	report, err := service.Add(context.Background(), appagent.AddRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
		ID:        testRoleID,
	})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), testAddReport, report)
	assert.True(t, hasConflictCode(report.Conflicts, testAliasCode))
	assert.Equal(t, before, treeSnapshot(t, root), "alias membership refusal changed tree or created source")
}
