package rules_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/rule"
)

const (
	testSideDir           = "sibling"
	testOutsideSecret     = "OUTSIDE_SECRET_SENTINEL"
	testInsideSentinel    = "INSIDE_SENTINEL"
	testRootAntiSentinel  = "ROOT_ANTI_SENTINEL\n"
	testLinkedRules       = "linked-rules"
	testCaseFile          = "guidance/Go.md"
	testCaseSource        = "---\ntype: Guidance\nstatus: draft\ndescription: Case fixture\n---\nCASE_SENTINEL\n"
	testGhostEntry        = "ddd/ghost.md"
	testLinkEntry         = "ddd/link.md"
	testDeleteRuleEntry   = "ddd/go.md"
	testDeleteRulePath    = "guidance/ddd/go.md"
	testDeleteOutside     = "outside.md"
	testDeleteOutsidePath = "guidance/outside.md"
	testDeleteBody        = "DELETE_BODY_SENTINEL"
	testOutsideBodyKeep   = "OUTSIDE_KEEP_BODY"
)

func TestRuleConfinementRejectsEscapingLinksBeforeMutation(t *testing.T) {
	t.Run("selected scan escape", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300")
		writeTestFile(t, base, filepath.Join(testSideDir, testSecretFile), testOutsideSecret)
		writeTestFile(t, root, testRootAntiSlop, testRootAntiSentinel)
		writeTestFile(t, root, "safekeep.txt", testInsideSentinel)
		if err := os.MkdirAll(filepath.Join(root, testGuidance), 0o755); err != nil {
			t.Fatalf("mkdir guidance: %v", err)
		}
		if err := os.Symlink("../../sibling/secret.md", filepath.Join(root, testGuidance, "escape.md")); err != nil {
			t.Fatalf("symlink escape: %v", err)
		}
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Sync(context.Background(), rule.SyncRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
		})
		if err != nil {
			t.Fatalf(testSyncErrorFormat, err)
		}
		if !report.HasConflicts() || len(report.Conflicts) == 0 || report.Conflicts[0].Code != "path.escape" {
			t.Fatalf(testSyncConflictFmt, report.Conflicts)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatalf("escaping scan changed tree:\nbefore=%#v\nafter=%#v", before, after)
		}
		if got := readTestFile(t, base, filepath.Join(testSideDir, testSecretFile)); got != testOutsideSecret {
			t.Fatalf("outside sibling sentinel changed = %q", got)
		}
		if report.Conflicts[0].Message != "" && strings.Contains(report.Conflicts[0].Message, testOutsideSecret) {
			t.Fatalf("conflict leaked outside sentinel: %#v", report.Conflicts[0])
		}
	})

	t.Run("category root symlink", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testLinkedRules, "300")
		writeTestFile(t, base, filepath.Join(testSideDir, testSecretFile), testOutsideSecret)
		if err := os.Symlink(testSideDir, filepath.Join(root, testLinkedRules)); err != nil {
			t.Fatalf("symlink container: %v", err)
		}
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Add(context.Background(), rule.AddRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			Name:      testLeafName, Format: rule.SourceFormatMarkdown,
		})
		if err != nil {
			t.Fatalf("Add() error = %v", err)
		}
		if !report.HasConflicts() || len(report.Conflicts) == 0 || report.Conflicts[0].Code != "location.symlink" {
			t.Fatalf("Add() conflicts = %#v", report.Conflicts)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatalf("category symlink refusal changed tree")
		}
	})

	t.Run("target directory symlink and case collision", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300")
		writeTestFile(t, base, filepath.Join(testSideDir, testSecretFile), testOutsideSecret)
		if err := os.MkdirAll(filepath.Join(root, testGuidance), 0o755); err != nil {
			t.Fatalf("mkdir guidance: %v", err)
		}
		if err := os.Symlink(filepath.Join("..", testSideDir), filepath.Join(root, testGuidance, "linked")); err != nil {
			t.Fatalf("symlink target directory: %v", err)
		}
		service := testRuleService(t, base)
		before := treeSnapshot(t, root)
		report, err := service.Add(context.Background(), rule.AddRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			Name:      testGoName, Path: "linked", Format: rule.SourceFormatMarkdown,
		})
		if err != nil || !report.HasConflicts() {
			t.Fatalf("linked target Add() report=%#v err=%v", report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatalf("linked target refusal changed tree")
		}

		writeTestFile(t, root, testCaseFile, testCaseSource)
		beforeCase := treeSnapshot(t, root)
		report, err = service.Add(context.Background(), rule.AddRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			Name:      testGoName, Format: rule.SourceFormatMarkdown,
		})
		if err != nil || !report.HasConflicts() {
			t.Fatalf("case collision Add() report=%#v err=%v", report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(beforeCase, after) {
			t.Fatalf("case collision refusal changed tree")
		}
	})
}

