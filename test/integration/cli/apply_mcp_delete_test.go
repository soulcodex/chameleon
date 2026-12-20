package cli_test

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const removeRemoteMCPBlock = `    - id: remote-tool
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
	assert.Contains(t, applied, `"remote-tool"`)
	assert.Contains(t, applied, `"local-tool"`)

	manifest := f.read(testManifestFile)
	removed := strings.Replace(manifest, removeRemoteMCPBlock, "", 1)
	require.NotEqual(t, manifest, removed)
	f.write(testManifestFile, removed)
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "delete MCP apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	updated := readFile(t, configPath)
	assert.NotContains(t, updated, `"remote-tool"`)
	assert.NotContains(t, updated, `https://example.invalid/mcp`)
	assert.Contains(t, updated, `"local-tool"`)
	assert.Contains(t, updated, "// keep server comment")
	assert.Contains(t, updated, "// keep unrelated server raw number")
	assert.Contains(t, updated, `"unrelated-server": {"type":"local","command":["keep"],"custom_number":123456789012345678901234567890}`)
	receipt := readFile(t, findReceiptFile(t, f.root, syncStateFolder))
	assert.NotContains(t, receipt, "mcp.servers.remote-tool")
	assert.Contains(t, receipt, "mcp.servers.local-tool")

	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 0, code, "post-delete check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.NotContains(t, stdout, applyDiagnosticPrefix)
}
