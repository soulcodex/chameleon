package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckAndApplyRefuseMalformedAndDuplicateTargetConfigWithoutWrites(t *testing.T) {
	const marker = "TARGET_CONFIG_SECRET_MARKER"
	cases := []struct {
		name     string
		content  string
		wantCode string
		wantPath string
	}{
		{
			name:     "malformed target JSONC",
			content:  "{\n  // " + marker + "\n  \"mcp\": {\n    \"servers\": {\n",
			wantCode: "opencode.config_invalid",
			wantPath: "native/opencode/opencode.jsonc",
		},
		{
			name: "duplicate root mcp key",
			content: `{
  "mcp": {"servers": {}},
  "mcp": {"servers": {"local-tool": {"type":"local","command":["` + marker + `"]}}},
  "unowned_number": 123456789012345678901234567890
}
`,
			wantCode: applyConfigUnsupportedCode,
			wantPath: "native/opencode/opencode.jsonc",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncFixture(t)
			targetRel := "invalid-target-config"
			target := filepath.Join(f.work, targetRel)
			code, stdout, stderr := f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
			configPath := filepath.Join(target, syncNativeConfigName)
			receiptPath := findReceiptFile(t, f.root, syncStateFolder)
			originalReceipt := readFile(t, receiptPath)
			require.NoError(t, os.WriteFile(configPath, []byte(testCase.content), 0o644))
			beforeSource := treeSnapshot(t, f.root)
			beforeTarget := treeSnapshot(t, target)

			code, stdout, stderr = f.run(
				testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "invalid config check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, "["+testCase.wantCode+"]")
			assert.Contains(t, stdout, testCase.wantPath)
			assert.NotContains(t, stdout, marker)
			assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "check invalid config changed harness")
			assert.Equal(t, beforeTarget, treeSnapshot(t, target), "check invalid config changed target")
			assert.Equal(t, testCase.content, readFile(t, configPath), "check invalid config rewrote config")
			assert.Equal(t, originalReceipt, readFile(t, receiptPath), "check invalid config rewrote receipt")

			code, stdout, stderr = f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "invalid config apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Contains(t, stdout, "["+testCase.wantCode+"]")
			assert.Contains(t, stdout, testCase.wantPath)
			assert.NotContains(t, stdout+stderr, marker)
			assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "apply invalid config changed harness")
			assert.Equal(t, beforeTarget, treeSnapshot(t, target), "apply invalid config changed target")
			assert.Equal(t, testCase.content, readFile(t, configPath), "apply invalid config rewrote config")
			assert.Equal(t, originalReceipt, readFile(t, receiptPath), "apply invalid config rewrote receipt")
		})
	}
}

func TestApplyPreservesSingleExistingOpenCodeJSONConfigModeAndUnownedData(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "single-json-target"
	target := filepath.Join(f.work, targetRel)
	configPath := filepath.Join(target, "opencode.json")
	existing := `{
  // keep existing comment
  "unowned_number": 123456789012345678901234567890,
  "unowned_object": {"key": "UNOWNED_VALUE_SENTINEL"}
}
`
	writeFile(t, configPath, existing)
	require.NoError(t, os.Chmod(configPath, 0o600))
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)

	edited := readFile(t, configPath)
	info, err := os.Lstat(configPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "existing single config mode changed")
	for _, preserved := range []string{
		"// keep existing comment",
		`"unowned_number": 123456789012345678901234567890`,
		`"unowned_object": {"key": "UNOWNED_VALUE_SENTINEL"}`,
	} {
		assert.Contains(t, edited, preserved)
	}
	assert.Contains(t, edited, `"instructions"`)
	assert.Contains(t, edited, `"mcp"`)
	_, err = os.Lstat(filepath.Join(target, "opencode.jsonc"))
	assert.True(t, os.IsNotExist(err), "apply created opencode.jsonc for existing opencode.json")
	receipt := readFile(t, findReceiptFile(t, f.root, syncStateFolder))
	assert.Contains(t, receipt, `"config_filename":"opencode.json"`)
	assert.NotContains(t, receipt, `"config_filename":"opencode.jsonc"`)

	beforeTarget := treeSnapshot(t, target)
	beforeSource := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "repeat single-json apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Contains(t, stdout, syncCommittedZero)
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "repeat single-json apply changed target")
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "repeat single-json apply changed harness")

	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "clean single-json check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.NotContains(t, stdout, applyDiagnosticPrefix)
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "clean single-json check changed target")
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "clean single-json check changed harness")
}

