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

func writeIntegrationManifest(t *testing.T, f *syncFixture, block string) {
	t.Helper()
	manifest := syncManifestHeader + syncBaseMarkdown + syncManifestRest
	if block != "" {
		manifest = strings.Replace(manifest,
			"api_version: chameleon.soulcodex.link/v1alpha\n",
			"api_version: chameleon.soulcodex.link/v1alpha\n"+block, 1)
	}
	f.write(testManifestFile, manifest)
}

func readJSONDocument(t *testing.T, path string) map[string]any {
	t.Helper()
	var document map[string]any
	require.NoError(t, json.Unmarshal([]byte(readFile(t, path)), &document))
	return document
}

func TestApplyExplicitCopyAndLinkSwitchesPreserveSharedState(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "switch-target"
	target := filepath.Join(f.work, targetRel)
	writeFile(t, filepath.Join(target, applyUnrelatedPath), applyUnrelatedFile)
	writeFile(t, filepath.Join(target, applyAgentsDir, applyUnrelatedAgentFile), applyUnrelatedAgent)
	writeFile(t, filepath.Join(target, applySkillsDir, applyUnrelatedSkillDir, skillQuerySkillFileName), applyUnrelatedSkill)
	configPath := filepath.Join(target, syncNativeConfigName)
	existingConfig := "{\n  // preserve shared comment\n  \"unrelated_setting\": 42,\n  \"unrelated_object\": {\"keep\": \"value\"}\n}\n"
	writeFile(t, configPath, existingConfig)
	require.NoError(t, os.Chmod(configPath, 0o600))

	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	agentPath := filepath.Join(target, applyAgentsDir, applyArchitectFile)
	firstLink := symlinkTarget(t, agentPath)
	assert.True(t, filepath.IsAbs(firstLink))
	assert.Equal(t, filepath.Clean(firstLink), firstLink)
	pairRoot := filepath.Dir(filepath.Dir(firstLink))
	assert.Contains(t, filepath.ToSlash(pairRoot), "/"+syncStateFolder+"/native/opencode/applied/")
	workOnlyLink := filepath.Join(target, applySkillsDir, applyWorkOnly, skillQuerySkillFileName)
	workOnlyInfo, err := os.Lstat(workOnlyLink)
	require.NoError(t, err)
	assert.NotZero(t, workOnlyInfo.Mode()&os.ModeSymlink)
	configAfterInitial := readFile(t, configPath)
	require.Contains(t, configAfterInitial, "// preserve shared comment")
	receiptPath := findReceiptFile(t, f.root, syncStateFolder)
	initialReceipt := readJSONDocument(t, receiptPath)
	assert.Equal(t, float64(2), initialReceipt["schema_version"])
	assert.Equal(t, applyIntegrationSymlink, initialReceipt["integration_mode"])
	assert.Equal(t, syncWorkProfile, initialReceipt["profile"])
	assert.NotEmpty(t, initialReceipt["backing_directories"])
	initialReceiptBytes := readFile(t, receiptPath)
	assert.NotContains(t, initialReceiptBytes, f.root)
	assert.NotContains(t, initialReceiptBytes, pairRoot)
	assert.NotContains(t, initialReceiptBytes, syncArchitectSentinel)

	writeIntegrationManifest(t, f, applyCopyIntegrationBlock)
	code, stdout, stderr = f.run(testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel)
	require.Equal(t, 0, code, "pending copy check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Equal(t, firstLink, symlinkTarget(t, agentPath))
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "copy switch exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	agentInfo, err := os.Lstat(agentPath)
	require.NoError(t, err)
	assert.True(t, agentInfo.Mode().IsRegular(), "explicit copy target is not regular")
	assert.Equal(t, os.FileMode(0o644), agentInfo.Mode().Perm())
	toolPath := filepath.Join(target, applySkillsDir, applySharedCommon, skillQueryBinFolder, applyToolScriptName)
	toolInfo, err := os.Lstat(toolPath)
	require.NoError(t, err)
	assert.True(t, toolInfo.Mode().IsRegular())
	assert.Equal(t, os.FileMode(0o755), toolInfo.Mode().Perm())
	_, err = os.Lstat(workOnlyLink)
	assert.True(t, os.IsNotExist(err), "stale work skill link survived copy switch")
	assert.FileExists(t, filepath.Join(target, applySkillsDir, applyPersonalSkillDir, skillQuerySkillFileName))
	assert.Equal(t, applyUnrelatedFile, readFile(t, filepath.Join(target, applyUnrelatedPath)))
	assert.Equal(t, applyUnrelatedAgent, readFile(t, filepath.Join(target, applyAgentsDir, applyUnrelatedAgentFile)))
	assert.Equal(t, applyUnrelatedSkill, readFile(t, filepath.Join(target, applySkillsDir, applyUnrelatedSkillDir, skillQuerySkillFileName)))
	assert.Equal(t, configAfterInitial, readFile(t, configPath))
	configInfo, err := os.Lstat(configPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), configInfo.Mode().Perm())
	backingEntries, err := os.ReadDir(pairRoot)
	require.NoError(t, err)
	assert.NotEmpty(t, backingEntries, "known empty backing directories were removed")
	walkErr := filepath.WalkDir(pairRoot, func(path string, _ os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, infoErr := os.Lstat(path)
		if infoErr != nil {
			return infoErr
		}
		if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			t.Fatalf("copy switch left backing file or link: %s", path)
		}
		return nil
	})
	require.NoError(t, walkErr)
	assert.DirExists(t, filepath.Join(pairRoot, filepath.FromSlash(applyWorkBackingDir)))
	copyReceiptBytes := readFile(t, receiptPath)
	copyReceipt := readJSONDocument(t, receiptPath)
	assert.Equal(t, float64(2), copyReceipt["schema_version"])
	assert.Equal(t, applyIntegrationCopy, copyReceipt["integration_mode"])
	assert.Equal(t, applyPersonalProfile, copyReceipt["profile"])
	backingDirs, ok := copyReceipt["backing_directories"].([]any)
	require.True(t, ok)
	assert.NotEmpty(t, backingDirs)
	assert.NotContains(t, copyReceiptBytes, pairRoot)
	beforeTarget := rawTreeSnapshot(t, target)
	beforeRoot := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "copy repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "copy repeat changed target")
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "copy repeat changed root")
	assert.Equal(t, copyReceiptBytes, readFile(t, receiptPath))

	writeIntegrationManifest(t, f, applySymlinkIntegrationBlock)
	code, stdout, stderr = f.run(testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel)
	require.Equal(t, 0, code, "pending symlink check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	checkInfo, checkErr := os.Lstat(agentPath)
	require.NoError(t, checkErr)
	assert.True(t, checkInfo.Mode().IsRegular())
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "link switch exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Equal(t, pairRoot, filepath.Dir(filepath.Dir(symlinkTarget(t, agentPath))))
	toolBacking := symlinkTarget(t, toolPath)
	toolBackingInfo, err := os.Lstat(toolBacking)
	require.NoError(t, err)
	assert.True(t, toolBackingInfo.Mode().IsRegular())
	assert.Equal(t, os.FileMode(0o755), toolBackingInfo.Mode().Perm())
	agentBacking := symlinkTarget(t, agentPath)
	agentBackingInfo, err := os.Lstat(agentBacking)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), agentBackingInfo.Mode().Perm())
	_, err = os.Lstat(workOnlyLink)
	assert.True(t, os.IsNotExist(err), "stale work skill link survived link switch")
	assert.DirExists(t, filepath.Join(pairRoot, filepath.FromSlash(applyWorkBackingDir)))
	workBackingDir, err := os.ReadDir(filepath.Join(pairRoot, filepath.FromSlash(applyWorkBackingDir)))
	require.NoError(t, err)
	assert.Empty(t, workBackingDir, "retained work backing directory gained files")
	assert.Equal(t, configAfterInitial, readFile(t, configPath))
	linkReceipt := readJSONDocument(t, receiptPath)
	assert.Equal(t, float64(2), linkReceipt["schema_version"])
	assert.Equal(t, applyIntegrationSymlink, linkReceipt["integration_mode"])
	assert.Equal(t, applyPersonalProfile, linkReceipt["profile"])
	assert.NotEmpty(t, linkReceipt["backing_directories"])
	assert.Equal(t, applyUnrelatedFile, readFile(t, filepath.Join(target, applyUnrelatedPath)))
	assert.Equal(t, applyUnrelatedAgent, readFile(t, filepath.Join(target, applyAgentsDir, applyUnrelatedAgentFile)))
	assert.Equal(t, applyUnrelatedSkill, readFile(t, filepath.Join(target, applySkillsDir, applyUnrelatedSkillDir, skillQuerySkillFileName)))
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-switch check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	linkReceiptBytes := readFile(t, receiptPath)
	beforeTarget = rawTreeSnapshot(t, target)
	beforeRoot = treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, organizeProfileFlag, applyPersonalProfile,
		testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "link repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "link repeat changed target")
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "link repeat changed root")
	assert.Equal(t, linkReceiptBytes, readFile(t, receiptPath))
}

