package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSkillsTogglePublicCLIOfflineJourney(t *testing.T) {
	h := newSkillQueryHarness(t)

	dryToggle := h.run(skillCLICommand, skillQueryDisableCommand, skillQueryReviewCommand, testDryRunFlag, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, dryToggle.code, "dry toggle exit=%d stdout=%q stderr=%q", dryToggle.code, dryToggle.stdout, dryToggle.stderr)
	require.Empty(t, dryToggle.stderr)
	dryReport := parseMutationReport(t, dryToggle.stdout)
	assert.Equal(t, true, dryReport["dry_run"])
	assert.Equal(t, []string{"replace " + testManifestFile}, actionLines(dryReport["proposed"]))
	assert.Empty(t, actionLines(dryReport["committed"]))
	assert.Equal(t, h.beforeQueries, treeSnapshot(t, h.rootPath), "dry toggle changed tree")

	disableResult := h.run(skillCLICommand, skillQueryDisableCommand, skillQueryReviewCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, disableResult.code, "disable exit=%d stdout=%q stderr=%q", disableResult.code, disableResult.stdout, disableResult.stderr)
	require.Empty(t, disableResult.stderr)
	disableReport := parseMutationReport(t, disableResult.stdout)
	assert.Equal(t, []string{"replace " + testManifestFile}, actionLines(disableReport["committed"]))
	afterDisable := treeSnapshot(t, h.rootPath)
	assertSameCLITreeExcept(t, h.beforeQueries, afterDisable, testManifestFile)
	assert.NotEqual(t, h.manifestBefore, readFile(t, h.manifestPath))
	assert.Contains(t, readFile(t, h.manifestPath), "# keep CLI query comment")
	assert.Equal(t, h.lockBefore, readFile(t, h.lockPath), "disable changed lock bytes")
	info, err := os.Lstat(h.manifestPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(skillQueryManifestMode), info.Mode().Perm())
	scriptInfo, err := os.Lstat(filepath.Join(h.rootPath, skillQuerySkillsFolder, scopeSharedID,
		skillQueryReviewID, skillQueryBinFolder, skillQueryScriptFile))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), scriptInfo.Mode().Perm())

	disabledList := h.run(skillCLICommand, skillQueryListCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, disabledList.code, "disabled list exit=%d stdout=%q stderr=%q", disabledList.code, disabledList.stdout, disabledList.stderr)
	require.Empty(t, disabledList.stderr)
	var listedDisabled skillQueryListOutput
	require.NoError(t, json.Unmarshal([]byte(disabledList.stdout), &listedDisabled), "disabled list json=%q", disabledList.stdout)
	require.Len(t, listedDisabled.Entries, 3)
	assert.Equal(t, false, listedDisabled.Entries[2]["enabled"])
	assert.Equal(t, skillQueryStatusCurrent, listedDisabled.Entries[2]["status"])
	disabledInspect := h.run(skillCLICommand, skillQueryInspectCommand, skillQueryReviewCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, disabledInspect.code, "disabled inspect exit=%d stdout=%q stderr=%q", disabledInspect.code, disabledInspect.stdout, disabledInspect.stderr)
	require.Empty(t, disabledInspect.stderr)
	var inspectedDisabled skillQueryInspectOutput
	require.NoError(t, json.Unmarshal([]byte(disabledInspect.stdout), &inspectedDisabled), "disabled inspect json=%q", disabledInspect.stdout)
	assert.Equal(t, false, inspectedDisabled.Entry["enabled"])
	assert.Equal(t, skillQueryStatusCurrent, inspectedDisabled.Entry["status"])
	require.Len(t, inspectedDisabled.Resources, 3)
	assert.Equal(t, afterDisable, treeSnapshot(t, h.rootPath), "post-disable query changed tree")

	repeatDisable := h.run(skillCLICommand, skillQueryDisableCommand, skillQueryReviewCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, repeatDisable.code, "repeat disable exit=%d stdout=%q stderr=%q", repeatDisable.code, repeatDisable.stdout, repeatDisable.stderr)
	repeatReport := parseMutationReport(t, repeatDisable.stdout)
	assert.Empty(t, actionLines(repeatReport["proposed"]))
	assert.Empty(t, actionLines(repeatReport["committed"]))
	assert.Equal(t, afterDisable, treeSnapshot(t, h.rootPath), "repeat disable changed bytes")

	enableResult := h.run(skillCLICommand, skillQueryEnableCommand, skillQueryReviewCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, enableResult.code, "enable exit=%d stdout=%q stderr=%q", enableResult.code, enableResult.stdout, enableResult.stderr)
	require.Empty(t, enableResult.stderr)
	enableReport := parseMutationReport(t, enableResult.stdout)
	assert.Equal(t, []string{"replace " + testManifestFile}, actionLines(enableReport["committed"]))
	afterEnable := treeSnapshot(t, h.rootPath)
	assertSameCLITreeExcept(t, afterDisable, afterEnable, testManifestFile)
	assert.Equal(t, h.lockBefore, readFile(t, h.lockPath), "enable changed lock bytes")
	repeatEnable := h.run(skillCLICommand, skillQueryEnableCommand, skillQueryReviewCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, repeatEnable.code, "repeat enable exit=%d stdout=%q stderr=%q", repeatEnable.code, repeatEnable.stdout, repeatEnable.stderr)
	repeatEnableReport := parseMutationReport(t, repeatEnable.stdout)
	assert.Empty(t, actionLines(repeatEnableReport["proposed"]))
	assert.Empty(t, actionLines(repeatEnableReport["committed"]))
	assert.Equal(t, afterEnable, treeSnapshot(t, h.rootPath), "repeat enable changed bytes")
	h.assertOfflineSentinels()
}
