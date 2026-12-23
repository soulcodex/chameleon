package opencode_test

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testScalarStageToken   = "stage-{env:STAGE_LITERAL}"
	testScalarHarnessToken = "harness-{env:HARNESS_LITERAL}"
	testScalarLiteralEnv   = "{env:PROBE_LITERAL_VALUE}"
	testScalarLiteralFile  = "{file:/tmp/probe-literal-file.txt}"
	testScalarLiteralMix   = `pre {env:OTHER_LITERAL} "q" \ slash`
	testScalarCommandArg   = `quoted "arg" \ {env:PROBE_LITERAL_VALUE}`
	testScalarRefPrefix    = "Bearer \"q\" \\ {env:NESTED_LITERAL} "
	testScalarAuthPrefix   = "Bearer \"q\" \\ {file:/tmp/prefix-file} "
	testScalarURL          = "https://example.invalid/mcp?env={env:PROBE_LITERAL_VALUE}&file={file:/tmp/probe-literal-file.txt}"
)

func TestRendererProtectsLiteralNativeConfigScalars(t *testing.T) {
	input := validRenderInput(t)
	input.OutputRoot = filepath.Join(t.TempDir(), testScalarStageToken, "opencode")
	input.HarnessRoot = filepath.Join(t.TempDir(), testScalarHarnessToken, testHarnessFolder)
	input.Settings = []byte(`{"$schema":"https://opencode.ai/config.json?value={env:PROBE_LITERAL_VALUE}","agents":{"expected-id":{"mode":"subagent"}}}`)
	input.MCP = harness.MCPRegistry{Servers: []harness.MCPServer{
		{
			ID:        "literal-probe",
			Transport: harness.MCPTransportStdio,
			Enabled:   false,
			Command: []string{
				"/bin/false", testScalarLiteralEnv, testScalarLiteralFile, testScalarCommandArg,
			},
			WorkingDirectory: harness.MCPWorkingDirectory{
				Kind: harness.MCPWorkingDirectoryRelative,
				Path: testToolsFolder,
			},
			Environment: map[string]harness.MCPValue{
				"LITERAL_ENV":    {Kind: harness.MCPValueLiteral, Literal: testScalarLiteralEnv},
				"LITERAL_FILE":   {Kind: harness.MCPValueLiteral, Literal: testScalarLiteralFile},
				"LITERAL_PREFIX": {Kind: harness.MCPValueLiteral, Literal: testScalarLiteralMix},
				"EXPLICIT_REF": {
					Kind: harness.MCPValueEnvironment, Env: "PROBE_LITERAL_VALUE", Prefix: testScalarRefPrefix,
				},
			},
		},
		{
			ID:        "literal-remote",
			Transport: harness.MCPTransportHTTP,
			Enabled:   false,
			URL:       testScalarURL,
			Headers: map[string]harness.MCPValue{
				"X-Literal": {Kind: harness.MCPValueLiteral, Literal: testScalarLiteralFile},
				"X-Bearer":  {Kind: harness.MCPValueEnvironment, Env: "PROBE_LITERAL_VALUE", Prefix: testBearerPrefix},
			},
			Auth: harness.MCPAuth{
				Mode: harness.MCPAuthHeaders,
				Headers: map[string]harness.MCPEnvRef{
					testAuthorizationKey: {Env: "AUTH_TOKEN", Prefix: testScalarAuthPrefix},
				},
			},
		},
	}}
	files := renderFiles(t, input)
	config := string(files["opencode.jsonc"].Data)
	assert.Equal(t, 3, strings.Count(config, "{env:"), "only explicit EnvRef markers may remain raw")
	assert.Equal(t, 0, strings.Count(config, "{file:"), "literal file tokens must not remain raw")

	var document map[string]any
	require.NoError(t, json.Unmarshal([]byte(config), &document))
	assert.Equal(t, "https://opencode.ai/config.json?value={env:PROBE_LITERAL_VALUE}", document["$schema"])
	instructions, ok := document["instructions"].([]any)
	require.True(t, ok)
	require.Len(t, instructions, 1)
	assert.Equal(t, filepath.ToSlash(filepath.Join(
		input.OutputRoot, testChameleonFolder, testHarnessFolder, "AGENTS.md",
	)), instructions[0])
	mcp, ok := document["mcp"].(map[string]any)
	require.True(t, ok)
	servers, ok := mcp["servers"].(map[string]any)
	require.True(t, ok)

	local := serverMap(t, servers, "literal-probe")
	assert.Equal(t, []any{
		"/bin/false", testScalarLiteralEnv, testScalarLiteralFile, testScalarCommandArg,
	}, local["command"])
	assert.Equal(t, filepath.ToSlash(filepath.Join(input.HarnessRoot, testToolsFolder)), local["cwd"])
	environment, ok := local["environment"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testScalarLiteralEnv, environment["LITERAL_ENV"])
	assert.Equal(t, testScalarLiteralFile, environment["LITERAL_FILE"])
	assert.Equal(t, testScalarLiteralMix, environment["LITERAL_PREFIX"])
	assert.Equal(t, testScalarRefPrefix+"{env:PROBE_LITERAL_VALUE}", environment["EXPLICIT_REF"])
	assert.Equal(t, true, local["disabled"])

	remote := serverMap(t, servers, "literal-remote")
	assert.Equal(t, testScalarURL, remote["url"])
	headers, ok := remote["headers"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, testScalarLiteralFile, headers["X-Literal"])
	assert.Equal(t, "Bearer {env:PROBE_LITERAL_VALUE}", headers["X-Bearer"])
	assert.Equal(t, testScalarAuthPrefix+"{env:AUTH_TOKEN}", headers[testAuthorizationKey])
	assert.Equal(t, false, remote["oauth"])
	assert.Equal(t, true, remote["disabled"])
}
