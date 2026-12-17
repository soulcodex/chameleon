package rules_test

import (
	"context"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/rule"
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
		Selection: check.RootSelection{Explicit: true, Path: root},
		Name:      testGoName,
		Path:      testPathDdd,
		Format:    rule.SourceFormatMarkdown,
	})
	if err != nil {
		t.Fatalf(testSyncErrorFormat, err)
	}
	if !report.HasConflicts() || len(report.Conflicts) == 0 ||
		report.Conflicts[0].Code != "init.router_modified" || report.Conflicts[0].Path != testRouter {
		t.Fatalf(testSyncConflictFmt, report.Conflicts)
	}
	if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("edited-router refusal changed tree:\nbefore=%#v\nafter=%#v", before, after)
	}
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
		Selection: check.RootSelection{Explicit: true, Path: root},
		Path:      testPathDdd,
	})
	if err != nil {
		t.Fatalf(testSyncErrorFormat, err)
	}
	if !report.HasConflicts() || len(report.Conflicts) == 0 || report.Conflicts[0].Code != "rule.profile_type" {
		t.Fatalf(testSyncConflictFmt, report.Conflicts)
	}
	if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("invalid selected scan changed tree:\nbefore=%#v\nafter=%#v", before, after)
	}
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
		Selection: check.RootSelection{Explicit: true, Path: root},
		Path:      testPathDdd,
	})
	if err != nil {
		t.Fatalf(testSyncErrorFormat, err)
	}
	if !report.HasConflicts() || len(report.Conflicts) == 0 ||
		report.Conflicts[0].Code != "markdown.over_line_limit" ||
		report.Conflicts[0].Path != testGuidance+"/"+testActivePath {
		t.Fatalf(testSyncConflictFmt, report.Conflicts)
	}
	if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Fatalf("over-budget refusal changed tree:\nbefore=%#v\nafter=%#v", before, after)
	}
}
