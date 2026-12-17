package rules_test

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/rule"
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
	selection := check.RootSelection{Explicit: true, Path: root}
	report, err := service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf("first sync = report %#v err=%v", report, err)
	}
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	if len(findings) != 0 {
		t.Fatalf("manifest findings = %#v", findings)
	}
	wantEntries := []string{testActivePath, testPausedEntry, testOutsideRegistered}
	if entries := entryStrings(manifest.Locations.Rules.Entries); !reflect.DeepEqual(entries, wantEntries) {
		t.Fatalf("registered entries = %#v, want %#v", entries, wantEntries)
	}
	if got := readTestFile(t, root, testGuidancePrefix+"ddd/active.md"); got != centralActive {
		t.Fatalf("selected active source bytes changed:\n%q", got)
	}
	if got := readTestFile(t, root, testGuidancePrefix+testPausedEntry); got != centralPaused {
		t.Fatalf("paused source bytes changed:\n%q", got)
	}
	if got := readTestFile(t, root, testGuidancePrefix+testOutsideRegistered); got != outsideRegistered {
		t.Fatalf("outside registered source bytes changed:\n%q", got)
	}
	for rel, want := range map[string]string{
		testRootAntiSlop:                      rootAnti,
		testGuidancePrefix + testOutsidePlain: testPlainOutside,
		testGuidancePrefix + testIndexEntry:   testIndexSentinel,
		testGuidancePrefix + testNotesEntry:   testNotesSentinel,
	} {
		if got := readTestFile(t, root, rel); got != want {
			t.Fatalf("unrelated source %s changed: %q", rel, got)
		}
	}
	routerText := readTestFile(t, root, testRouter)
	activeLink := "[guidance/ddd/active.md](guidance/ddd/active.md)"
	outsideLink := "[guidance/outside/registered.md](guidance/outside/registered.md)"
	if !strings.Contains(routerText, activeLink) || !strings.Contains(routerText, outsideLink) {
		t.Fatalf("router missing active links:\n%s", routerText)
	}
	for _, unwanted := range []string{"paused.md", "missing.md", testRootAntiSlop, "plain.md",
		testSelectedBody, testPausedBody, testOutsideBody, testRootBodySentinel, testPlainOutside} {
		if strings.Contains(routerText, unwanted) {
			t.Fatalf("router unexpectedly contains %q:\n%s", unwanted, routerText)
		}
	}
	checkReport, err := check.New(filesystem.New(base, validator), testPresence{}).Run(context.Background(), check.Request{Root: selection})
	if err != nil || checkReport.HasErrors() {
		t.Fatalf("check after sync = report %#v err=%v", checkReport, err)
	}
	beforeRepeat := treeSnapshot(t, root)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	if err != nil || report.HasConflicts() || len(report.Proposed) != 0 || len(report.Committed) != 0 {
		t.Fatalf("repeat sync = report %#v err=%v", report, err)
	}
	if afterRepeat := treeSnapshot(t, root); !reflect.DeepEqual(beforeRepeat, afterRepeat) {
		t.Fatalf("repeat sync changed tree:\nbefore=%#v\nafter=%#v", beforeRepeat, afterRepeat)
	}
}

func TestExternalActiveMetadataSyncUpdatesRouterAndPreservesManifest(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testGuidance, "300")
	service := testRuleService(t, base)
	selection := check.RootSelection{Explicit: true, Path: root}
	if report, err := service.Add(context.Background(), rule.AddRequest{
		Selection: selection, Name: testGoName, Path: testPathDdd, Format: rule.SourceFormatMarkdown,
	}); err != nil || report.HasConflicts() {
		t.Fatalf("Add() report=%#v err=%v", report, err)
	}
	if source := readTestFile(t, root, testDraftRulePath); !strings.Contains(source, "status: draft") {
		t.Fatalf("draft source = %q", source)
	}
	if routerText := readTestFile(t, root, testRouter); strings.Contains(routerText, testDraftRulePath) {
		t.Fatalf("draft entered router:\n%s", routerText)
	}
	manifestAfterAdd := readTestFile(t, root, testManifest)
	external := "---\ntype: Guidance\nstatus: stable\ndescription: External active\n" +
		testAppliesWhen + "\n" + testUnlessLine + "\nx-acme-unknown: keep-me\n---\n" +
		testExternalBody + "\n"
	writeTestFile(t, root, testExternalRulePath, external)
	report, err := service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf("external sync = report %#v err=%v", report, err)
	}
	if got := readTestFile(t, root, testManifest); got != manifestAfterAdd {
		t.Fatalf("sync with unchanged membership reserialized manifest:\n%q", got)
	}
	if got := readTestFile(t, root, testExternalRulePath); got != external {
		t.Fatalf("sync changed external source bytes:\n%q", got)
	}
	routerText := readTestFile(t, root, testRouter)
	if !strings.Contains(routerText, "[guidance/ddd/go.md](guidance/ddd/go.md)") ||
		!strings.Contains(routerText, "External active") || strings.Contains(routerText, testExternalBody) {
		t.Fatalf("router after external metadata sync:\n%s", routerText)
	}
	beforeRepeat := treeSnapshot(t, root)
	report, err = service.Sync(context.Background(), rule.SyncRequest{Selection: selection, Path: testPathDdd})
	if err != nil || report.HasConflicts() || len(report.Proposed) != 0 {
		t.Fatalf("repeat external sync = report %#v err=%v", report, err)
	}
	if afterRepeat := treeSnapshot(t, root); !reflect.DeepEqual(beforeRepeat, afterRepeat) {
		t.Fatalf("repeat external sync changed tree")
	}
}
