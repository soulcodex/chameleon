package rules_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	testHarnessDir   = "harness"
	testActivePath   = "ddd/active.md"
	testActiveBody   = "ACTIVE_BODY_SENTINEL"
	testTamperedText = "ROUTER_TAMPER_SENTINEL\n"
)

func TestAddRefusesEditedGeneratedRouterWithoutWrites(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeTestFile(t, root, testRouter, readTestFile(t, root, testRouter)+testTamperedText)
	before := treeSnapshot(t, root)
	service := testRuleService(t, base)
	report, err := service.Add(context.Background(), rule.AddRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
		Name:      testGoName,
		Path:      testPathDdd,
		Format:    rule.SourceFormatMarkdown,
	})
	require.NoError(t, err)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, "init.router_modified", report.Conflicts[0].Code)
	assert.Equal(t, testRouter, report.Conflicts[0].Path)
	assert.Equal(t, before, treeSnapshot(t, root), "edited-router refusal changed tree")
}

func TestSyncRefusesPlainSelectedMarkdownWithoutPartialPruning(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testGuidance, "300", testMissingSelected)
	writeTestFile(t, root, testGuidancePrefix+"ddd/plain.md", "PLAIN_SELECTED_MARKDOWN\n")
	before := treeSnapshot(t, root)
	service := testRuleService(t, base)
	report, err := service.Sync(context.Background(), rule.SyncRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
		Path:      testPathDdd,
	})
	require.NoError(t, err)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, "rule.profile_type", report.Conflicts[0].Code)
	assert.Equal(t, before, treeSnapshot(t, root), "invalid selected scan changed tree")
}

func TestSyncRefusesOverBudgetProposalWithoutWrites(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testGuidance, "4")
	writeTestFile(t, root, filepath.Join(testGuidance, testActivePath), activeRule("Active rule", testActiveBody))
	before := treeSnapshot(t, root)
	service := testRuleService(t, base)
	report, err := service.Sync(context.Background(), rule.SyncRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
		Path:      testPathDdd,
	})
	require.NoError(t, err)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, "markdown.over_line_limit", report.Conflicts[0].Code)
	assert.Equal(t, testGuidance+"/"+testActivePath, report.Conflicts[0].Path)
	assert.Equal(t, before, treeSnapshot(t, root), "over-budget refusal changed tree")
}
