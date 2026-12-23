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

func TestApplyProfileSwitchMCPToggleCanonicalDeletionAndDisablePreserveUnrelatedOutput(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "profile-target"
	target := filepath.Join(f.work, targetRel)
	writeFile(t, filepath.Join(target, applyUnrelatedPath), applyUnrelatedFile)
	writeFile(t, filepath.Join(target, applyAgentsDir, applyUnrelatedAgentFile), applyUnrelatedAgent)
	writeFile(t, filepath.Join(target, applySkillsDir, applyUnrelatedSkillDir, skillQuerySkillFileName), applyUnrelatedSkill)
	lockBefore := f.read(initLockName)
	agentSourceBefore := f.read(syncAgentOriginRel)
	settingsBefore := f.read(syncSettingsRel)

	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	assert.FileExists(t, filepath.Join(target, applySkillsDir, applyWorkOnly, skillQuerySkillFileName))
	assert.FileExists(t, filepath.Join(target, applySkillsDir, applySharedTool, skillQuerySkillFileName))
	assert.FileExists(t, filepath.Join(target, applySkillsDir, applySharedCommon, skillQuerySkillFileName))
	assert.Equal(t, lockBefore, f.read(initLockName))
	assert.Equal(t, agentSourceBefore, f.read(syncAgentOriginRel))
	assert.Equal(t, settingsBefore, f.read(syncSettingsRel))

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "personal apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.FileExists(t, filepath.Join(target, applySkillsDir, "personal-only", skillQuerySkillFileName))
	assert.FileExists(t, filepath.Join(target, applySkillsDir, applySharedTool, skillQuerySkillFileName))
	assert.FileExists(t, filepath.Join(target, applySkillsDir, applySharedCommon, skillQuerySkillFileName))
	_, err := os.Lstat(filepath.Join(target, applySkillsDir, applyWorkOnly, skillQuerySkillFileName))
	assert.True(t, os.IsNotExist(err), "stale previous-profile skill payload survived")
	assert.Equal(t, applyUnrelatedFile, readFile(t, filepath.Join(target, applyUnrelatedPath)))
	assert.Equal(t, applyUnrelatedAgent, readFile(t, filepath.Join(target, applyAgentsDir, applyUnrelatedAgentFile)))
	assert.Equal(t, applyUnrelatedSkill, readFile(t, filepath.Join(target, applySkillsDir, applyUnrelatedSkillDir, skillQuerySkillFileName)))
	assert.Equal(t, lockBefore, f.read(initLockName), "profile switch changed lock")
	assert.Equal(t, agentSourceBefore, f.read(syncAgentOriginRel))
	assert.Equal(t, settingsBefore, f.read(syncSettingsRel))

	manifest := f.read(testManifestFile)
	enabledLocal := strings.Replace(manifest,
		"    - id: local-tool\n      transport: stdio\n      enabled: false\n",
		"    - id: local-tool\n      transport: stdio\n      enabled: true\n", 1)
	require.NotEqual(t, manifest, enabledLocal)
	f.write(testManifestFile, enabledLocal)
	configPath := filepath.Join(target, syncNativeConfigName)
	configBefore := readFile(t, configPath)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "MCP toggle apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	configAfter := readFile(t, configPath)
	assert.NotEqual(t, configBefore, configAfter)
	var document map[string]any
	require.NoError(t, json.Unmarshal([]byte(configAfter), &document))
	servers := syncConfigServers(t, document)
	assert.Equal(t, false, syncServerMap(t, servers, applyLocalTool)["disabled"])
	assert.Equal(t, true, syncServerMap(t, servers, applyRemoteTool)["disabled"])
	assert.Equal(t, applyUnrelatedFile, readFile(t, filepath.Join(target, applyUnrelatedPath)))

	manifest = f.read(testManifestFile)
	removedAgent := strings.Replace(manifest, "      - path: source/architect.md\n", "", 1)
	require.NotEqual(t, manifest, removedAgent)
	f.write(testManifestFile, removedAgent)
	f.write(syncSettingsRel, `{"$schema":"https://opencode.ai/config.json"}`)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "deleted source apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	_, err = os.Lstat(filepath.Join(target, applyAgentsDir, applyArchitectFile))
	assert.True(t, os.IsNotExist(err), "deleted owned agent output survived")
	assert.Equal(t, applyUnrelatedAgent, readFile(t, filepath.Join(target, applyAgentsDir, applyUnrelatedAgentFile)))
	assert.Equal(t, applyUnrelatedSkill, readFile(t, filepath.Join(target, applySkillsDir, applyUnrelatedSkillDir, skillQuerySkillFileName)))
	assert.Equal(t, applyUnrelatedFile, readFile(t, filepath.Join(target, applyUnrelatedPath)))
	assert.Equal(t, lockBefore, f.read(initLockName), "delete apply changed lock")
	receiptRaw := readFile(t, findReceiptFile(t, f.root, syncStateFolder))
	assert.NotContains(t, receiptRaw, "architect")
	assert.NotContains(t, receiptRaw, applyUnrelatedSkillDir)

	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-deletion check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)

	manifest = f.read(testManifestFile)
	disabledSkill := strings.Replace(manifest,
		"      - id: shared-tool\n        scope: shared\n        enabled: true\n",
		"      - id: shared-tool\n        scope: shared\n        enabled: false\n", 1)
	require.NotEqual(t, manifest, disabledSkill)
	f.write(testManifestFile, disabledSkill)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "disabled skill apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	_, err = os.Lstat(filepath.Join(target, applySkillsDir, applySharedTool, skillQuerySkillFileName))
	assert.True(t, os.IsNotExist(err), "disabled owned skill output survived")
	assert.FileExists(t, filepath.Join(target, applySkillsDir, applySharedCommon, skillQuerySkillFileName))
	assert.FileExists(t, filepath.Join(target, applySkillsDir, "personal-only", skillQuerySkillFileName))
	assert.Equal(t, applyUnrelatedFile, readFile(t, filepath.Join(target, applyUnrelatedPath)))
	assert.Equal(t, applyUnrelatedAgent, readFile(t, filepath.Join(target, applyAgentsDir, applyUnrelatedAgentFile)))
	assert.Equal(t, applyUnrelatedSkill, readFile(t, filepath.Join(target, applySkillsDir, applyUnrelatedSkillDir, skillQuerySkillFileName)))
	assert.Equal(t, lockBefore, f.read(initLockName), "disable apply changed lock")
	receiptRaw = readFile(t, findReceiptFile(t, f.root, syncStateFolder))
	var receiptDocument struct {
		SkillIDs []string `json:"skill_ids"`
		Files    []struct {
			Path string `json:"path"`
		} `json:"files"`
	}
	require.NoError(t, json.Unmarshal([]byte(receiptRaw), &receiptDocument))
	assert.NotContains(t, receiptDocument.SkillIDs, applySharedTool)
	for _, file := range receiptDocument.Files {
		assert.NotEqual(t, applySkillsDir+"/"+applySharedTool+"/"+skillQuerySkillFileName, file.Path)
	}
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-disable check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
}