func TestCheckAndApplyRefuseMissingOrDuplicateOwnedConfigEntriesWithoutWrites(t *testing.T) {
	instructionPath := func(target string) string {
		return `"` + filepath.ToSlash(filepath.Join(
			target, syncChameleonName, syncHarnessFolder, testAgentsFile,
		)) + `"`
	}
	cases := []struct {
		name     string
		mutate   func(t *testing.T, target, config string) string
		wantCode string
		wantPath string
	}{
		{
			name: "missing owned instruction",
			mutate: func(t *testing.T, target, config string) string {
				t.Helper()
				token := instructionPath(target)
				require.Contains(t, config, token)
				return strings.Replace(config, token, "", 1)
			},
			wantCode: applyOwnedMissingCode,
			wantPath: applyInstructionsPath,
		},
		{
			name: "duplicate owned instruction",
			mutate: func(t *testing.T, target, config string) string {
				t.Helper()
				token := instructionPath(target)
				require.Contains(t, config, token)
				return strings.Replace(config, token, token+",\n    "+token, 1)
			},
			wantCode: applyConfigUnsupportedCode,
			wantPath: applyInstructionsPath,
		},
		{
			name: "missing owned MCP member",
			mutate: func(t *testing.T, _ string, config string) string {
				t.Helper()
				lines := strings.SplitAfter(config, "\n")
				var kept strings.Builder
				removed := false
				for _, line := range lines {
					if strings.Contains(line, applyRemoteToolJSON+":") {
						removed = true
						continue
					}
					kept.WriteString(line)
				}
				require.True(t, removed, "fixture config lacks remote-tool member:\n%s", config)
				return kept.String()
			},
			wantCode: applyOwnedMissingCode,
			wantPath: "native/opencode/opencode.jsonc#mcp.servers.remote-tool",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncFixture(t)
			targetRel := "owned-config-target"
			target := filepath.Join(f.work, targetRel)
			code, stdout, stderr := f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
			configPath := filepath.Join(target, syncNativeConfigName)
			originalConfig := readFile(t, configPath)
			receiptPath := findReceiptFile(t, f.root, syncStateFolder)
			originalReceipt := readFile(t, receiptPath)
			mutated := testCase.mutate(t, target, originalConfig)
			require.NotEqual(t, originalConfig, mutated, "fixture mutation did not change config")
			info, err := os.Lstat(configPath)
			require.NoError(t, err)
			require.NoError(t, os.WriteFile(configPath, []byte(mutated), info.Mode().Perm()))
			beforeSource := treeSnapshot(t, f.root)
			beforeTarget := treeSnapshot(t, target)

			code, stdout, stderr = f.run(
				testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "owned config check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, "["+testCase.wantCode+"]")
			assert.Contains(t, stdout, testCase.wantPath)
			assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "check owned config changed harness")
			assert.Equal(t, beforeTarget, treeSnapshot(t, target), "check owned config changed target")
			assert.Equal(t, mutated, readFile(t, configPath), "check owned config rewrote config")
			assert.Equal(t, originalReceipt, readFile(t, receiptPath), "check owned config rewrote receipt")

			code, stdout, stderr = f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "owned config apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Contains(t, stdout, "["+testCase.wantCode+"]")
			assert.Contains(t, stdout, testCase.wantPath)
			assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "apply owned config changed harness")
			assert.Equal(t, beforeTarget, treeSnapshot(t, target), "apply owned config changed target")
			assert.Equal(t, mutated, readFile(t, configPath), "apply owned config rewrote config")
			assert.Equal(t, originalReceipt, readFile(t, receiptPath), "apply owned config rewrote receipt")
		})
	}
}
