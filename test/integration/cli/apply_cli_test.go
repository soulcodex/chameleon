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

const (
	applyConfigDirFlag    = "--config-dir"
	applyFlag             = "--apply"
	applyNoticeFragment   = "OpenCode may reload changed settings"
	applyTargetRel        = "applied-target"
	applyGlobalAgents     = "GLOBAL_AGENTS_PRESERVE_SENTINEL\n"
	applyDiagnosticPrefix = "[opencode."
	applyConfigDirEnv     = "OPENCODE_CONFIG_DIR"
	applyUnrelatedFile    = "UNRELATED_FILE\n"
	applyUnrelatedAgent   = "UNRELATED_AGENT\n"
)

func TestApplySelectedTargetRepeatDryRunAndOrdinarySyncIsolation(t *testing.T) {
	f := newSyncFixture(t)
	target := filepath.Join(f.work, applyTargetRel)
	require.NoError(t, os.MkdirAll(target, 0o755))
	writeFile(t, filepath.Join(target, testAgentsFile), applyGlobalAgents)
	installedBefore := installedSnapshot(f)

	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyTargetRel,
	)
	require.Equal(t, 0, code, applyExitFormat, code, stdout, stderr)
	assert.Contains(t, stderr, applyNoticeFragment)
	assert.Contains(t, stdout, "[source]")
	assert.Contains(t, stdout, "[target]")
	assert.Equal(t, applyGlobalAgents, readFile(t, filepath.Join(target, testAgentsFile)))
	assertInstalledPreserved(t, f, installedBefore)

	toolInfo, err := os.Lstat(filepath.Join(target, applySkillsDir, applySharedCommon, skillQueryBinFolder, "tool.sh"))
	require.NoError(t, err)
	assert.True(t, toolInfo.Mode().IsRegular(), "installed skill tool is not regular: %v", toolInfo.Mode())
	assert.Equal(t, os.FileMode(0o755), toolInfo.Mode().Perm(), "installed executable skill tool mode")
	skillInfo, err := os.Lstat(filepath.Join(target, applySkillsDir, applySharedCommon, "SKILL.md"))
	require.NoError(t, err)
	assert.True(t, skillInfo.Mode().IsRegular(), "installed skill document is not regular: %v", skillInfo.Mode())
	assert.Equal(t, os.FileMode(0o644), skillInfo.Mode().Perm(), "installed ordinary skill file mode")

	configBytes := readFile(t, filepath.Join(target, syncNativeConfigName))
	assert.Contains(t, configBytes, filepath.ToSlash(target))
	assert.NotContains(t, configBytes, syncStageRel)
	assert.NotContains(t, configBytes, syncExpandedToken)
	var document map[string]any
	require.NoError(t, json.Unmarshal([]byte(configBytes), &document))
	instructions, ok := document["instructions"].([]any)
	require.True(t, ok)
	require.Len(t, instructions, 1)
	assert.Equal(t, filepath.ToSlash(filepath.Join(target, syncChameleonName, syncHarnessFolder, testAgentsFile)), instructions[0])
	servers := syncConfigServers(t, document)
	local := syncServerMap(t, servers, applyLocalTool)
	assert.Equal(t, true, local["disabled"])
	remote := syncServerMap(t, servers, applyRemoteTool)
	assert.Equal(t, true, remote["disabled"])

	agentOutput := readFile(t, filepath.Join(target, applyAgentsDir, applyArchitectFile))
	assert.Contains(t, agentOutput, "name: architect")
	assert.Contains(t, agentOutput, "mode: subagent")
	assert.Contains(t, agentOutput, "model: example/chat#high")
	assert.True(t, strings.HasSuffix(agentOutput, "ARCHITECT_BODY_SENTINEL\n"))
	assert.Equal(t, syncToolMD, readFile(t, filepath.Join(target, applySkillsDir, applySharedTool, skillQuerySkillFileName)))
	assert.Equal(t, syncWorkMD, readFile(t, filepath.Join(target, applySkillsDir, applyWorkOnly, skillQuerySkillFileName)))
	_, err = os.Lstat(filepath.Join(target, syncNativeGuidance+"draft.md"))
	assert.True(t, os.IsNotExist(err))
	_, err = os.Lstat(filepath.Join(f.root, filepath.FromSlash(syncStageRel)))
	assert.True(t, os.IsNotExist(err), "apply unexpectedly created staging output")

	receiptPath := findReceiptFile(t, f.root, syncStateFolder)
	receiptBytes := readFile(t, receiptPath)
	for _, forbidden := range []string{
		syncArchitectSentinel, "SYNC_OUTSIDE_", "Bearer", syncExpandedToken,
		applyTargetRel, f.root,
	} {
		assert.NotContains(t, receiptBytes, forbidden)
	}
	info, err := os.Lstat(receiptPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), info.Mode().Perm())
	dirInfo, err := os.Lstat(filepath.Dir(receiptPath))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o700), dirInfo.Mode().Perm())

	afterApply := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyTargetRel,
	)
	require.Equal(t, 0, code, "repeat apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, afterApply, treeSnapshot(t, f.root), "repeat apply changed bytes or modes")
	assertInstalledPreserved(t, f, installedBefore)

	dryTargetRel := "dry-target"
	sourceBeforeDry := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir,
		applyConfigDirFlag, dryTargetRel,
	)
	require.Equal(t, 0, code, "dry-run apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.NotContains(t, stderr, applyNoticeFragment)
	assert.Contains(t, stdout, testDryRunText)
	assert.Equal(t, sourceBeforeDry, treeSnapshot(t, f.root), "dry-run apply changed harness tree")
	_, err = os.Lstat(filepath.Join(f.work, dryTargetRel))
	assert.True(t, os.IsNotExist(err), "dry-run apply created target root")

	targetBeforeSync := treeSnapshot(t, target)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "ordinary sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Equal(t, targetBeforeSync, treeSnapshot(t, target), "ordinary sync changed applied target")

	code, stdout, stderr = f.run(
		testSyncCommand, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyTargetRel,
	)
	require.Equal(t, 2, code, "config-dir without apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "--config-dir requires --apply")
}

func findReceiptFile(t *testing.T, root, stateFolder string) string {
	t.Helper()
	dir := filepath.Join(root, stateFolder, applyReceiptNamespaceRoot, syncStageAdapter)
	entries, err := os.ReadDir(dir)
	require.NoError(t, err, "receipt namespace missing at %s", dir)
	var receipts []string
	for _, entry := range entries {
		if strings.HasSuffix(entry.Name(), ".json") {
			receipts = append(receipts, filepath.Join(dir, entry.Name()))
		}
	}
	require.Len(t, receipts, 1)
	return receipts[0]
}
