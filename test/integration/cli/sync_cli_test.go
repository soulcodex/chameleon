package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSyncDryRunRealRepeatAndIsolatedNativeView(t *testing.T) {
	f := newSyncFixture(t)
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(initLockName)
	settingsBefore := f.read(syncSettingsRel)
	agentBefore := f.read(syncAgentOriginRel)
	ruleBefore := f.read(syncDeepRuleRel)
	skillsBefore := treeSnapshot(t, filepath.Join(f.root, "skill-trees"))
	installedBefore := installedSnapshot(f)
	rootBefore := treeSnapshot(t, f.root)

	code, stdout, stderr := f.run(testSyncCommand, testDryRunFlag, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "dry-run exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "Dry run: true")
	assert.Contains(t, stdout, "Proposed (")
	assert.NotContains(t, stdout, syncProposedZero)
	assert.Equal(t, rootBefore, treeSnapshot(t, f.root), "dry-run changed root tree")
	assertInstalledPreserved(t, f, installedBefore)

	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "Dry run: false")
	assert.Contains(t, stdout, "Committed (")
	assert.NotContains(t, stdout, syncCommittedZero)
	assert.Contains(t, stdout, "Failed (0)")
	assert.Contains(t, stdout, "Remaining (0)")

	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(initLockName))
	assert.Equal(t, settingsBefore, f.read(syncSettingsRel))
	assert.Equal(t, agentBefore, f.read(syncAgentOriginRel))
	assert.Equal(t, ruleBefore, f.read(syncDeepRuleRel))
	assert.Equal(t, skillsBefore, treeSnapshot(t, filepath.Join(f.root, "skill-trees")))
	assertInstalledPreserved(t, f, installedBefore)

	canonicalAgents := f.read(testAgentsFile)
	assert.True(t, strings.HasPrefix(canonicalAgents, syncPrefixSentinel+"\n"))
	assert.True(t, strings.HasSuffix(canonicalAgents, syncSuffixSentinel+"\n"))
	canonicalRouter := f.read(testRouterFile)
	assert.Contains(t, canonicalRouter, "[guidance/anti-slop.md](guidance/anti-slop.md)")
	assert.Contains(t, canonicalRouter, "[guidance/ddd/deep.md](guidance/ddd/deep.md)")
	assert.Equal(t, canonicalAgents, f.readStage("chameleon/harness/AGENTS.md"))
	assert.Equal(t, canonicalRouter, f.readStage("chameleon/harness/ROUTER.md"))
	assert.Equal(t, syncRuleSource, f.readStage("chameleon/harness/guidance/anti-slop.md"))
	assert.Equal(t, syncDeepRuleSource, f.readStage("chameleon/harness/guidance/ddd/deep.md"))
	for _, absent := range []string{
		"chameleon/harness/guidance/draft.md",
		"chameleon/harness/guidance/guidance/ddd/deep.md",
		"agents/draft-agent.md",
	} {
		_, err := os.Lstat(f.stagePath(absent))
		assert.True(t, os.IsNotExist(err), "unexpected staged path %s", absent)
	}

	agentData := f.readStage(syncAgentStageRel)
	assert.Contains(t, agentData, "name: architect")
	assert.Contains(t, agentData, "description: Architect role description")
	assert.Contains(t, agentData, "mode: subagent")
	assert.Contains(t, agentData, "model: example/chat#high")
	assert.Less(t, strings.Index(agentData, "action: shell"), strings.Index(agentData, "action: edit"))
	assert.Contains(t, agentData, "effect: deny")
	assert.True(t, strings.HasSuffix(agentData, "ARCHITECT_BODY_SENTINEL\n"))

	assert.Equal(t, syncToolMD, f.readStage("skills/shared-tool/SKILL.md"))
	assert.Equal(t, syncSkillMD, f.readStage("skills/shared-common/SKILL.md"))
	assert.Equal(t, syncHiddenBody, f.readStage("skills/shared-common/"+syncHiddenNote))
	assert.Equal(t, string([]byte{0, 1, 255, 10}), f.readStage("skills/shared-common/assets/raw.bin"))
	assert.Equal(t, syncScriptBody, f.readStage("skills/shared-common/bin/tool.sh"))
	assert.Equal(t, syncWorkMD, f.readStage("skills/work-only/SKILL.md"))
	assert.Equal(t, syncSkillMD, f.readStage("skills/shared-common/docs/alias.txt"))
	scriptInfo, err := os.Lstat(f.stagePath("skills/shared-common/bin/tool.sh"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), scriptInfo.Mode().Perm())
	assert.Zero(t, scriptInfo.Mode()&os.ModeSymlink)
	for _, absent := range []string{"skills/personal-only", "skills/disabled-local"} {
		_, statErr := os.Lstat(f.stagePath(absent))
		assert.True(t, os.IsNotExist(statErr), "unselected skill staged at %s", absent)
	}
	assertNoSymlinks(t, filepath.Join(f.root, filepath.FromSlash(syncStageRel)))

	configBytes := f.readStage(syncNativeConfigName)
	assert.NotContains(t, configBytes, syncExpandedToken)
	var document map[string]any
	require.NoError(t, json.Unmarshal([]byte(configBytes), &document))
	instructions, ok := document["instructions"].([]any)
	require.True(t, ok)
	require.Len(t, instructions, 1)
	expectedInstruction := filepath.ToSlash(filepath.Join(
		f.root, filepath.FromSlash(syncStageRel), syncChameleonName, testHarnessDir, testAgentsFile,
	))
	assert.Equal(t, expectedInstruction, instructions[0])
	servers := syncConfigServers(t, document)
	local := syncServerMap(t, servers, "local-tool")
	assert.Equal(t, mcpLocalID, local["type"])
	assert.Equal(t, []any{"/bin/sh", "-c", "echo fixture"}, local["command"])
	assert.Equal(t, filepath.ToSlash(filepath.Join(f.root, "tools")), local["cwd"])
	environment, ok := local["environment"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Bearer {env:PROBE_TOKEN}", environment["PROBE_TOKEN"])
	assert.Equal(t, "info", environment["LOG_LEVEL"])
	assert.Equal(t, true, local["disabled"])
	assert.NotContains(t, local, "enabled")
	remote := syncServerMap(t, servers, "remote-tool")
	assert.Equal(t, "remote", remote["type"])
	assert.Equal(t, "https://example.invalid/mcp", remote["url"])
	headers, ok := remote["headers"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "{env:TRACE_ENV}", headers["X-Trace"])
	assert.Equal(t, "Bearer {env:AUTH_TOKEN}", headers["Authorization"])
	assert.Equal(t, false, remote["oauth"])
	assert.Equal(t, true, remote["disabled"])
	assert.NotContains(t, remote, "enabled")

	stageTree := treeSnapshot(t, filepath.Join(f.root, filepath.FromSlash(syncStageRel)))
	assert.False(t, containsExpandedToken(stageTree), "expanded environment value leaked to staging")
	receiptBytes := f.readStage(syncReceiptName)
	for _, forbidden := range []string{
		"ARCHITECT_BODY_SENTINEL", "ANTI_SLOP_BODY_SENTINEL", "SYNC_OUTSIDE_",
		"Bearer", syncExpandedToken, "echo fixture",
	} {
		assert.NotContains(t, receiptBytes, forbidden)
	}
	var receipt map[string]any
	require.NoError(t, json.Unmarshal([]byte(receiptBytes), &receipt))
	assert.Equal(t, float64(1), receipt["schema_version"])
	assert.Equal(t, syncWorkProfile, receipt["profile"])
	files, ok := receipt["files"].([]any)
	require.True(t, ok)
	assert.NotEmpty(t, files)

	afterFirst := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, afterFirst, treeSnapshot(t, f.root), "repeat sync changed tree or modes")
	assertInstalledPreserved(t, f, installedBefore)

	code, stdout, stderr = f.run(testSyncCommand, organizeProfileFlag, "personal", testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "personal exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(initLockName))
	assert.Equal(t, syncPersonalMD, f.readStage("skills/personal-only/SKILL.md"))
	assert.Equal(t, syncToolMD, f.readStage("skills/shared-tool/SKILL.md"))
	_, err = os.Lstat(f.stagePath("skills/work-only/SKILL.md"))
	assert.True(t, os.IsNotExist(err), "stale selected profile skill survived switch")
	personalReceipt := f.readStage(syncReceiptName)
	assert.Contains(t, personalReceipt, `"profile":"personal"`)
	afterPersonal := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, organizeProfileFlag, "personal", testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "personal repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, afterPersonal, treeSnapshot(t, f.root))
	assertInstalledPreserved(t, f, installedBefore)
}