func TestDeleteRemovesOnlyRegisteredRegularSource(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testGuidance, "300", testDeleteRuleEntry, testDeleteOutside)
	goSource := activeRule("Delete target", testDeleteBody)
	outsideSource := activeRule("Outside keep", testOutsideBodyKeep)
	writeTestFile(t, root, testDeleteRulePath, goSource)
	writeTestFile(t, root, testDeleteOutsidePath, outsideSource)
	service := testRuleService(t, base)
	report, err := service.Delete(context.Background(), rule.DeleteRequest{
		Selection: check.RootSelection{Explicit: true, Path: root},
		Name:      testGoName, Path: testPathDdd,
	})
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf(testDeleteReportFmt, report, err)
	}
	if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(testDeleteRulePath))); !os.IsNotExist(err) {
		t.Fatalf("deleted source still exists: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(root, testGuidance, testPathDdd)); err != nil || !info.IsDir() {
		t.Fatalf("parent directory removed: info=%v err=%v", info, err)
	}
	if got := readTestFile(t, root, testDeleteOutsidePath); got != outsideSource {
		t.Fatalf("unrelated rule source changed: %q", got)
	}
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	if len(findings) != 0 || !reflect.DeepEqual(entryStrings(manifest.Locations.Rules.Entries), []string{testDeleteOutside}) {
		t.Fatalf("manifest after delete = %#v findings=%#v", manifest, findings)
	}
	routerText := readTestFile(t, root, testRouter)
	if strings.Contains(routerText, "ddd/go.md") || !strings.Contains(routerText, "[guidance/outside.md](guidance/outside.md)") {
		t.Fatalf("router after delete:\n%s", routerText)
	}
}

func TestDeleteRefusesMissingOrSymlinkTarget(t *testing.T) {
	t.Run("unregistered existing source refused", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300")
		writeTestFile(t, root, testGuidancePrefix+"ddd/unregistered.md", activeRule("Unregistered", testDeleteBody))
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Delete(context.Background(), rule.DeleteRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			Name:      "unregistered", Path: testPathDdd,
		})
		if err != nil || !report.HasConflicts() || report.Conflicts[0].Code != "rule.not_registered" {
			t.Fatalf("Delete() report=%#v err=%v", report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("unregistered delete refusal changed tree")
		}
	})

	t.Run("missing target keeps membership", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		manifest := writeManifest(t, root, testGuidance, "300", testGhostEntry)
		writeTestFile(t, root, testDeleteOutsidePath, activeRule("Outside keep", testOutsideBodyKeep))
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Delete(context.Background(), rule.DeleteRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			Name:      "ghost", Path: testPathDdd,
		})
		if err != nil || !report.HasConflicts() || report.Conflicts[0].Code != "rule.target_missing" {
			t.Fatalf(testDeleteReportFmt, report, err)
		}
		if readTestFile(t, root, testManifest) != manifest {
			t.Fatal("missing target delete rewrote manifest membership")
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("missing target delete changed tree")
		}
	})

	t.Run("symlink target refused", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testGuidance, "300", testLinkEntry)
		writeTestFile(t, root, testGuidancePrefix+"ddd/real.md", activeRule("Real target", testDeleteBody))
		if err := os.Symlink("real.md", filepath.Join(root, testGuidance, testPathDdd, "link.md")); err != nil {
			t.Fatalf("symlink rule target: %v", err)
		}
		before := treeSnapshot(t, root)
		service := testRuleService(t, base)
		report, err := service.Delete(context.Background(), rule.DeleteRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			Name:      "link", Path: testPathDdd,
		})
		if err != nil || !report.HasConflicts() || report.Conflicts[0].Code != "rule.target_not_regular" {
			t.Fatalf(testDeleteReportFmt, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("symlink delete refusal changed tree")
		}
	})
}
