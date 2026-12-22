package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyRefusesUnmanagedCollisionsAndDoesNotAdoptReceiptlessOutput(t *testing.T) {
	f := newSyncFixture(t)
	target := filepath.Join(f.work, applyCollisionTargetRel)
	writeFile(t, filepath.Join(target, applyAgentsDir, applyArchitectFile), "UNMANAGED\n")
	beforeRoot := treeSnapshot(t, f.root)
	beforeTarget := treeSnapshot(t, target)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testDryRunFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyCollisionTargetRel,
	)
	require.Equal(t, 1, code, "dry-run collision apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyCollisionFinding)
	assert.Contains(t, stdout, applyArchitectDiagnosticPath)
	assert.Contains(t, stdout, testDryRunText)
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "dry-run collision apply changed harness")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "dry-run collision apply changed target")

	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyCollisionTargetRel,
	)
	require.Equal(t, 1, code, "collision apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyCollisionFinding)
	assert.Contains(t, stdout, applyArchitectDiagnosticPath)
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "collision apply changed harness")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "collision apply changed target")

	clean := newSyncFixture(t)
	cleanTarget := filepath.Join(clean.work, applyReceiptlessTarget)
	code, stdout, stderr = clean.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReceiptlessTarget,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	receipt := findReceiptFile(t, clean.root, syncStateFolder)
	require.NoError(t, os.Remove(receipt))
	beforeRoot = treeSnapshot(t, clean.root)
	beforeTarget = rawTreeSnapshot(t, cleanTarget)
	for _, args := range [][]string{
		{testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReceiptlessTarget},
		{testDoctorName, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReceiptlessTarget},
	} {
		code, stdout, stderr = clean.run(args...)
		require.Equal(t, 1, code, applyLoopExitFormat, args, code, stdout, stderr)
		assert.Contains(t, stdout, applyPathConflictFinding)
		assert.Contains(t, stdout, applyArchitectDiagnosticPath)
		assert.Equal(t, beforeRoot, treeSnapshot(t, clean.root), "%v changed harness", args)
		assert.Equal(t, beforeTarget, rawTreeSnapshot(t, cleanTarget), applyLoopChangedTarget, args)
	}
	code, stdout, stderr = clean.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReceiptlessTarget,
	)
	require.Equal(t, 1, code, "receiptless apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Contains(t, stdout, applyArchitectDiagnosticPath)
	assert.Equal(t, beforeRoot, treeSnapshot(t, clean.root), "receiptless apply adopted matching output")
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, cleanTarget), "receiptless apply changed target")

	manifest := clean.read(testManifestFile)
	changed := strings.Replace(manifest, "  state:\n    folder: state-root\n", "  state:\n    folder: state-two\n", 1)
	require.NotEqual(t, manifest, changed)
	clean.write(testManifestFile, changed)
	oldState := treeSnapshot(t, filepath.Join(clean.root, syncStateFolder))
	beforeChanged := treeSnapshot(t, clean.root)
	code, stdout, stderr = clean.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReceiptlessTarget,
	)
	require.Equal(t, 1, code, "changed state check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Equal(t, oldState, treeSnapshot(t, filepath.Join(clean.root, syncStateFolder)), "old state scanned or changed")
	assert.Equal(t, beforeChanged, treeSnapshot(t, clean.root), "check created new state")
	_, err := os.Lstat(filepath.Join(clean.root, "state-two"))
	assert.True(t, os.IsNotExist(err), "check created changed state folder")
	code, stdout, stderr = clean.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReceiptlessTarget,
	)
	require.Equal(t, 1, code, "changed state apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Equal(t, oldState, treeSnapshot(t, filepath.Join(clean.root, syncStateFolder)), "old state scanned or changed")

	movedRoot := filepath.Join(clean.work, "moved-harness")
	clean.write(testManifestFile, manifest)
	require.NoError(t, os.Rename(clean.root, movedRoot))
	beforeTarget = rawTreeSnapshot(t, cleanTarget)
	oldState = treeSnapshot(t, filepath.Join(movedRoot, syncStateFolder))
	code, stdout, stderr = clean.run(
		testSyncCommand, applyFlag, testRootFlag, "moved-harness", applyConfigDirFlag, applyReceiptlessTarget,
	)
	require.Equal(t, 1, code, "relocated source apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Contains(t, stdout, applyArchitectDiagnosticPath)
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, cleanTarget), "relocated source adopted target output")
	assert.Equal(t, oldState, treeSnapshot(t, filepath.Join(movedRoot, syncStateFolder)), "old receipt state scanned or changed")
}