func TestApplyMigratesVerifiedSchema1CopyReceiptReadOnly(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "schema1-target"
	target := filepath.Join(f.work, targetRel)
	writeIntegrationManifest(t, f, applyCopyIntegrationBlock)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	receiptPath := findReceiptFile(t, f.root, syncStateFolder)
	schema2 := readJSONDocument(t, receiptPath)
	delete(schema2, "integration_mode")
	delete(schema2, "backing_directories")
	schema2["schema_version"] = 1
	legacyBytes, err := json.Marshal(schema2)
	require.NoError(t, err)
	legacyBytes = append(legacyBytes, '\n')
	require.NoError(t, os.WriteFile(receiptPath, legacyBytes, 0o644))
	beforeTarget := rawTreeSnapshot(t, target)
	beforeRoot := rawTreeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "schema1 check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Equal(t, string(legacyBytes), readFile(t, receiptPath), "schema1 check rewrote receipt")
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "schema1 check changed target")
	assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "schema1 check changed root")

	schema1WithMode := strings.Replace(string(legacyBytes),
		`"schema_version":1`, `"schema_version":1,"integration_mode":"symlink"`, 1)
	require.NoError(t, os.WriteFile(receiptPath, []byte(schema1WithMode), 0o644))
	beforeRoot = rawTreeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "invalid schema1 apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyReceiptInvalidFinding)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "invalid schema1 apply changed target")
	assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "invalid schema1 apply changed root")
	require.NoError(t, os.WriteFile(receiptPath, legacyBytes, 0o644))

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "schema1 migration apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	migratedBytes := readFile(t, receiptPath)
	assert.NotEqual(t, string(legacyBytes), migratedBytes)
	migrated := readJSONDocument(t, receiptPath)
	assert.Equal(t, float64(2), migrated["schema_version"])
	assert.Equal(t, applyIntegrationCopy, migrated["integration_mode"])
	backingDirs, ok := migrated["backing_directories"].([]any)
	require.True(t, ok)
	assert.Empty(t, backingDirs)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "schema1 migration changed target")
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-migration repeat exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, migratedBytes, readFile(t, receiptPath))
	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-migration check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
}

