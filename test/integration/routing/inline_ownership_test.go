package routing_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

func setupOwnedInlineHarness(t *testing.T, base string) (string, *rule.Service) {
	t.Helper()
	root := filepath.Join(base, testHarnessDir)
	initRoutingHarness(t, base, root, true)
	manifest := routingManifest(testInlineMode, testRulesFolder, "300", testActiveFileName)
	writeTestFile(t, root, testManifestName, manifest)
	writeTestFile(t, root, filepath.Join(testRulesFolder, testActiveFileName), testActiveRule)
	service := testRuleService(t, base)
	report, err := service.Sync(context.Background(), rule.SyncRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "inline setup sync = report %#v", report)
	agents := readTestFile(t, root, testAgentsName)
	require.Contains(t, agents, testEscapedDescription)
	return root, service
}

func TestInlineRefreshRefusesEditedInlinePayload(t *testing.T) {
	testCases := []struct {
		name       string
		toFileMode bool
	}{
		{name: "same mode refresh"},
		{name: "inline to file transition", toFileMode: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			base := t.TempDir()
			root, service := setupOwnedInlineHarness(t, base)
			agents := readTestFile(t, root, testAgentsName)
			tampered := strings.Replace(agents, testEscapedDescription, "Tampered inline ownership", 1)
			require.NotEqual(t, agents, tampered, "inline fixture edit did not change row")
			writeTestFile(t, root, testAgentsName, tampered)
			if testCase.toFileMode {
				manifest := readTestFile(t, root, testManifestName)
				fileManifest := strings.Replace(manifest, "mode: inline", "mode: file", 1)
				require.NotEqual(t, manifest, fileManifest, "mode switch fixture edit did not change manifest")
				writeTestFile(t, root, testManifestName, fileManifest)
			}
			before := treeSnapshot(t, root)
			report, err := service.Sync(context.Background(), rule.SyncRequest{
				Selection: source.RootSelection{Explicit: true, Path: root},
			})
			require.NoError(t, err)
			require.Len(t, report.Conflicts, 1)
			assert.Equal(t, testRouterModifiedCode, report.Conflicts[0].Code)
			assert.Equal(t, testAgentsName, report.Conflicts[0].Path)
			assert.Empty(t, report.Proposed)
			assert.Empty(t, report.Committed)
			assert.Empty(t, report.Failed)
			assert.Empty(t, report.Remaining)
			assert.Equal(t, before, treeSnapshot(t, root))
			if testCase.toFileMode {
				_, statErr := os.Lstat(filepath.Join(root, testRouterName))
				assert.True(t, os.IsNotExist(statErr), "inline-to-file conflict created ROUTER.md: %v", statErr)
			}
		})
	}
}
