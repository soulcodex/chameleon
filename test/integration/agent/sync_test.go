package agent_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/check"
)

const (
	testSyncSource = "---\ntype: Agent\nid: " + testRoleID + "\nstatus: stable\ndescription: " + testActiveDesc +
		"\nx-acme-extra: {literal: keep}\n---\n" + testActiveBody + "\n"
	testLiveID       = "live-role"
	testStaleEntry   = "stale/missing.md"
	testUnrelatedDir = "keep.txt"
)

func TestSyncRegistersAlternateNestedSourcePreservingMetadataBodyModeAndNoOp(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testRolesFolder)
	sourceRel := testRolesFolder + "/" + testNestedAgent
	writeTestFile(t, root, sourceRel, testSyncSource)
	sourcePath := filepath.Join(root, filepath.FromSlash(sourceRel))
	if err := os.Chmod(sourcePath, 0o640); err != nil {
		t.Fatalf("chmod source: %v", err)
	}
	agentsBefore := readTestFile(t, root, testAgentsRoot)
	routerBefore := readTestFile(t, root, testRouterRoot)
	service := testAgentService(t, base)
	selection := check.RootSelection{Explicit: true, Path: root}
	report, err := service.Sync(context.Background(), appagent.SyncRequest{Selection: selection})
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf(testSyncReport, report, err)
	}
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	if len(findings) != 0 || !reflect.DeepEqual(entryStrings(manifest.Locations.Agents.Entries), []string{testNestedAgent}) {
		t.Fatalf("manifest after sync = %#v findings=%#v", manifest, findings)
	}
	if readTestFile(t, root, sourceRel) != testSyncSource {
		t.Fatal("sync changed source metadata or body bytes")
	}
	info, err := os.Lstat(sourcePath)
	if err != nil || info.Mode().Perm() != 0o640 {
		t.Fatalf("source mode after sync = %v err=%v, want 0640", info, err)
	}
	if readTestFile(t, root, testAgentsRoot) != agentsBefore || readTestFile(t, root, testRouterRoot) != routerBefore {
		t.Fatal("agent sync changed root routing files")
	}
	checkReport, err := check.New(filesystem.New(base, validator), testPresence{}).Run(context.Background(), check.Request{Root: selection})
	if err != nil || checkReport.HasErrors() || len(checkReport.Warnings) != 0 {
		t.Fatalf("check after sync = report %#v err=%v", checkReport, err)
	}
	beforeRepeat := treeSnapshot(t, root)
	report, err = service.Sync(context.Background(), appagent.SyncRequest{Selection: selection})
	if err != nil || report.HasConflicts() || len(report.Proposed) != 0 || len(report.Committed) != 0 {
		t.Fatalf("repeat "+testSyncReport, report, err)
	}
	if afterRepeat := treeSnapshot(t, root); !reflect.DeepEqual(beforeRepeat, afterRepeat) {
		t.Fatal("repeat agent sync changed tree")
	}
}

func TestSyncReconcilesMissingMembershipBeforeValidatingAndAddsValid(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeManifest(t, root, testRolesFolder, testStaleEntry)
	liveSource := activeAgent(testLiveID, testActiveDesc, testActiveBody)
	writeTestFile(t, root, testRolesFolder+"/live.md", liveSource)
	writeTestFile(t, root, testRolesFolder+"/"+testUnrelatedDir, "KEEP_SENTINEL\n")
	agentsBefore := readTestFile(t, root, testAgentsRoot)
	routerBefore := readTestFile(t, root, testRouterRoot)
	service := testAgentService(t, base)
	report, err := service.Sync(context.Background(), appagent.SyncRequest{
		Selection: check.RootSelection{Explicit: true, Path: root},
	})
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf(testSyncReport, report, err)
	}
	manifest, findings := validateManifest(t, testValidator(t), readTestFile(t, root, testManifest))
	if len(findings) != 0 || !reflect.DeepEqual(entryStrings(manifest.Locations.Agents.Entries), []string{"live.md"}) {
		t.Fatalf("manifest after reconciliation = %#v findings=%#v", manifest, findings)
	}
	if readTestFile(t, root, testRolesFolder+"/live.md") != liveSource {
		t.Fatal("sync changed live source bytes")
	}
	if readTestFile(t, root, testRolesFolder+"/"+testUnrelatedDir) != "KEEP_SENTINEL\n" {
		t.Fatal("sync changed unrelated category file")
	}
	if readTestFile(t, root, testAgentsRoot) != agentsBefore || readTestFile(t, root, testRouterRoot) != routerBefore {
		t.Fatal("agent sync changed root routing files")
	}
}

