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
	mcpDisableCommand = "disable"
	mcpDeleteCommand  = "delete"
)

func TestMCPDisableDeleteAndMissingFileMapping(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	work, restricted := newCLIWorkspace(t)
	code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
	require.Equal(t, 0, code, "init = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	root := filepath.Join(work, testHarnessDir)
	manifestPath := filepath.Join(root, testManifestFile)
	initManifest := readFile(t, manifestPath)
	servers := "mcp:\n  servers:\n" +
		"    - id: local\n" +
		"      transport: stdio\n" +
		"      enabled: true\n" +
		"      command: [example-mcp]\n" +
		"    - id: remote\n" +
		"      transport: stdio\n" +
		"      enabled: true\n" +
		"      command: [example-mcp, remote]\n"
	customManifest := strings.Replace(initManifest, "mcp:\n  servers: []\n", servers, 1)
	require.NotEqual(t, initManifest, customManifest)
	writeFile(t, manifestPath, customManifest)

	listItems := func() []map[string]any {
		t.Helper()
		code, stdout, stderr := runPublicCLI(t, binary, work, restricted,
			mcpCommand, mcpListCommand, testRootFlag, testHarnessDir, testFormatFlag, mcpJSONFormat)
		require.Equal(t, 0, code, "list = exit %d stdout %q stderr %q", code, stdout, stderr)
		require.Empty(t, stderr)
		var items []map[string]any
		require.NoError(t, json.Unmarshal([]byte(stdout), &items), "list json invalid output=%q", stdout)
		return items
	}
	items := listItems()
	require.Len(t, items, 2)
	assert.Equal(t, mcpLocalID, items[0]["id"])
	assert.Equal(t, true, items[0]["enabled"])
	assert.Equal(t, mcpRemoteID, items[1]["id"])
	assert.Equal(t, true, items[1]["enabled"])

	beforeMissingFile := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		mcpCommand, testAdd, "broken", testRootFlag, testHarnessDir)
	require.Equal(t, 2, code, "missing file flag = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, testErrorPrefix)
	assert.Contains(t, stderr, "MCP add requires --file")
	assert.Equal(t, beforeMissingFile, treeSnapshot(t, root), "missing file refusal changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		mcpCommand, mcpDisableCommand, mcpLocalID, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "disable = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	items = listItems()
	require.Len(t, items, 2)
	assert.Equal(t, false, items[0]["enabled"])
	assert.Equal(t, true, items[1]["enabled"])
	manifestAfterDisable := readFile(t, manifestPath)
	assert.Contains(t, manifestAfterDisable, "id: local")
	assert.Contains(t, manifestAfterDisable, "id: remote")

	beforeDeleteDryRun := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		mcpCommand, mcpDeleteCommand, mcpRemoteID, testDryRunFlag, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "delete dry-run = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "replace "+testManifestFile)
	assert.Equal(t, beforeDeleteDryRun, treeSnapshot(t, root), "delete dry-run changed tree")
	items = listItems()
	require.Len(t, items, 2)
	assert.Equal(t, true, items[1]["enabled"], "delete dry-run removed member")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		mcpCommand, mcpDeleteCommand, mcpRemoteID, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, testDeleteExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	items = listItems()
	require.Len(t, items, 1)
	assert.Equal(t, mcpLocalID, items[0]["id"])
	assert.Equal(t, false, items[0]["enabled"])
	manifestAfterDelete := readFile(t, manifestPath)
	assert.Contains(t, manifestAfterDelete, "id: local")
	assert.NotContains(t, manifestAfterDelete, "id: remote")
	_, err := os.Stat(filepath.Join(root, testManifestFile))
	require.NoError(t, err)
}
