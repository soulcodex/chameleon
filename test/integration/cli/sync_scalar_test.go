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
	syncScalarToken      = "{env:PROBE_LITERAL_VALUE}"
	syncScalarFileToken  = "{file:/tmp/probe-literal-file.txt}"
	syncScalarCommandArg = `quoted "arg" \ {env:PROBE_LITERAL_VALUE}`
	syncScalarLiteralMix = `pre {env:OTHER_LITERAL} "quoted" \ slash`
	syncScalarManifest   = `api_version: chameleon.soulcodex.link/v1alpha
locations:
  state:
    folder: .config
mcp:
  servers:
    - id: literal-probe
      transport: stdio
      enabled: false
      command:
        - /bin/false
        - "{env:PROBE_LITERAL_VALUE}"
        - "{file:/tmp/probe-literal-file.txt}"
        - 'quoted "arg" \ {env:PROBE_LITERAL_VALUE}'
      cwd: tools
      environment:
        LITERAL_ENV: {literal: "{env:PROBE_LITERAL_VALUE}"}
        LITERAL_FILE: {literal: "{file:/tmp/probe-literal-file.txt}"}
        LITERAL_PREFIX: {literal: 'pre {env:OTHER_LITERAL} "quoted" \ slash'}
        EXPLICIT_REF: {env: PROBE_LITERAL_VALUE, prefix: 'Bearer {env:NESTED_LITERAL} '}
`
)

func TestSyncProtectsLiteralNativeConfigScalars(t *testing.T) {
	f := newSyncFixture(t)
	root := filepath.Join(t.TempDir(), syncScalarToken, syncHarnessDir)
	require.NoError(t, os.MkdirAll(filepath.Join(root, syncToolsFolder), 0o755))
	manifestPath := filepath.Join(root, testManifestFile)
	writeFile(t, manifestPath, syncScalarManifest)
	installedBefore := installedSnapshot(f)

	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, root)
	require.Equal(t, 0, code, "scalar sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	configPath := filepath.Join(
		root, syncXDGConfigDir, syncStagingFolder, syncStageAdapter, syncNativeConfigName,
	)
	config := readFile(t, configPath)
	assert.Equal(t, 1, strings.Count(config, "{env:"), "only explicit EnvRef markers may remain raw")
	assert.Equal(t, 0, strings.Count(config, "{file:"), "literal file tokens must not remain raw")

	var document map[string]any
	require.NoError(t, json.Unmarshal([]byte(config), &document))
	instructions, ok := document["instructions"].([]any)
	require.True(t, ok)
	require.Len(t, instructions, 1)
	assert.Equal(t, filepath.ToSlash(filepath.Join(
		root, syncXDGConfigDir, syncStagingFolder, syncStageAdapter,
		syncChameleonName, syncHarnessFolder, testAgentsFile,
	)), instructions[0])
	mcp, ok := document["mcp"].(map[string]any)
	require.True(t, ok)
	servers, ok := mcp["servers"].(map[string]any)
	require.True(t, ok)
	server, ok := servers["literal-probe"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, []any{
		"/bin/false", syncScalarToken, syncScalarFileToken, syncScalarCommandArg,
	}, server["command"])
	assert.Equal(t, filepath.ToSlash(filepath.Join(root, syncToolsFolder)), server["cwd"])
	environment, ok := server["environment"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, syncScalarToken, environment["LITERAL_ENV"])
	assert.Equal(t, syncScalarFileToken, environment["LITERAL_FILE"])
	assert.Equal(t, syncScalarLiteralMix, environment["LITERAL_PREFIX"])
	assert.Equal(t, "Bearer {env:NESTED_LITERAL} "+syncScalarToken, environment["EXPLICIT_REF"])
	assert.Equal(t, true, server["disabled"])
	assert.Equal(t, syncScalarManifest, readFile(t, manifestPath))
	assertInstalledPreserved(t, f, installedBefore)
}