func TestApplyInvalidIntegrationModeRefusesBeforeEffects(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "invalid-mode-target"
	target := filepath.Join(f.work, targetRel)
	writeFile(t, filepath.Join(target, applyUnrelatedPath), applyUnrelatedFile)
	cases := []struct {
		name  string
		block string
	}{
		{name: "unknown string", block: "integration:\n  mode: hardlink\n"},
		{name: "null mode", block: "integration:\n  mode: null\n"},
		{name: "wrong type", block: "integration: [symlink]\n"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			writeIntegrationManifest(t, f, testCase.block)
			beforeRoot := rawTreeSnapshot(t, f.root)
			beforeTarget := rawTreeSnapshot(t, target)
			code, stdout, stderr := f.run(
				testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir,
				applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "invalid dry-run exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Contains(t, stdout, "[manifest.schema_invalid]")
			code, stdout, stderr = f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "invalid apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Contains(t, stdout, "[manifest.schema_invalid]")
			code, stdout, stderr = f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, "invalid-new-target",
			)
			require.Equal(t, 1, code, "invalid new-target apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "invalid mode changed harness")
			assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "invalid mode changed target")
			_, err := os.Lstat(filepath.Join(f.work, "invalid-new-target"))
			assert.True(t, os.IsNotExist(err), "invalid mode created new target root")
		})
	}
}
