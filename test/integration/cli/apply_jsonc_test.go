package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/tailscale/hujson"
)

const preserveConfigJSONC = `{
  // keep root comment
  "$schema": "https://example.invalid/custom-schema.json", // keep schema annotation
  "unrelated_number": 123456789012345678901234567890,
  "unrelated_object": { "huge": 1.0e+300, "comment": /* keep */ "x" },
  "instructions": [
    // preserve existing unrelated entry
    "existing-instruction.md",
  ],
  "mcp": {
    // preserve legacy unique sibling
    "legacy-other": {"type":"local","command":["y"],"enabled":true},
    "servers": {
      // existing unrelated server object
      "unrelated-server": {"type":"local","command":["keep"],"custom_number": 98765432109876543210},
    },
  },
}
`

const preserveMCPOnlyConfigJSONC = `{
  // keep mcp root comment
  "$schema": "https://example.invalid/mcp-schema.json", // keep schema annotation
  "unrelated_number": 111222333444555666777888999000,
  "mcp": {
    // preserve legacy unique sibling
    "legacy-other": {"type":"local","command":["y"],"custom_number": 98765432109876543210},
    // preserve raw timeout number
    "timeout": 456789012345678901234567890,
    // keep trailing note
  },
}
`

func TestApplyPreservesSharedJSONCUnownedDataAndDetectsOwnedDrift(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "jsonc-target"
	target := filepath.Join(f.work, targetRel)
	configPath := filepath.Join(target, syncNativeConfigName)
	writeFile(t, configPath, preserveConfigJSONC)
	require.NoError(t, os.Chmod(configPath, 0o600))

	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyExitFormat, code, stdout, stderr)
	config := readFile(t, configPath)
	info, err := os.Lstat(configPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "shared configuration mode was not preserved")
	for _, snippet := range []string{
		"// keep root comment",
		"// keep schema annotation",
		`"unrelated_number": 123456789012345678901234567890`,
		`"huge": 1.0e+300`,
		`/* keep */ "x"`,
		"// preserve existing unrelated entry",
		`"existing-instruction.md"`,
		"// preserve legacy unique sibling",
		`"legacy-other": {"type":"local","command":["y"],"enabled":true}`,
		"// existing unrelated server object",
		`"unrelated-server": {"type":"local","command":["keep"],"custom_number": 98765432109876543210}`,
	} {
		assert.Contains(t, config, snippet)
	}
	var document map[string]any
	require.NoError(t, json.Unmarshal(standardizeJSONC(t, config), &document))
	instructions := document["instructions"].([]any)
	require.Len(t, instructions, 2)
	assert.Equal(t, "existing-instruction.md", instructions[0])
	assert.Equal(t, filepath.ToSlash(filepath.Join(target, syncChameleonName, syncHarnessFolder, testAgentsFile)), instructions[1])
	servers := syncConfigServers(t, document)
	assert.Contains(t, servers, applyUnrelatedServer)
	assert.Contains(t, servers, applyLocalTool)
	assert.Contains(t, servers, applyRemoteTool)

	receiptRaw := readFile(t, findReceiptFile(t, f.root, syncStateFolder))
	for _, forbidden := range []string{
		applyUnrelatedServer, "existing-instruction", "1234567890", "9876543210",
		"legacy-other", "custom-schema",
	} {
		assert.NotContains(t, receiptRaw, forbidden)
	}

	withUserEdit := strings.Replace(config, `"unrelated_number": 123456789012345678901234567890`,
		`"unrelated_number": 999, // user unowned edit`, 1)
	require.NotEqual(t, config, withUserEdit)
	require.NoError(t, os.WriteFile(configPath, []byte(withUserEdit), 0o600))
	beforeCheck := treeSnapshot(t, f.root)
	beforeTarget := treeSnapshot(t, target)
	for _, command := range []string{testCheck, testDoctorName} {
		code, stdout, stderr = f.run(command, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel)
		require.Equal(t, 0, code, "%s after unowned edit exit=%d stdout=%q stderr=%q", command, code, stdout, stderr)
		assert.NotContains(t, stdout, applyDriftFinding)
		assert.Equal(t, beforeCheck, treeSnapshot(t, f.root), testChangedHarness, command)
		assert.Equal(t, beforeTarget, treeSnapshot(t, target), testChangedTarget, command)
	}
	beforeRepeat := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "repeat apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, withUserEdit, readFile(t, configPath), "repeat apply rewrote unowned edit")
	assert.Equal(t, beforeRepeat, treeSnapshot(t, f.root), "repeat apply changed harness after unowned edit")

	driftedMCP := strings.Replace(withUserEdit, `"disabled":true`, `"disabled":false`, 1)
	require.NotEqual(t, withUserEdit, driftedMCP)
	require.NoError(t, os.WriteFile(configPath, []byte(driftedMCP), 0o600))
	beforeTarget = treeSnapshot(t, target)
	beforeCheck = treeSnapshot(t, f.root)
	for _, command := range []string{testCheck, testDoctorName} {
		code, stdout, stderr = f.run(command, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel)
		require.Equal(t, 1, code, "%s owned MCP drift exit=%d stdout=%q stderr=%q", command, code, stdout, stderr)
		assert.Contains(t, stdout, applyDriftFinding)
		assert.Contains(t, stdout, "native/opencode/opencode.jsonc#mcp.servers.local-tool")
		assert.Equal(t, beforeTarget, treeSnapshot(t, target), testChangedTarget, command)
		assert.Equal(t, beforeCheck, treeSnapshot(t, f.root), testChangedHarness, command)
	}
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "drifted MCP apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyDriftFinding)
	assert.Equal(t, driftedMCP, readFile(t, configPath), "drifted apply rewrote owned MCP")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "drifted apply changed target")
	assert.Equal(t, beforeCheck, treeSnapshot(t, f.root), "drifted apply changed harness")

	driftedInstruction := strings.Replace(withUserEdit, `"`+filepath.ToSlash(filepath.Join(target, syncChameleonName, syncHarnessFolder, testAgentsFile))+`"`,
		`"\u002f`+filepath.ToSlash(strings.TrimPrefix(filepath.Join(target, syncChameleonName, syncHarnessFolder, testAgentsFile), "/"))+`"`, 1)
	require.NotEqual(t, withUserEdit, driftedInstruction)
	require.NoError(t, os.WriteFile(configPath, []byte(driftedInstruction), 0o600))
	code, stdout, stderr = f.run(testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel)
	require.Equal(t, 1, code, "owned instruction drift check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyDriftFinding)
	assert.Contains(t, stdout, applyInstructionsPath)
}

