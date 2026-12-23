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
	removeRemoteMCPBlock = `    - id: remote-tool
      transport: streamable-http
      enabled: false
      url: https://example.invalid/mcp
      headers:
        X-Trace: {env: TRACE_ENV}
      auth:
        mode: headers
        headers:
          Authorization: {env: AUTH_TOKEN, prefix: "Bearer "}
`
	keepFollowingMemberComment = "// KEEP_FOLLOWING_MEMBER_COMMENT"
	keepUnrelatedServerComment = "// KEEP_UNRELATED_SERVER_COMMENT"
	removeLocalMCPBlock        = `    - id: local-tool
      transport: stdio
      enabled: false
      command: [/bin/sh, -c, "echo fixture"]
      cwd: tools
      environment:
        PROBE_TOKEN: {env: PROBE_TOKEN, prefix: "Bearer "}
        LOG_LEVEL: {literal: info}
`
)

func TestApplyDeletesStaleOwnedMCPObjectPreservingUnrelatedConfig(t *testing.T) {
	f := newSyncFixture(t)
	targetRel := "mcp-delete-target"
	target := filepath.Join(f.work, targetRel)
	existing := `{
  // keep server comment
  "mcp": {
    "servers": {
      // keep unrelated server raw number
      "unrelated-server": {"type":"local","command":["keep"],"custom_number":123456789012345678901234567890}
    }
  }
}
`
	writeFile(t, filepath.Join(target, syncNativeConfigName), existing)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	configPath := filepath.Join(target, syncNativeConfigName)
	applied := readFile(t, configPath)
	assert.Contains(t, applied, applyRemoteToolJSON)
	assert.Contains(t, applied, applyLocalToolJSON)

	manifest := f.read(testManifestFile)
	removed := strings.Replace(manifest, removeRemoteMCPBlock, "", 1)
	require.NotEqual(t, manifest, removed)
	f.write(testManifestFile, removed)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "delete MCP apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	updated := readFile(t, configPath)
	assert.NotContains(t, updated, applyRemoteToolJSON)
	assert.NotContains(t, updated, applyRemoteMCPURL)
	assert.Contains(t, updated, applyLocalToolJSON)
	assert.Contains(t, updated, "// keep server comment")
	assert.Contains(t, updated, "// keep unrelated server raw number")
	assert.Contains(t, updated, `"unrelated-server": {"type":"local","command":["keep"],"custom_number":123456789012345678901234567890}`)
	receipt := readFile(t, findReceiptFile(t, f.root, syncStateFolder))
	assert.NotContains(t, receipt, applyRemoteMCPReceiptPath)
	assert.Contains(t, receipt, applyLocalMCPReceiptPath)

	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-delete check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.NotContains(t, stdout, applyDiagnosticPrefix)
}

