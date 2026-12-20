package cli_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	codeStageChanged     = "sync.stage_changed"
	codeStageReceipt     = "sync.stage_receipt"
	codeStageUnknownData = "sync.stage_unknown_data"
	codeNativeBudget     = "markdown.over_line_limit"
	codeNativeSetting    = "adapter.opencode.unsupported_setting"
)

func TestSyncRejectsLateNativeSettingsErrorBeforeRoutingCommit(t *testing.T) {
	f := newSyncFixture(t)
	f.write(syncSettingsRel, `{"agents":{"architect":{"prompt":"legacy"}}}`)
	installedBefore := installedSnapshot(f)
	before := treeSnapshot(t, f.root)
	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "late native error exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeNativeSetting+"] adapter-config/opencode/settings.jsonc")
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, before, treeSnapshot(t, f.root), "late native error committed routing or stage data")
	assertInstalledPreserved(t, f, installedBefore)
}

func TestSyncNativeOutputBudgetOverrideNullAndCapabilityRefusal(t *testing.T) {
	f := newSyncFixture(t)
	var builder strings.Builder
	builder.WriteString("---\ntype: Agent\nid: architect\ndescription: Architect role description\nstatus: stable\n---\n")
	for index := 0; index < 294; index++ {
		fmt.Fprintf(&builder, "line-%03d\n", index)
	}
	f.write(syncAgentOriginRel, builder.String())
	installedBefore := installedSnapshot(f)
	before := treeSnapshot(t, f.root)
	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "budget conflict exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeNativeBudget+"] team-agents/source/architect.md")
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, before, treeSnapshot(t, f.root), "budget conflict changed tree")
	assertInstalledPreserved(t, f, installedBefore)

	overrideBlock := "markdown:\n  max_lines: 300\n  overrides:\n    team-agents/source/architect.md: 500\n"
	manifest := strings.Replace(f.read(testManifestFile), syncBaseMarkdown, overrideBlock, 1)
	require.NotEqual(t, f.read(testManifestFile), manifest)
	f.write(testManifestFile, manifest)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "override sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	stagedAgent := f.readStage(syncAgentStageRel)
	assert.Greater(t, strings.Count(stagedAgent, "\n"), 300, "native agent output did not cross default ceiling")

	withoutOverride := strings.Replace(f.read(testManifestFile), overrideBlock, syncBaseMarkdown, 1)
	f.write(testManifestFile, withoutOverride)
	withStage := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "removed override exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeNativeBudget+"] team-agents/source/architect.md")
	assert.Equal(t, withStage, treeSnapshot(t, f.root), "budget refusal changed existing stage or sources")

	nullBlock := "markdown:\n  max_lines: null\n"
	f.write(testManifestFile, strings.Replace(f.read(testManifestFile), syncBaseMarkdown, nullBlock, 1))
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "null policy sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Equal(t, stagedAgent, f.readStage(syncAgentStageRel))

	f.write(syncSettingsRel, `{"agents":{"architect":{"prompt":"legacy"}}}`)
	beforePolicy := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "null policy capability refusal exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeNativeSetting+"] adapter-config/opencode/settings.jsonc")
	assert.Equal(t, beforePolicy, treeSnapshot(t, f.root), "capability refusal changed tree")
	assertInstalledPreserved(t, f, installedBefore)
}

func TestSyncProtectsUnknownDriftedStageAndChangedStateFolder(t *testing.T) {
	f := newSyncFixture(t)
	installedBefore := installedSnapshot(f)
	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, syncInitialExitFmt, code, stdout, stderr)
	resetStage := func() {
		t.Helper()
		require.NoError(t, os.RemoveAll(filepath.Join(f.root, syncStateFolder)))
		code, stdout, stderr := f.run(testSyncCommand, testRootFlag, syncHarnessDir)
		require.Equal(t, 0, code, "stage reset sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	agentPath := f.stagePath(syncAgentStageRel)
	originalAgent := readFile(t, agentPath)
	writeFile(t, agentPath, originalAgent+"EDITED_STAGE\n")
	drifted := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "drift exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeStageChanged+"]")
	assert.Equal(t, drifted, treeSnapshot(t, f.root), "drift refusal altered staged or canonical tree")
	assertInstalledPreserved(t, f, installedBefore)

	resetStage()
	receiptPath := f.stagePath(syncReceiptName)
	require.NoError(t, os.Remove(receiptPath))
	missingReceipt := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "missing receipt exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeStageReceipt+"]")
	assert.Equal(t, missingReceipt, treeSnapshot(t, f.root), "missing receipt was recreated or output changed")

	resetStage()
	require.NoError(t, os.MkdirAll(f.stagePath("unknown/empty"), 0o700))
	unknownTree := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "unknown dir exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeStageUnknownData+"]")
	assert.Equal(t, unknownTree, treeSnapshot(t, f.root), "unknown empty stage dir was adopted or removed")

	resetStage()
	writeFile(t, f.stagePath("unowned.txt"), "unowned\n")
	unknownFile := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "unknown file exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeStageUnknownData+"]")
	assert.Equal(t, unknownFile, treeSnapshot(t, f.root), "unknown stage file was adopted or removed")

	resetStage()
	writeFile(t, receiptPath, `{"schema_version":1,"files":[]}`)
	invalidReceipt := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "invalid receipt exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "["+codeStageReceipt+"]")
	assert.Equal(t, invalidReceipt, treeSnapshot(t, f.root), "invalid receipt was overwritten")

	manifest := strings.Replace(
		f.read(testManifestFile),
		"  state:\n    folder: state-root\n",
		"  state:\n    folder: state-two\n", 1,
	)
	require.NotEqual(t, f.read(testManifestFile), manifest)
	oldState := treeSnapshot(t, filepath.Join(f.root, syncStateFolder))
	f.write(testManifestFile, manifest)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "changed state folder exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Equal(t, oldState, treeSnapshot(t, filepath.Join(f.root, syncStateFolder)), "old state folder was scanned or changed")
	newStage := filepath.Join(f.root, "state-two", "staging", syncStageAdapter)
	assert.FileExists(t, filepath.Join(newStage, syncNativeConfigName))
	assert.FileExists(t, filepath.Join(newStage, syncChameleonName, testHarnessDir, testAgentsFile))
	assert.FileExists(t, filepath.Join(newStage, syncReceiptName))
	assertNoSymlinks(t, newStage)
	changedStateTree := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "changed state repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, changedStateTree, treeSnapshot(t, f.root))
}

