package rules_test

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	testMissingSelected    = "ddd/missing.md"
	testOutsideRegistered  = "outside/registered.md"
	testOutsidePlain       = "outside/plain.md"
	testPausedEntry        = "ddd/paused.md"
	testIndexEntry         = "ddd/index.md"
	testNotesEntry         = "ddd/notes.txt"
	testRootAntiSlop       = "anti-slop.md"
	testRootBodySentinel   = "ROOT_BODY_SENTINEL"
	testSelectedBody       = "SELECTED_BODY_SENTINEL"
	testPausedBody         = "PAUSED_BODY_SENTINEL"
	testOutsideBody        = "OUTSIDE_BODY_SENTINEL"
	testPlainOutside       = "PLAIN_OUTSIDE_SENTINEL"
	testIndexSentinel      = "# INDEX_SENTINEL\n"
	testNotesSentinel      = "NOTES_SENTINEL\n"
	testExternalBody       = "EXTERNAL_BODY_SENTINEL"
	testDraftBodySentinel  = "DRAFT_BODY_SENTINEL"
	testActiveDescription  = "Selected active guidance"
	testOutsideDescription = "Outside registered guidance"
	testPausedDescription  = "Unknown status guidance"
	testExternalRulePath   = "guidance/ddd/go.md"
	testDraftRulePath      = "guidance/ddd/go.md"
	testGuidancePrefix     = testGuidance + "/"
)

func selectedActiveSource() string {
	return "---\ntype: Guidance\nstatus: stable\ndescription: " + testActiveDescription + "\n" +
		testAppliesWhen + "\n" + testUnlessLine + "\nx-acme-extra: {literal: keep}\n---\n" +
		testSelectedBody + "\n"
}

func pausedSource() string {
	return "---\ntype: Guidance\nstatus: paused\ndescription: " + testPausedDescription + "\n" +
		testAppliesWhen + "\n" + testUnlessLine + "\nx-acme-note: preserve\n---\n" +
		testPausedBody + "\n"
}

func TestSyncSelectedPrunesAddsPreservesAndIsIdempotent(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testGuidance, "300", testMissingSelected, testOutsideRegistered)
	rootAnti := activeRule("Root anti", testRootBodySentinel)
	centralActive := selectedActiveSource()
	centralPaused := pausedSource()
	outsideRegistered := activeRule(testOutsideDescription, testOutsideBody)
	writeTestFile(t, root, testRootAntiSlop, rootAnti)
	writeTestFile(t, root, testGuidancePrefix+"ddd/active.md", centralActive)
	writeTestFile(t, root, testGuidancePrefix+testPausedEntry, centralPaused)
	writeTestFile(t, root, testGuidancePrefix+testIndexEntry, testIndexSentinel)
	writeTestFile(t, root, testGuidancePrefix+testNotesEntry, testNotesSentinel)
	writeTestFile(t, root, testGuidancePrefix+testOutsideRegistered, outsideRegistered)
	writeTestFile(t, root, testGuidancePrefix+testOutsidePlain, testPlainOutside)

	service := testRuleService(t, base)
	selection := source.RootSelection{Explicit: true, Path: root}
	report, err := service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "first sync = report %#v", report)
	require.NotEmpty(t, report.Committed)
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	assert.Empty(t, findings)
	assert.Equal(t, []string{testActivePath, testPausedEntry, testOutsideRegistered}, entryStrings(manifest.Locations.Rules.Entries))
	assert.Equal(t, centralActive, readTestFile(t, root, testGuidancePrefix+"ddd/active.md"))
	assert.Equal(t, centralPaused, readTestFile(t, root, testGuidancePrefix+testPausedEntry))
	assert.Equal(t, outsideRegistered, readTestFile(t, root, testGuidancePrefix+testOutsideRegistered))
	for rel, want := range map[string]string{
		testRootAntiSlop:                      rootAnti,
		testGuidancePrefix + testOutsidePlain: testPlainOutside,
		testGuidancePrefix + testIndexEntry:   testIndexSentinel,
		testGuidancePrefix + testNotesEntry:   testNotesSentinel,
	} {
		assert.Equal(t, want, readTestFile(t, root, rel), "unrelated source %s changed", rel)
	}
	routerText := readTestFile(t, root, testRouter)
	activeLink := "[guidance/ddd/active.md](guidance/ddd/active.md)"
	outsideLink := "[guidance/outside/registered.md](guidance/outside/registered.md)"
	assert.Contains(t, routerText, activeLink)
	assert.Contains(t, routerText, outsideLink)
	for _, unwanted := range []string{"paused.md", "missing.md", testRootAntiSlop, "plain.md",
		testSelectedBody, testPausedBody, testOutsideBody, testRootBodySentinel, testPlainOutside} {
		assert.NotContains(t, routerText, unwanted)
	}
	checkReport, err := check.New(filesystem.New(base, validator), testPresence{}, nil).Run(context.Background(), check.Request{Root: selection})
	require.NoError(t, err)
	assert.False(t, checkReport.HasErrors())
	beforeRepeat := treeSnapshot(t, root)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat sync = report %#v", report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, beforeRepeat, treeSnapshot(t, root), "repeat sync changed tree")
}