func TestSyncOmitRouterFilePersistsInlineModeWithoutDanglingRouter(t *testing.T) {
	f := newSyncFixture(t)
	installedBefore := installedSnapshot(f)
	code, stdout, stderr := f.run(testSyncCommand, testOmitRouterFlag, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "inline sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	manifest := f.read(testManifestFile)
	assert.Contains(t, manifest, "# sync manifest comment")
	assert.Contains(t, manifest, "mode: inline")
	assert.Contains(t, manifest, "folder: state-root")
	assert.Contains(t, manifest, "path: source/architect.md")

	agents := f.read(testAgentsFile)
	assert.True(t, strings.HasPrefix(agents, syncPrefixSentinel+"\n"))
	assert.True(t, strings.HasSuffix(agents, syncSuffixSentinel+"\n"))
	assert.Contains(t, agents, "<!-- chameleon:router:mode: inline -->")
	assert.Contains(t, agents, "[guidance/anti-slop.md](guidance/anti-slop.md)")
	assert.Contains(t, agents, "[guidance/ddd/deep.md](guidance/ddd/deep.md)")
	assert.NotContains(t, agents, "[ROUTER.md]")
	_, err := os.Lstat(filepath.Join(f.root, testRouterFile))
	assert.True(t, os.IsNotExist(err), "canonical ROUTER.md survived inline mode")
	assert.Equal(t, agents, f.readStage("chameleon/harness/AGENTS.md"))
	_, err = os.Lstat(f.stagePath("chameleon/harness/ROUTER.md"))
	assert.True(t, os.IsNotExist(err), "staged native view kept dangling ROUTER.md")

	afterInline := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "manifest inline sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Equal(t, afterInline, treeSnapshot(t, f.root), "manifest inline sync changed tree")
	code, stdout, stderr = f.run(testSyncCommand, testOmitRouterFlag, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "inline repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Equal(t, afterInline, treeSnapshot(t, f.root), "inline repeat changed tree")
	assertInstalledPreserved(t, f, installedBefore)
}

func syncConfigServers(t *testing.T, document map[string]any) map[string]any {
	t.Helper()
	mcp, ok := document["mcp"].(map[string]any)
	require.True(t, ok)
	servers, ok := mcp["servers"].(map[string]any)
	require.True(t, ok)
	return servers
}

func syncServerMap(t *testing.T, servers map[string]any, id string) map[string]any {
	t.Helper()
	server, ok := servers[id].(map[string]any)
	require.True(t, ok, "missing MCP server %s", id)
	return server
}
