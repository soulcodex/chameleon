package routing_test

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func sectionLineCount(t *testing.T, agents string) int {
	t.Helper()
	lines := strings.Split(strings.TrimSuffix(agents, "\n"), "\n")
	start, end := -1, -1
	for index, line := range lines {
		if line == testStartMarker {
			start = index
		}
		if line == testEndMarker {
			end = index
		}
	}
	require.True(t, start >= 0 && end > start, "AGENTS section markers not found:\n%s", agents)
	return end - start + 1
}

func TestProposedMarkdownBudgetAtLimitAndNull(t *testing.T) {
	baselineBase := t.TempDir()
	baselineRoot := filepath.Join(baselineBase, "baseline")
	initRoutingHarness(t, baselineBase, baselineRoot, false)
	baselineAgents := readTestFile(t, baselineRoot, testAgentsName)
	sectionLines := sectionLineCount(t, baselineAgents)

	atLimitBase := t.TempDir()
	atLimitRoot := filepath.Join(atLimitBase, testHarnessDir)
	atLimitLines := harness.DefaultMarkdownMaxLines - sectionLines
	writeTestFile(t, atLimitRoot, testAgentsName, strings.Repeat("outside line\n", atLimitLines))
	initRoutingHarness(t, atLimitBase, atLimitRoot, false)
	atLimitAgents := readTestFile(t, atLimitRoot, testAgentsName)
	assert.Equal(t, harness.DefaultMarkdownMaxLines, harness.CountPhysicalLines([]byte(atLimitAgents)))
	checkReport := runRoutingCheck(t, atLimitBase, atLimitRoot)
	assert.False(t, checkReport.HasErrors())

	nullBase := t.TempDir()
	nullRoot := filepath.Join(nullBase, testHarnessDir)
	initRoutingHarness(t, nullBase, nullRoot, false)
	nullManifest := routingManifest(testFileMode, testRulesFolder, testNullBudget, testActiveFileName)
	writeTestFile(t, nullRoot, testManifestName, nullManifest)
	writeTestFile(t, nullRoot, filepath.Join(testRulesFolder, testActiveFileName), testActiveRule)
	initialAgents := readTestFile(t, nullRoot, testAgentsName)
	oversizedAgents := initialAgents + strings.Repeat("oversized outside line\n", 400)
	writeTestFile(t, nullRoot, testAgentsName, oversizedAgents)
	service := testRuleService(t, nullBase)
	selection := source.RootSelection{Explicit: true, Path: nullRoot}
	report, err := service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "null sync = report %#v", report)
	require.Len(t, report.Committed, 2)
	assert.Equal(t, nullManifest, readTestFile(t, nullRoot, testManifestName))
	updatedAgents := readTestFile(t, nullRoot, testAgentsName)
	assert.Greater(t, harness.CountPhysicalLines([]byte(updatedAgents)), harness.DefaultMarkdownMaxLines)
	assert.Contains(t, updatedAgents, strings.Repeat("oversized outside line\n", 400))
	router := readTestFile(t, nullRoot, testRouterName)
	assert.Contains(t, router, "[rules/active.md](rules/active.md)")
	checkReport = runRoutingCheck(t, nullBase, nullRoot)
	assert.False(t, checkReport.HasErrors())

	writeTestFile(t, nullRoot, testRouterName, router+"OWNERSHIP_TAMPER\n")
	beforeTamper := treeSnapshot(t, nullRoot)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, testRouterModifiedCode, report.Conflicts[0].Code)
	assert.Equal(t, beforeTamper, treeSnapshot(t, nullRoot))
}