func TestApplyPreservesSemanticallyEqualReceiptBytesAndMode(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "receipt-noop-target"
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyExitFormat, code, stdout, stderr)
	receiptPath := findReceiptFile(t, f.root, syncStateFolder)
	raw := []byte(readFile(t, receiptPath))
	var object map[string]any
	require.NoError(t, json.Unmarshal(raw, &object))
	formatted, err := json.MarshalIndent(object, "", "  ")
	require.NoError(t, err)
	formatted = append(formatted, '\n')
	require.NoError(t, os.WriteFile(receiptPath, formatted, 0o640))
	require.NoError(t, os.Chmod(receiptPath, 0o640))
	beforeHarness := treeSnapshot(t, f.root)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "formatted receipt apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, beforeHarness, treeSnapshot(t, f.root), "semantic receipt no-op changed harness tree")
	assert.Equal(t, string(formatted), readFile(t, receiptPath), "semantic receipt no-op rewrote receipt bytes")
	infoAfter, err := os.Lstat(receiptPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), infoAfter.Mode().Perm())
}

func TestApplyInsertsManagedMCPIntoExistingObjectPreservingRawJSONC(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "jsonc-mcp-object-target"
	target := filepath.Join(f.work, targetRel)
	configPath := filepath.Join(target, syncNativeConfigName)
	writeFile(t, configPath, preserveMCPOnlyConfigJSONC)
	require.NoError(t, os.Chmod(configPath, 0o600))

	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyExitFormat, code, stdout, stderr)
	config := readFile(t, configPath)
	info, err := os.Lstat(configPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "shared mcp configuration mode was not preserved")
	for _, snippet := range []string{
		"// keep mcp root comment",
		"// keep schema annotation",
		`"unrelated_number": 111222333444555666777888999000`,
		"// preserve legacy unique sibling",
		`"legacy-other": {"type":"local","command":["y"],"custom_number": 98765432109876543210}`,
		"// preserve raw timeout number",
		`"timeout": 456789012345678901234567890`,
		"// keep trailing note",
	} {
		assert.Contains(t, config, snippet)
	}
	var document map[string]any
	require.NoError(t, json.Unmarshal(standardizeJSONC(t, config), &document))
	instructions, ok := document["instructions"].([]any)
	require.True(t, ok)
	require.Len(t, instructions, 1)
	assert.Equal(t, filepath.ToSlash(filepath.Join(target, syncChameleonName, syncHarnessFolder, testAgentsFile)), instructions[0])
	servers := syncConfigServers(t, document)
	assert.Contains(t, servers, applyLocalTool)
	assert.Contains(t, servers, applyRemoteTool)
	mcp, ok := document["mcp"].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, mcp, "legacy-other")

	beforeRoot := treeSnapshot(t, f.root)
	beforeTarget := treeSnapshot(t, target)
	for _, command := range []string{testCheck, testDoctorName} {
		code, stdout, stderr = f.run(command, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel)
		require.Equal(t, 0, code, "%s exit=%d stdout=%q stderr=%q", command, code, stdout, stderr)
		assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), testChangedHarness, command)
		assert.Equal(t, beforeTarget, treeSnapshot(t, target), testChangedTarget, command)
	}
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "mcp repeat apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "repeat apply changed harness, receipt or backing")
	assert.Equal(t, beforeTarget, treeSnapshot(t, target), "repeat apply rewrote shared config")
}

func standardizeJSONC(t *testing.T, raw string) []byte {
	t.Helper()
	standard, err := hujson.Standardize([]byte(raw))
	require.NoError(t, err, "JSONC standardize failed")
	return standard
}