func TestSyncRefusesInvalidScannedFilenameWithoutWrites(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testRules, "300")
	writeTestFile(t, root, testRules+"/bad name.md", activeRule("Invalid scanned name", testSelectedBody))
	before := treeSnapshot(t, root)
	manifestBefore := readTestFile(t, root, testManifest)
	service := testRuleService(t, base)
	report, err := service.Sync(context.Background(), rule.SyncRequest{
		Selection: source.RootSelection{Explicit: true, Path: root},
	})
	require.NoError(t, err)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, "rule.scan_path_invalid", report.Conflicts[0].Code)
	assert.Equal(t, "rules/bad name.md", report.Conflicts[0].Path)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Empty(t, report.Failed)
	assert.Empty(t, report.Remaining)
	assert.Equal(t, manifestBefore, readTestFile(t, root, testManifest))
	assert.Equal(t, before, treeSnapshot(t, root))
}

func TestExternalActiveMetadataSyncUpdatesRouterAndPreservesManifest(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testGuidance, "300")
	service := testRuleService(t, base)
	selection := source.RootSelection{Explicit: true, Path: root}
	report, err := service.Add(context.Background(), rule.AddRequest{
		Selection: selection, Name: testGoName, Path: testPathDdd, Format: rule.SourceFormatMarkdown,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "Add() report=%#v", report)
	assert.Contains(t, readTestFile(t, root, testDraftRulePath), "status: draft")
	assert.NotContains(t, readTestFile(t, root, testRouter), testDraftRulePath)
	manifestAfterAdd := readTestFile(t, root, testManifest)
	external := "---\ntype: Guidance\nstatus: stable\ndescription: External active\n" +
		testAppliesWhen + "\n" + testUnlessLine + "\nx-acme-unknown: keep-me\n---\n" +
		testExternalBody + "\n"
	writeTestFile(t, root, testExternalRulePath, external)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "external sync = report %#v", report)
	assert.NotEmpty(t, report.Committed)
	assert.Equal(t, manifestAfterAdd, readTestFile(t, root, testManifest), "sync with unchanged membership reserialized manifest")
	assert.Equal(t, external, readTestFile(t, root, testExternalRulePath), "sync changed external source bytes")
	routerText := readTestFile(t, root, testRouter)
	assert.Contains(t, routerText, "[guidance/ddd/go.md](guidance/ddd/go.md)")
	assert.Contains(t, routerText, "External active")
	assert.NotContains(t, routerText, testExternalBody)
	beforeRepeat := treeSnapshot(t, root)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat external sync = report %#v", report)
	assert.Empty(t, report.Proposed)
	assert.Equal(t, beforeRepeat, treeSnapshot(t, root), "repeat external sync changed tree")
}
