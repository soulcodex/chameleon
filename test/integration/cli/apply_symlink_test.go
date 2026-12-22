package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyDefaultSymlinkLayoutOrdinarySyncIsolationAndUpdate(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "symlink-target"
	target := filepath.Join(f.work, targetRel)
	require.NoError(t, os.MkdirAll(target, 0o755))
	writeFile(t, filepath.Join(target, testAgentsFile), applyGlobalAgents)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)

	agentPath := filepath.Join(target, applyAgentsDir, applyArchitectFile)
	agentBacking := symlinkTarget(t, agentPath)
	toolPath := filepath.Join(target, applySkillsDir, applySharedCommon, skillQueryBinFolder, applyToolScriptName)
	toolBacking := symlinkTarget(t, toolPath)
	skillPath := filepath.Join(target, applySkillsDir, applySharedCommon, "SKILL.md")
	skillBacking := symlinkTarget(t, skillPath)
	harnessPath := filepath.Join(target, syncNativeAgentsRel)
	harnessBacking := symlinkTarget(t, harnessPath)
	for _, raw := range []string{agentBacking, toolBacking, skillBacking, harnessBacking} {
		assert.True(t, filepath.IsAbs(raw), raw)
		assert.Equal(t, filepath.Clean(raw), raw)
		assert.True(t, strings.HasPrefix(raw,
			filepath.Join(f.root, syncStateFolder, "native", syncStageAdapter, "applied")+string(filepath.Separator)))
	}
	for _, directory := range []string{
		target, filepath.Join(target, applyAgentsDir), filepath.Join(target, applySkillsDir),
		filepath.Join(target, applySkillsDir, applySharedCommon),
		filepath.Join(target, applySkillsDir, applySharedCommon, skillQueryBinFolder),
		filepath.Join(target, syncChameleonName), filepath.Join(target, syncChameleonName, syncHarnessFolder),
	} {
		info, err := os.Lstat(directory)
		require.NoError(t, err, directory)
		assert.True(t, info.IsDir() && info.Mode()&os.ModeSymlink == 0, "not a real directory: %s", directory)
	}
	configPath := filepath.Join(target, syncNativeConfigName)
	configInfo, err := os.Lstat(configPath)
	require.NoError(t, err)
	assert.True(t, configInfo.Mode().IsRegular(), "shared config is not real regular file")
	assert.Equal(t, applyGlobalAgents, readFile(t, filepath.Join(target, testAgentsFile)))
	assert.Equal(t, syncScriptBody, readFile(t, toolPath))
	assert.Equal(t, syncSkillMD, readFile(t, skillPath))
	assert.NotEmpty(t, readFile(t, harnessPath))

	for path, expectedMode := range map[string]os.FileMode{
		agentBacking:   0o644,
		skillBacking:   0o644,
		harnessBacking: 0o644,
		toolBacking:    0o755,
	} {
		info, err := os.Lstat(path)
		require.NoError(t, err)
		assert.True(t, info.Mode().IsRegular(), "backing is not regular: %s", path)
		assert.Equal(t, expectedMode, info.Mode().Perm(), path)
	}
	receiptPath := findReceiptFile(t, f.root, syncStateFolder)
	receiptBytes := readFile(t, receiptPath)
	receipt := readJSONDocument(t, receiptPath)
	assert.Equal(t, float64(2), receipt["schema_version"])
	assert.Equal(t, applyIntegrationSymlink, receipt["integration_mode"])
	assert.Equal(t, syncWorkProfile, receipt["profile"])
	assert.NotContains(t, receiptBytes, f.root)
	assert.NotContains(t, receiptBytes, target)
	assert.NotContains(t, receiptBytes, syncArchitectSentinel)
	assert.NotContains(t, receiptBytes, applyBearerMarker)

	beforeTarget := rawTreeSnapshot(t, target)
	beforeRoot := rawTreeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "repeat symlink apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "repeat apply changed target tree")
	assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "repeat apply changed root tree")
	assert.Equal(t, receiptBytes, readFile(t, receiptPath))

	nativeAgentBefore := readFile(t, agentPath)
	nativeSkillBefore := readFile(t, skillPath)
	nativeToolBefore := readFile(t, toolPath)
	backingAgentBefore := readFile(t, agentBacking)
	backingSkillBefore := readFile(t, skillBacking)
	backingToolBefore := readFile(t, toolBacking)
	configBefore := readFile(t, configPath)
	updatedAgentSource := strings.Replace(f.read(syncAgentOriginRel),
		syncArchitectSentinel, syncArchitectSentinel+"\nUPDATED_AGENT_LINE", 1)
	require.NotEqual(t, f.read(syncAgentOriginRel), updatedAgentSource)
	f.write(syncAgentOriginRel, updatedAgentSource)
	updatedSkill := syncSkillMD + "UPDATED_SKILL_LINE\n"
	f.write("skill-trees/shared-root/shared-common/SKILL.md", updatedSkill)
	updatedTool := syncScriptBody + "echo updated-tool\n"
	f.write("skill-trees/shared-root/shared-common/bin/tool.sh", updatedTool)
	require.NoError(t, os.Chmod(filepath.Join(f.root, "skill-trees/shared-root/shared-common/bin/tool.sh"), 0o755))
	code, stdout, stderr = f.run(skillCLICommand, skillLockCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "relock exit=%d stdout=%q stderr=%q", code, stdout, stderr)

	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "ordinary sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, f.readStage("agents/architect.md"), "UPDATED_AGENT_LINE")
	assert.Equal(t, updatedSkill, f.readStage("skills/shared-common/SKILL.md"))
	assert.Equal(t, updatedTool, f.readStage(applyToolStageRel))
	assert.Equal(t, nativeAgentBefore, readFile(t, agentPath), "ordinary sync changed native agent output")
	assert.Equal(t, nativeSkillBefore, readFile(t, skillPath), "ordinary sync changed native skill output")
	assert.Equal(t, nativeToolBefore, readFile(t, toolPath), "ordinary sync changed native tool output")
	assert.Equal(t, backingAgentBefore, readFile(t, agentBacking), "ordinary sync changed backing agent bytes")
	assert.Equal(t, backingSkillBefore, readFile(t, skillBacking), "ordinary sync changed backing skill bytes")
	assert.Equal(t, backingToolBefore, readFile(t, toolBacking), "ordinary sync changed backing tool bytes")
	assert.Equal(t, agentBacking, symlinkTarget(t, agentPath))
	assert.Equal(t, receiptBytes, readFile(t, receiptPath), "ordinary sync changed applied receipt")

	beforeDryTarget := rawTreeSnapshot(t, target)
	beforeDryRoot := rawTreeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "dry-run update exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "replace state-root/native/opencode/applied/")
	assert.Equal(t, beforeDryTarget, rawTreeSnapshot(t, target), "dry-run update changed target")
	assert.Equal(t, beforeDryRoot, rawTreeSnapshot(t, f.root), "dry-run update changed root")
	assert.Equal(t, nativeAgentBefore, readFile(t, agentPath))

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "update apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, readFile(t, agentPath), "UPDATED_AGENT_LINE")
	assert.Equal(t, updatedSkill, readFile(t, skillPath))
	assert.Equal(t, updatedTool, readFile(t, toolPath))
	assert.Equal(t, readFile(t, agentPath), readFile(t, agentBacking))
	assert.Equal(t, readFile(t, skillPath), readFile(t, skillBacking))
	assert.Equal(t, readFile(t, toolPath), readFile(t, toolBacking))
	toolBackingInfo, err := os.Lstat(toolBacking)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), toolBackingInfo.Mode().Perm())
	assert.Equal(t, agentBacking, symlinkTarget(t, agentPath))
	assert.Equal(t, toolBacking, symlinkTarget(t, toolPath))
	assert.Equal(t, configBefore, readFile(t, configPath))
	assert.NotEqual(t, receiptBytes, readFile(t, receiptPath))
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-update check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	updatedReceipt := readFile(t, receiptPath)
	assert.NotContains(t, updatedReceipt, f.root)
	assert.NotContains(t, updatedReceipt, target)
}

