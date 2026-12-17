package agent_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/check"
)

func TestDeleteResolvesCanonicalIDAtAlternatePath(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testRolesFolder, "team/notes.md", "other/keep.md")
	writeTestFile(t, root, testRolesFolder+"/"+testTeamNotes, activeAgent(testRoleID, testActiveDesc, testActiveBody))
	keepSource := activeAgent("keeper", "Keep unrelated agent.", "KEEP_BODY_SENTINEL")
	writeTestFile(t, root, testRolesFolder+"/other/keep.md", keepSource)
	decoy := activeAgent("decoy", "Unregistered decoy.", "DECOY_SENTINEL")
	writeTestFile(t, root, testRolesFolder+"/"+testCustomEntry, decoy)
	writeTestFile(t, root, "native/agents/"+testCustomEntry, "NATIVE_SENTINEL\n")
	agentsBefore := readTestFile(t, root, testAgentsRoot)
	routerBefore := readTestFile(t, root, testRouterRoot)
	service := testAgentService(t, base)
	report, err := service.Delete(context.Background(), appagent.DeleteRequest{
		Selection: check.RootSelection{Explicit: true, Path: root},
		ID:        testRoleID,
	})
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf(testDeleteReport, report, err)
	}
	if _, err := os.Lstat(filepath.Join(root, testRolesFolder, testTeamDir, "notes.md")); !os.IsNotExist(err) {
		t.Fatalf("selected alternate source still exists: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(root, testRolesFolder, testTeamDir)); err != nil || !info.IsDir() {
		t.Fatalf("parent directory removed: info=%v err=%v", info, err)
	}
	if readTestFile(t, root, testRolesFolder+"/other/keep.md") != keepSource {
		t.Fatal("delete changed unrelated agent source")
	}
	if readTestFile(t, root, testRolesFolder+"/"+testCustomEntry) != decoy {
		t.Fatal("delete removed unregistered decoy matched by guessed filename")
	}
	if readTestFile(t, root, "native/agents/"+testCustomEntry) != "NATIVE_SENTINEL\n" {
		t.Fatal("delete changed native sentinel")
	}
	manifest, findings := validateManifest(t, testValidator(t), readTestFile(t, root, testManifest))
	if len(findings) != 0 || !reflect.DeepEqual(entryStrings(manifest.Locations.Agents.Entries), []string{"other/keep.md"}) {
		t.Fatalf("manifest after delete = %#v findings=%#v", manifest, findings)
	}
	if readTestFile(t, root, testAgentsRoot) != agentsBefore || readTestFile(t, root, testRouterRoot) != routerBefore {
		t.Fatal("agent delete changed root routing files")
	}
}

func TestDeleteRefusesUnknownMissingSymlinkAndDuplicateSources(t *testing.T) {
	t.Run("unregistered id never deletes unregistered file", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		writeTestFile(t, root, testRolesFolder+"/"+testCustomEntry, activeAgent("decoy", "Decoy role.", "DECOY"))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "agent.not_registered") {
			t.Fatalf(testDeleteReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("unregistered delete refusal changed tree")
		}
	})

	t.Run("missing registered source refuses", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "team/notes.md")
		writeTestFile(t, root, testRolesFolder+"/"+testTeamNotes, activeAgent(testRoleID, testActiveDesc, testActiveBody))
		if err := os.Remove(filepath.Join(root, testRolesFolder, testTeamDir, "notes.md")); err != nil {
			t.Fatalf("remove fixture source: %v", err)
		}
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		if err != nil || !report.HasConflicts() {
			t.Fatalf(testDeleteReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("missing source delete refusal changed tree")
		}
	})

	t.Run("final symlink refuses", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "links/linked.md")
		writeTestFile(t, root, testRolesFolder+"/real/linked.md", activeAgent("linked", testActiveDesc, testActiveBody))
		if err := os.MkdirAll(filepath.Join(root, testRolesFolder, "links"), 0o755); err != nil {
			t.Fatalf("mkdir links: %v", err)
		}
		if err := os.Symlink("../real/linked.md", filepath.Join(root, testRolesFolder, "links", "linked.md")); err != nil {
			t.Fatalf("symlink target: %v", err)
		}
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			ID:        "linked",
		})
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "agent.target_not_regular") {
			t.Fatalf(testDeleteReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("final symlink delete refusal changed tree")
		}
	})

	t.Run("duplicate canonical ids refuse", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "a.md", "b.md")
		writeTestFile(t, root, testRolesFolder+"/a.md", activeAgent(testDupRoleID, testActiveDesc, testActiveBody))
		writeTestFile(t, root, testRolesFolder+"/b.md", activeAgent(testDupRoleID, testActiveDesc, testActiveBody))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Delete(context.Background(), appagent.DeleteRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			ID:        testDupRoleID,
		})
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, testDuplicateCode) {
			t.Fatalf(testDeleteReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("duplicate id delete refusal changed tree")
		}
	})
}
