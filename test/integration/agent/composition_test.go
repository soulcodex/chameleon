package agent_test

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/check"
	agentdomain "github.com/soulcodex/chameleon/internal/domain/agent"
)

const testOldDefaultAgent = "OLD_DEFAULT_AGENT_SENTINEL\n"

func TestAddCustomAgentDraftPreservesRoutingAndMembership(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testRolesFolder)
	writeTestFile(t, root, "agents/old.md", testOldDefaultAgent)
	unrelated := draftAgent("other-role")
	writeTestFile(t, root, testRolesFolder+"/unrelated.md", unrelated)
	agentsBefore := readTestFile(t, root, testAgentsRoot)
	routerBefore := readTestFile(t, root, testRouterRoot)
	service := testAgentService(t, base)
	report, err := service.Add(context.Background(), appagent.AddRequest{
		Selection: check.RootSelection{Explicit: true, Path: root},
		ID:        testRoleID,
	})
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf(testAddReport, report, err)
	}
	sourceRel := testRolesFolder + "/" + testCustomEntry
	draft := readTestFile(t, root, sourceRel)
	for _, want := range []string{"type: Agent", "id: " + testRoleID, "status: draft", "description:", "Write the agent instructions here."} {
		if !strings.Contains(draft, want) {
			t.Fatalf("draft missing %q:\n%s", want, draft)
		}
	}
	for _, unwanted := range []string{"model", "permission", "allow", "system:", "architect", "reviewer"} {
		if strings.Contains(draft, unwanted) {
			t.Fatalf("draft unexpectedly contains %q:\n%s", unwanted, draft)
		}
	}
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	if len(findings) != 0 {
		t.Fatalf("manifest findings = %#v", findings)
	}
	if got := entryStrings(manifest.Locations.Agents.Entries); !reflect.DeepEqual(got, []string{testCustomEntry}) {
		t.Fatalf("agent entries = %#v, want relative custom entry", got)
	}
	if manifest.Locations.Agents.Folder != testRolesFolder {
		t.Fatalf("agents folder = %q, want custom folder", manifest.Locations.Agents.Folder)
	}
	if readTestFile(t, root, testAgentsRoot) != agentsBefore || readTestFile(t, root, testRouterRoot) != routerBefore {
		t.Fatal("agent add changed root routing files")
	}
	if readTestFile(t, root, "agents/old.md") != testOldDefaultAgent {
		t.Fatal("agent add moved or changed old default container source")
	}
	if readTestFile(t, root, testRolesFolder+"/unrelated.md") != unrelated {
		t.Fatal("agent add adopted or changed unrelated discovered source")
	}
	checkReport, err := check.New(filesystem.New(base, validator), testPresence{}).Run(context.Background(), check.Request{
		Root: check.RootSelection{Explicit: true, Path: root},
	})
	if err != nil || checkReport.HasErrors() || len(checkReport.Warnings) != 1 ||
		checkReport.Warnings[0].Code != "agent.draft" || checkReport.Warnings[0].Path != sourceRel {
		t.Fatalf("check after add = report %#v err=%v", checkReport, err)
	}
}

func TestAddRefusesExistingAlternateIdentityAndCollisionsWithoutWrites(t *testing.T) {
	t.Run("discovered alternate filename duplicate", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		alternate := activeAgent(testRoleID, testActiveDesc, testActiveBody)
		writeTestFile(t, root, testRolesFolder+"/alternate.md", alternate)
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Add(context.Background(), appagent.AddRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, testDuplicateCode) {
			t.Fatalf(testAddReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("duplicate alternate identity refusal changed tree")
		}
	})

	t.Run("registered alternate filename duplicate", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder, "registered/alt.md")
		writeTestFile(t, root, testRolesFolder+"/registered/alt.md", activeAgent(testRoleID, testActiveDesc, testActiveBody))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Add(context.Background(), appagent.AddRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, testDuplicateCode) {
			t.Fatalf(testAddReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("registered duplicate identity refusal changed tree")
		}
	})

	t.Run("case colliding target", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		writeTestFile(t, root, testRolesFolder+"/Custom-Role.md", "CASE_SENTINEL\n")
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Add(context.Background(), appagent.AddRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
			ID:        testRoleID,
		})
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "agent.path_collision") {
			t.Fatalf(testAddReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("case collision refusal changed tree")
		}
	})

	t.Run("reserved and invalid ids", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		writeManifest(t, root, testRolesFolder)
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		for _, raw := range []string{"index", "log", "Bad Role"} {
			if _, err := service.Add(context.Background(), appagent.AddRequest{
				Selection: check.RootSelection{Explicit: true, Path: root},
				ID:        raw,
			}); !errors.Is(err, agentdomain.ErrAgentID) {
				t.Fatalf("Add(%q) error = %v, want ErrAgentID", raw, err)
			}
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("invalid add invocation changed tree")
		}
	})
}
