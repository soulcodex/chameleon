package routing_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	routeradapter "github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

func TestRoutingFileInlineFileJourney(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initRoutingHarness(t, base, root, false)
	manifest := routingManifest(testFileMode, testGuidanceFolder, testBudgetLimit, "draft.md", testActiveFileName, "nested/other.md")
	writeTestFile(t, root, testManifestName, manifest)
	writeTestFile(t, root, filepath.Join(testGuidanceFolder, "draft.md"), testDraftRule)
	writeTestFile(t, root, filepath.Join(testGuidanceFolder, testActiveFileName), testActiveRule)
	writeTestFile(t, root, filepath.Join(testGuidanceFolder, "nested", "other.md"), testNestedRule)

	service := testRuleService(t, base)
	selection := source.RootSelection{Explicit: true, Path: root}
	report, err := service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "first sync = report %#v", report)
	require.Len(t, report.Committed, 2)
	assert.Equal(t, testAgentsName, report.Committed[0].Path)
	assert.Equal(t, testRouterName, report.Committed[1].Path)
	router := readTestFile(t, root, testRouterName)
	activeLink := "[guidance/active.md](guidance/active.md)"
	nestedLink := "[guidance/nested/other.md](guidance/nested/other.md)"
	assert.Contains(t, router, activeLink)
	assert.Contains(t, router, nestedLink)
	assert.Less(t, strings.Index(router, activeLink), strings.Index(router, nestedLink))
	assert.Contains(t, router, testEscapedDescription)
	assert.Contains(t, router, "Writing prose, Reviewing")
	assert.Contains(t, router, "Deploying")
	assert.Contains(t, router, "| none |")
	for _, unwanted := range []string{"guidance/draft.md", testActiveBodySentinel, "NESTED_BODY_SENTINEL", "DRAFT_BODY_SENTINEL", "guidance/guidance"} {
		assert.NotContains(t, router, unwanted)
	}
	agents := readTestFile(t, root, testAgentsName)
	section := routeradapter.New().ParseAgentsSection([]byte(agents))
	assert.False(t, section.Malformed)
	assert.True(t, section.Present)
	assert.Equal(t, testFileMode, string(section.Mode))
	routerSum := sha256.Sum256([]byte(router))
	assert.Equal(t, hex.EncodeToString(routerSum[:]), section.Digest)
	assert.Equal(t, manifest, readTestFile(t, root, testManifestName))
	checkReport := runRoutingCheck(t, base, root)
	assert.False(t, checkReport.HasErrors())

	beforeAgents := agents
	beforeRouter := router
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat sync = report %#v", report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, beforeAgents, readTestFile(t, root, testAgentsName))
	assert.Equal(t, beforeRouter, readTestFile(t, root, testRouterName))

	inlineManifest := strings.Replace(manifest, "mode: file", "mode: inline", 1)
	writeTestFile(t, root, testManifestName, inlineManifest)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "inline switch = report %#v", report)
	require.Len(t, report.Committed, 2)
	assert.Equal(t, "replace", string(report.Committed[0].Kind))
	assert.Equal(t, "remove", string(report.Committed[1].Kind))
	assert.Equal(t, testRouterName, report.Committed[1].Path)
	_, err = os.Lstat(filepath.Join(root, testRouterName))
	assert.True(t, os.IsNotExist(err), "ROUTER.md survived mode switch: %v", err)
	inlineAgents := readTestFile(t, root, testAgentsName)
	inlineSection := routeradapter.New().ParseAgentsSection([]byte(inlineAgents))
	assert.False(t, inlineSection.Malformed)
	assert.True(t, inlineSection.Present)
	assert.Equal(t, testInlineMode, string(inlineSection.Mode))
	assert.Equal(t, 1, strings.Count(inlineAgents, testStartMarker))
	assert.Contains(t, inlineAgents, activeLink)
	assert.NotContains(t, inlineAgents, testActiveBodySentinel)
	assert.Equal(t, inlineManifest, readTestFile(t, root, testManifestName))
	beforeInline := inlineAgents
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat inline = report %#v", report)
	assert.Empty(t, report.Proposed)
	assert.Equal(t, beforeInline, readTestFile(t, root, testAgentsName))

	writeTestFile(t, root, testManifestName, manifest)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "file switch = report %#v", report)
	require.Len(t, report.Committed, 2)
	assert.Equal(t, testAgentsName, report.Committed[0].Path)
	assert.Equal(t, "create", string(report.Committed[1].Kind))
	assert.Equal(t, testRouterName, report.Committed[1].Path)
	finalRouter := readTestFile(t, root, testRouterName)
	assert.Contains(t, finalRouter, activeLink)
	assert.NotContains(t, finalRouter, testActiveBodySentinel)
	finalAgents := readTestFile(t, root, testAgentsName)
	assert.Equal(t, 1, strings.Count(finalAgents, testStartMarker))
	assert.Equal(t, testFileMode, string(routeradapter.New().ParseAgentsSection([]byte(finalAgents)).Mode))

	writeTestFile(t, root, testRouterName, finalRouter+"TAMPERED\n")
	beforeTamper := treeSnapshot(t, root)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, testRouterModifiedCode, report.Conflicts[0].Code)
	assert.Equal(t, testRouterName, report.Conflicts[0].Path)
	assert.Equal(t, beforeTamper, treeSnapshot(t, root))
}
