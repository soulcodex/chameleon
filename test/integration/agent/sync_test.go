package agent_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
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
	require.NoError(t, os.Chmod(sourcePath, 0o640))
	agentsBefore := readTestFile(t, root, testAgentsRoot)
	routerBefore := readTestFile(t, root, testRouterRoot)
	service := testAgentService(t, base)
	selection := source.RootSelection{Explicit: true, Path: root}
	report, err := service.Sync(context.Background(), appagent.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testSyncReport, report)
	require.NotEmpty(t, report.Committed)
	validator := testValidator(t)
	manifest, findings := validateManifest(t, validator, readTestFile(t, root, testManifest))
	assert.Empty(t, findings)
	assert.Equal(t, []string{testNestedAgent}, entryStrings(manifest.Locations.Agents.Entries))
	assert.Equal(t, testSyncSource, readTestFile(t, root, sourceRel), "sync changed source metadata or body bytes")
	info, err := os.Lstat(sourcePath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), info.Mode().Perm(), "source mode after sync")
	assert.Equal(t, agentsBefore, readTestFile(t, root, testAgentsRoot), testSyncRoutingFilesChanged)
	assert.Equal(t, routerBefore, readTestFile(t, root, testRouterRoot), testSyncRoutingFilesChanged)
	checkReport, err := check.New(filesystem.New(base, validator), testPresence{}, nil).Run(context.Background(), check.Request{Root: selection})
	require.NoError(t, err)
	assert.False(t, checkReport.HasErrors())
	assert.Empty(t, checkReport.Warnings)
	beforeRepeat := treeSnapshot(t, root)
	report, err = service.Sync(context.Background(), appagent.SyncRequest{Selection: selection})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat Sync() report=%#v", report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, beforeRepeat, treeSnapshot(t, root), "repeat agent sync changed tree")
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
		Selection: source.RootSelection{Explicit: true, Path: root},
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testSyncReport, report)
	require.NotEmpty(t, report.Committed)
	manifest, findings := validateManifest(t, testValidator(t), readTestFile(t, root, testManifest))
	assert.Empty(t, findings)
	assert.Equal(t, []string{"live.md"}, entryStrings(manifest.Locations.Agents.Entries))
	assert.Equal(t, liveSource, readTestFile(t, root, testRolesFolder+"/live.md"), "sync changed live source bytes")
	assert.Equal(t, "KEEP_SENTINEL\n", readTestFile(t, root, testRolesFolder+"/"+testUnrelatedDir), "sync changed unrelated category file")
	assert.Equal(t, agentsBefore, readTestFile(t, root, testAgentsRoot), testSyncRoutingFilesChanged)
	assert.Equal(t, routerBefore, readTestFile(t, root, testRouterRoot), testSyncRoutingFilesChanged)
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
				Selection: source.RootSelection{Explicit: true, Path: root},
			})
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), testSyncReport, report)
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode), "want conflict %s", testCase.wantCode)
			assert.Equal(t, before, treeSnapshot(t, root), "invalid agent scan changed tree")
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
			Selection: source.RootSelection{Explicit: true, Path: root},
		})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), testSyncReport, report)
		assert.True(t, hasConflictCode(report.Conflicts, "markdown.over_line_limit"))
		assert.Equal(t, before, treeSnapshot(t, root), "over-budget agent sync changed tree")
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
		Selection: source.RootSelection{Explicit: true, Path: root},
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testSyncReport, report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, before, treeSnapshot(t, root), "no-op agent sync changed tree or unusual manifest bytes")
}