func TestApplyMCPDeletionPreservesFollowingMemberAndTrailingCommaConfig(t *testing.T) {
	const (
		unrelatedObject = `"unrelated-server": {"type":"local","command":["keep"],"custom_number":123456789012345678901234567890}`
		configSuffix    = "\n\n    }\n  }"
	)
	existing := `{
  // KEEP_FOLLOWING_MEMBER_COMMENT
  "mcp": {
    "servers": {
      // KEEP_UNRELATED_SERVER_COMMENT
      ` + unrelatedObject + `

    }
  }
}
`
	t.Run("following member removal", func(t *testing.T) {
		f := newSyncFixture(t)
		targetRel := "mcp-following-target"
		target := filepath.Join(f.work, targetRel)
		configPath := filepath.Join(target, syncNativeConfigName)
		writeFile(t, configPath, existing)
		code, stdout, stderr := f.run(
			testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
		applied := readFile(t, configPath)
		for _, preserved := range []string{
			applyLocalToolJSON, applyRemoteToolJSON, keepFollowingMemberComment,
			keepUnrelatedServerComment, unrelatedObject,
		} {
			assert.Contains(t, applied, preserved)
		}
		require.Contains(t, applied, configSuffix, "fixture config lost external trailing whitespace")

		manifest := f.read(testManifestFile)
		removed := strings.Replace(manifest, removeLocalMCPBlock, "", 1)
		require.NotEqual(t, manifest, removed)
		f.write(testManifestFile, removed)
		code, stdout, stderr = f.run(
			testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 0, code, "following-member delete MCP apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		updated := readFile(t, configPath)
		for _, preserved := range []string{
			applyRemoteToolJSON, applyRemoteMCPURL, keepFollowingMemberComment,
			keepUnrelatedServerComment, unrelatedObject, configSuffix,
		} {
			assert.Contains(t, updated, preserved)
		}
		assert.NotContains(t, updated, applyLocalToolJSON)
		var document map[string]any
		require.NoError(t, json.Unmarshal(standardizeJSONC(t, updated), &document))
		servers := syncConfigServers(t, document)
		assert.NotContains(t, servers, applyLocalTool)
		assert.Contains(t, servers, applyRemoteTool)
		assert.Contains(t, servers, applyUnrelatedServer)
		receipt := readFile(t, findReceiptFile(t, f.root, syncStateFolder))
		assert.NotContains(t, receipt, applyLocalMCPReceiptPath)
		assert.Contains(t, receipt, applyRemoteMCPReceiptPath)
		code, stdout, stderr = f.run(
			testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 0, code, "post-following-delete check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		assert.NotContains(t, stdout, applyDiagnosticPrefix)
	})

	t.Run("final member with trailing comma", func(t *testing.T) {
		f := newSyncFixture(t)
		targetRel := "mcp-trailing-target"
		target := filepath.Join(f.work, targetRel)
		configPath := filepath.Join(target, syncNativeConfigName)
		writeFile(t, configPath, existing)
		code, stdout, stderr := f.run(
			testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
		applied := readFile(t, configPath)
		require.Contains(t, applied, configSuffix, "fixture config lost external trailing whitespace")
		withTrailing := strings.Replace(applied, configSuffix, ","+configSuffix, 1)
		require.NotEqual(t, applied, withTrailing)
		info, err := os.Lstat(configPath)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(configPath, []byte(withTrailing), info.Mode().Perm()))
		var trailingDocument map[string]any
		require.NoError(t, json.Unmarshal(standardizeJSONC(t, withTrailing), &trailingDocument))

		manifest := f.read(testManifestFile)
		removed := strings.Replace(manifest, removeRemoteMCPBlock, "", 1)
		require.NotEqual(t, manifest, removed)
		f.write(testManifestFile, removed)
		code, stdout, stderr = f.run(
			testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 0, code, "trailing-comma delete MCP apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		updated := readFile(t, configPath)
		for _, preserved := range []string{
			applyLocalToolJSON, keepFollowingMemberComment, keepUnrelatedServerComment,
			unrelatedObject, configSuffix,
		} {
			assert.Contains(t, updated, preserved)
		}
		assert.NotContains(t, updated, applyRemoteToolJSON)
		assert.NotContains(t, updated, applyRemoteMCPURL)
		var document map[string]any
		require.NoError(t, json.Unmarshal(standardizeJSONC(t, updated), &document))
		servers := syncConfigServers(t, document)
		assert.NotContains(t, servers, applyRemoteTool)
		assert.Contains(t, servers, applyLocalTool)
		assert.Contains(t, servers, applyUnrelatedServer)
		receipt := readFile(t, findReceiptFile(t, f.root, syncStateFolder))
		assert.NotContains(t, receipt, applyRemoteMCPReceiptPath)
		assert.Contains(t, receipt, applyLocalMCPReceiptPath)
		code, stdout, stderr = f.run(
			testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
		)
		require.Equal(t, 0, code, "post-trailing-delete check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
		assert.NotContains(t, stdout, applyDiagnosticPrefix)
	})
}