func TestSyncRejectsSelectedSkillDriftAndProfileCollision(t *testing.T) {
	binary := filepath.Join(t.TempDir(), syncBinaryName)
	buildCLI(t, binary)

	drift := newSyncFixtureWithBinary(t, t.TempDir(), binary)
	drift.write("skill-trees/shared-root/shared-common/SKILL.md", syncSkillMD+"DRIFT_SENTINEL\n")
	lockBefore := drift.read(initLockName)
	installedBefore := installedSnapshot(drift)
	beforeDrift := treeSnapshot(t, drift.root)
	code, stdout, stderr := drift.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "selected drift exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "[lock.content_drift]")
	assert.Equal(t, beforeDrift, treeSnapshot(t, drift.root), "selected drift changed tree")
	assert.Equal(t, lockBefore, drift.read(initLockName))
	assertInstalledPreserved(t, drift, installedBefore)

	collision := newSyncFixtureWithBinary(t, t.TempDir(), binary)
	duplicateEntry := "      - id: shared-tool\n        scope: work\n        enabled: true\n        source: {type: local, path: work-only}\n"
	manifest := strings.Replace(collision.read(testManifestFile), "  state:\n", duplicateEntry+"  state:\n", 1)
	collision.write(testManifestFile, manifest)
	code, stdout, stderr = collision.run(skillCLICommand, "lock", testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "collision fixture lock stdout=%q stderr=%q", stdout, stderr)
	require.Empty(t, stderr)
	beforeCollision := treeSnapshot(t, collision.root)
	code, stdout, stderr = collision.run(testSyncCommand, testRootFlag, syncHarnessDir)
	require.Equal(t, 1, code, "profile collision exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "[skill.profile_collision]")
	assert.Equal(t, beforeCollision, treeSnapshot(t, collision.root), "profile collision changed tree")
}

func TestSyncUnknownAdapterRefusesWithoutEffects(t *testing.T) {
	f := newSyncFixture(t)
	installedBefore := installedSnapshot(f)
	before := treeSnapshot(t, f.root)
	code, stdout, stderr := f.run(testSyncCommand, "--adapter", syncUnknownAdapter, testRootFlag, syncHarnessDir)
	require.Equal(t, 2, code, "unknown adapter exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, testErrorPrefix)
	assert.NotContains(t, stderr, syncUnknownAdapter)
	assert.Equal(t, before, treeSnapshot(t, f.root))
	assertInstalledPreserved(t, f, installedBefore)

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, "--adapter", syncUnknownAdapter, testRootFlag, syncHarnessDir,
	)
	require.Equal(t, 2, code, "apply unknown adapter exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, testErrorPrefix)
	assert.NotContains(t, stderr, syncUnknownAdapter)
	assert.Equal(t, before, treeSnapshot(t, f.root), "apply unknown adapter changed tree")
	assertInstalledPreserved(t, f, installedBefore)
}

func TestSyncAllowsUnconfiguredEmptySkillsWithoutProfileOrLock(t *testing.T) {
	f := newSyncFixture(t)
	root := filepath.Join(t.TempDir(), "empty-harness")
	writeFile(t, filepath.Join(root, testManifestFile), "api_version: chameleon.soulcodex.link/v1alpha\n")
	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, root)
	require.Equal(t, 0, code, "empty model sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	stage := filepath.Join(root, ".chameleon", "staging", syncStageAdapter)
	assert.FileExists(t, filepath.Join(stage, syncNativeConfigName))
	assert.FileExists(t, filepath.Join(stage, syncChameleonName, testHarnessDir, testAgentsFile))
	assert.FileExists(t, filepath.Join(stage, syncChameleonName, testHarnessDir, testRouterFile))
	_, err := os.Lstat(filepath.Join(stage, skillQuerySkillsFolder))
	assert.True(t, os.IsNotExist(err), "empty unconfigured model invented skills output")
	receipt := readFile(t, filepath.Join(stage, syncReceiptName))
	assert.Contains(t, receipt, `"profile":""`)

	emptyBefore := treeSnapshot(t, root)
	code, stdout, stderr = f.run(testSyncCommand, organizeProfileFlag, syncWorkProfile, testRootFlag, root)
	require.Equal(t, 1, code, "explicit missing profile exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "[skill.profile_missing]")
	assert.Equal(t, emptyBefore, treeSnapshot(t, root), "profile refusal changed tree")

	configured := "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n  skills:\n    default_profile: shared\n    scopes:\n      shared: {path: shared}\n    profiles:\n      shared: {scopes: [shared]}\n    entries: []\n"
	writeFile(t, filepath.Join(root, testManifestFile), configured)
	beforeRun := treeSnapshot(t, root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, root)
	require.Equal(t, 1, code, "missing lock exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "[lock.missing]")
	assert.Equal(t, beforeRun, treeSnapshot(t, root), "missing lock refusal changed tree")
}