func TestSyncRefusesInvalidCategoryScanWithoutWrites(t *testing.T) {
	cases := []struct {
		name     string
		files    map[string]string
		wantCode string
	}{
		{
			name: "duplicate ids under alternate filenames",
			files: map[string]string{
				testRolesFolder + "/a.md": activeAgent(testDupRoleID, testActiveDesc, testActiveBody),
				testRolesFolder + "/b.md": activeAgent(testDupRoleID, testActiveDesc, testActiveBody),
			},
			wantCode: testDuplicateCode,
		},
		{
			name:     "plain markdown",
			files:    map[string]string{testRolesFolder + "/plain.md": "PLAIN_SENTINEL\n"},
			wantCode: "agent.profile_type",
		},
		{
			name: "missing id",
			files: map[string]string{
				testRolesFolder + "/no-id.md": "---\ntype: Agent\nstatus: draft\ndescription: x\n---\nbody\n",
			},
			wantCode: "agent.id_required",
		},
		{
			name: "unsafe id",
			files: map[string]string{
				testRolesFolder + "/bad-id.md": "---\ntype: Agent\nid: Bad Id\nstatus: draft\ndescription: x\n---\nbody\n",
			},
			wantCode: "agent.id_invalid",
		},
		{
			name: "active profile incomplete",
			files: map[string]string{
				testRolesFolder + "/incomplete.md": "---\ntype: Agent\nid: incomplete\nstatus: stable\ndescription: \" \"\n---\n  \n",
			},
			wantCode: "agent.description_required",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			base := t.TempDir()
			root := filepath.Join(base, testHarnessDir)
			initTestHarness(t, base, root)
			writeManifest(t, root, testRolesFolder, testStaleEntry)
			for rel, content := range testCase.files {
				writeTestFile(t, root, rel, content)
			}
			before := treeSnapshot(t, root)
			service := testAgentService(t, base)
			report, err := service.Sync(context.Background(), appagent.SyncRequest{
				Selection: check.RootSelection{Explicit: true, Path: root},
			})
			if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, testCase.wantCode) {
				t.Fatalf("Sync() report=%#v err=%v, want conflict %s", report, err, testCase.wantCode)
			}
			if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
				t.Fatal("invalid agent scan changed tree")
			}
		})
	}
	t.Run("over budget proposed source", func(t *testing.T) {
		base := t.TempDir()
		root := filepath.Join(base, testHarnessDir)
		initTestHarness(t, base, root)
		manifest := strings.Replace(manifestText(testRolesFolder, testStaleEntry), "max_lines: 300", "max_lines: 4", 1)
		writeTestFile(t, root, testManifest, manifest)
		writeTestFile(t, root, testRolesFolder+"/live.md", activeAgent(testLiveID, testActiveDesc, testActiveBody))
		before := treeSnapshot(t, root)
		service := testAgentService(t, base)
		report, err := service.Sync(context.Background(), appagent.SyncRequest{
			Selection: check.RootSelection{Explicit: true, Path: root},
		})
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "markdown.over_line_limit") {
			t.Fatalf(testSyncReport, report, err)
		}
		if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
			t.Fatal("over-budget agent sync changed tree")
		}
	})
}

func TestSyncNoOpPreservesUnusualManifestBytes(t *testing.T) {
	const manifest = "# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json\n" +
		"# top comment survives\n" +
		"api_version: \"chameleon.soulcodex.link/v1alpha\"\n" +
		"markdown: {max_lines: 300}\n" +
		"router: {mode: file}\n" +
		"locations:\n" +
		"  rules: {folder: rules, entries: []}\n" +
		"  agents:\n    folder: 'roles'\n    entries:\n" +
		"      - path: role.md # entry comment survives\n" +
		"mcp:\n  servers:\n" +
		"    - id: one\n      transport: stdio\n      command: &shared_server [example-mcp]\n" +
		"    - id: two\n      transport: stdio\n      command: *shared_server\n"
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeTestFile(t, root, testManifest, manifest)
	roleSource := activeAgent("role", testActiveDesc, testActiveBody)
	writeTestFile(t, root, testRolesFolder+"/role.md", roleSource)
	before := treeSnapshot(t, root)
	service := testAgentService(t, base)
	report, err := service.Sync(context.Background(), appagent.SyncRequest{
		Selection: check.RootSelection{Explicit: true, Path: root},
	})
	if err != nil || report.HasConflicts() || len(report.Proposed) != 0 || len(report.Committed) != 0 {
		t.Fatalf(testSyncReport, report, err)
	}
	if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Fatal("no-op agent sync changed tree or unusual manifest bytes")
	}
}