func TestApplyRefusesAgentAliasSkillLeafAndCaseCollisions(t *testing.T) {
	f := newSyncFixture(t)
	agentTarget := filepath.Join(f.work, "alias-target")
	writeFile(t, filepath.Join(agentTarget, applyAgentsDir, "legacy", "other.md"),
		"---\nname: architect\ndescription: alias\n---\nbody\n")
	skillTarget := filepath.Join(f.work, "skill-target")
	writeFile(t, filepath.Join(skillTarget, applySkillsDir, "legacy", applySharedTool, skillQuerySkillFileName),
		"---\nname: Display Only\ndescription: nested leaf\n---\n# Nested\n")
	caseTarget := filepath.Join(f.work, "case-target")
	writeFile(t, filepath.Join(caseTarget, applyAgentsDir, "Architect.md"), "unowned\n")

	cases := []struct {
		name   string
		target string
		path   string
	}{
		{name: "agent explicit name alias", target: "alias-target", path: "native/opencode/agents/legacy/other.md"},
		{name: "skill nested leaf id", target: "skill-target", path: "native/opencode/skills/legacy/shared-tool/SKILL.md"},
		{name: "file case collision", target: "case-target", path: applyArchitectDiagnosticPath},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			target := filepath.Join(f.work, testCase.target)
			beforeRoot := treeSnapshot(t, f.root)
			beforeTarget := treeSnapshot(t, target)
			code, stdout, stderr := f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, testCase.target,
			)
			require.Equal(t, 1, code, applyExitFormat, code, stdout, stderr)
			assert.Contains(t, stdout, applyDiagnosticPrefix)
			assert.Contains(t, stdout, testCase.path)
			assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "apply changed harness")
			assert.Equal(t, beforeTarget, treeSnapshot(t, target), "apply changed target")

			code, stdout, stderr = f.run(
				testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, testCase.target,
			)
			require.Equal(t, 1, code, applyCheckExitFormat, code, stdout, stderr)
			assert.Contains(t, stdout, applyDiagnosticPrefix)
			assert.Contains(t, stdout, testCase.path)
			assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "check changed harness")
			assert.Equal(t, beforeTarget, treeSnapshot(t, target), applyCheckChangedTarget)
		})
	}
}

func TestApplyRefusesReservedMCPServerShapesAndUnmanagedOwnedKeys(t *testing.T) {
	f := newSyncFixture(t)
	targetPath := filepath.Join(f.work, applyReservedTarget)
	expectedInstruction := filepath.ToSlash(filepath.Join(targetPath, syncChameleonName, syncHarnessFolder, testAgentsFile))
	cases := []struct {
		name     string
		config   string
		wantCode string
		wantPath string
	}{
		{
			name:     "direct legacy servers shape",
			config:   `{"mcp":{"servers":{"type":"local","command":["x"]}}}`,
			wantCode: applyConfigUnsupportedCode,
			wantPath: "native/opencode/opencode.jsonc#mcp.servers",
		},
		{
			name:     "enabled only servers shape",
			config:   `{"mcp":{"servers":{"enabled":true}}}`,
			wantCode: applyConfigUnsupportedCode,
			wantPath: "native/opencode/opencode.jsonc#mcp.servers",
		},
		{
			name:     "legacy root same id",
			config:   `{"mcp":{"local-tool":{"type":"local","command":["x"]}}}`,
			wantCode: applyCollisionCode,
			wantPath: "native/opencode/opencode.jsonc#mcp.local-tool",
		},
		{
			name:     "mcp.servers same id",
			config:   `{"mcp":{"servers":{"local-tool":{"type":"local","command":["x"],"disabled":true}}}}`,
			wantCode: applyCollisionCode,
			wantPath: "native/opencode/opencode.jsonc#mcp.servers.local-tool",
		},
		{
			name:     "instruction intended slot",
			config:   `{"instructions":[` + `"` + expectedInstruction + `"` + `]}`,
			wantCode: applyCollisionCode,
			wantPath: applyInstructionsPath,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			require.NoError(t, os.RemoveAll(targetPath))
			writeFile(t, filepath.Join(targetPath, syncNativeConfigName), testCase.config)
			beforeTarget := treeSnapshot(t, targetPath)
			beforeRoot := treeSnapshot(t, f.root)
			code, stdout, stderr := f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReservedTarget,
			)
			require.Equal(t, 1, code, applyExitFormat, code, stdout, stderr)
			assert.Contains(t, stdout, "["+testCase.wantCode+"]")
			assert.Contains(t, stdout, testCase.wantPath)
			assert.Equal(t, beforeTarget, treeSnapshot(t, targetPath), "apply changed reserved target")
			assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "apply changed harness")
			code, stdout, stderr = f.run(
				testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, applyReservedTarget,
			)
			require.Equal(t, 1, code, applyCheckExitFormat, code, stdout, stderr)
			assert.Contains(t, stdout, "["+testCase.wantCode+"]")
			assert.Equal(t, beforeTarget, treeSnapshot(t, targetPath), applyCheckChangedTarget)
		})
	}
}

func TestApplyRefusesReceiptOwnedLegacyMCPSiblingCollision(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "receipt-legacy-mcp-target"
	target := filepath.Join(f.work, targetRel)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	writeFile(t, filepath.Join(target, applyUnrelatedPath), applyUnrelatedFile)
	require.NoError(t, os.Chmod(filepath.Join(target, applyUnrelatedPath), 0o600))
	configPath := filepath.Join(target, syncNativeConfigName)
	config := readFile(t, configPath)
	updated := strings.Replace(
		config,
		`"mcp": {`,
		"\"mcp\": {\n    \"local-tool\": {\"type\":\"local\",\"command\":[\"x\"]},",
		1,
	)
	require.NotEqual(t, config, updated)
	require.NoError(t, os.WriteFile(configPath, []byte(updated), 0o600))
	beforeRoot := treeSnapshot(t, f.root)
	beforeTarget := rawTreeSnapshot(t, target)
	for _, args := range [][]string{
		{testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel},
		{testDoctorName, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel},
		{testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel},
	} {
		code, stdout, stderr = f.run(args...)
		require.Equal(t, 1, code, applyLoopExitFormat, args, code, stdout, stderr)
		assert.Contains(t, stdout, applyCollisionFinding)
		assert.Contains(t, stdout, "native/opencode/opencode.jsonc#mcp.local-tool")
		assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "%v changed harness, receipt or backing", args)
		assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "%v changed target or unrelated bytes", args)
	}
}