func TestApplyDryRunFirstRepeatAndModeSwitchCreateNothing(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "dry-first-target"
	target := filepath.Join(f.work, targetRel)
	beforeRoot := rawTreeSnapshot(t, f.root)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "dry-run first apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "Proposed (")
	assert.NotContains(t, stdout, syncProposedZero)
	assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "dry-run first apply changed source tree")
	_, err := os.Lstat(target)
	assert.True(t, os.IsNotExist(err), "dry-run first apply created target root")

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "first apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	beforeTarget := rawTreeSnapshot(t, target)
	beforeRoot = rawTreeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "dry-run repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "dry-run repeat changed target")
	assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "dry-run repeat changed source tree")

	writeIntegrationManifest(t, f, applyCopyIntegrationBlock)
	beforeTarget = rawTreeSnapshot(t, target)
	beforeRoot = rawTreeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "dry-run mode switch exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "replace agents/architect.md")
	assert.NotContains(t, stdout, "create agents/architect.md")
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "dry-run mode switch changed target")
	assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "dry-run mode switch changed source tree")
}

func TestInitScaffoldEmitsSymlinkIntegrationAndFreshApplyLinks(t *testing.T) {
	f := newSyncFixture(t)
	freshRoot := "fresh-harness"
	code, stdout, stderr := f.run(testInit, freshRoot)
	require.Equal(t, 0, code, "fresh init exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	manifest := readFile(t, filepath.Join(f.work, freshRoot, testManifestFile))
	assert.Contains(t, manifest, "integration:\n  mode: symlink\n")
	assert.NotContains(t, manifest, "mode: copy")
	freshTarget := "fresh-target"
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, freshRoot, applyConfigDirFlag, freshTarget,
	)
	require.Equal(t, 0, code, "fresh apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	agentsLink := filepath.Join(f.work, freshTarget, syncNativeAgentsRel)
	agentsBacking := symlinkTarget(t, agentsLink)
	assert.True(t, filepath.IsAbs(agentsBacking))
	backingInfo, err := os.Lstat(agentsBacking)
	require.NoError(t, err)
	assert.True(t, backingInfo.Mode().IsRegular())
	configInfo, err := os.Lstat(filepath.Join(f.work, freshTarget, syncNativeConfigName))
	require.NoError(t, err)
	assert.True(t, configInfo.Mode().IsRegular())
}
