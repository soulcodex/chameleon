package cli_test

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/cmd/di"
)

const (
	diInnerRule  = "rules/inner-only.md"
	diOuterRule  = "rules/outer-only.md"
	diTextFormat = "text"
)

func runDI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv(testHomeEnv, home)
	t.Setenv(testXDGConfigEnv, filepath.Join(home, syncXDGConfigDir))
	var stdout, stderr bytes.Buffer
	code := di.Run(context.Background(), args, bytes.NewBuffer(nil), &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestCLIRootSelectionNearestExplicitAndInvalid(t *testing.T) {
	outer := t.TempDir()
	inner := filepath.Join(outer, "nested", "inner")
	writeFile(t, filepath.Join(outer, testManifestFile), "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n  rules:\n    entries:\n      - path: outer-only.md\n")
	writeFile(t, filepath.Join(inner, testManifestFile), "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n  rules:\n    entries:\n      - path: inner-only.md\n")
	t.Chdir(inner)

	code, stdout, stderr := runDI(t, testCheck, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 1, code, "nearest root = exit %d stderr %q", code, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, diInnerRule)
	assert.NotContains(t, stdout, diOuterRule)

	for _, args := range [][]string{
		{testRootFlag, outer, testCheck, testFormatFlag, mcpJSONFormat},
		{testCheck, testRootFlag, outer, testFormatFlag, mcpJSONFormat},
	} {
		code, stdout, stderr := runDI(t, args...)
		require.Equal(t, 1, code, "%v = exit %d stderr %q", args, code, stderr)
		require.Empty(t, stderr)
		assert.Contains(t, stdout, diOuterRule)
		assert.NotContains(t, stdout, diInnerRule)
	}

	invalidDir := t.TempDir()
	code, stdout, stderr = runDI(t, testRootFlag, invalidDir, testCheck, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 2, code, "invalid explicit root exit = %d, want 2", code)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, testErrorPrefix)
	assert.NotContains(t, stdout, diInnerRule)
	assert.NotContains(t, stdout, diOuterRule)
	assert.NotContains(t, stderr, "outer-only")
}

func TestCLIReportRedactsMCPLiteralValues(t *testing.T) {
	root := t.TempDir()
	validManifest := `api_version: chameleon.soulcodex.link/v1alpha
mcp:
  servers:
    - id: local
      transport: stdio
      command: [example-mcp, --token, SUPER_SECRET_COMMAND_VALUE]
      environment:
        FAKE: {literal: SUPER_SECRET_ENV_VALUE}
`
	writeFile(t, filepath.Join(root, testManifestFile), validManifest)
	writeFile(t, filepath.Join(root, initLockName), testEmptyLockJSON)
	code, stdout, stderr := runDI(t, testRootFlag, root, testCheck, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "valid MCP check = exit %d stderr %q stdout %q", code, stderr, stdout)
	require.Empty(t, stderr)
	require.NotEmpty(t, stdout)
	var validReport struct {
		Errors   []map[string]any `json:"errors"`
		Warnings []map[string]any `json:"warnings"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &validReport), "valid MCP report invalid: %q", stdout)
	assert.NotNil(t, validReport.Errors, "valid MCP report missing errors array")
	assert.NotNil(t, validReport.Warnings, "valid MCP report missing warnings array")
	assert.Empty(t, validReport.Errors)
	assert.Empty(t, validReport.Warnings)
	combined := stdout + stderr
	assert.NotContains(t, combined, "SUPER_SECRET_COMMAND_VALUE")
	assert.NotContains(t, combined, "SUPER_SECRET_ENV_VALUE")

	invalidManifest := `api_version: chameleon.soulcodex.link/v1alpha
mcp:
  servers:
    - id: bad
      transport: streamable-http
      url: https://user:SUPER_SECRET_URL_VALUE@example.invalid/mcp
      headers:
        Authorization: {literal: SUPER_SECRET_HEADER_VALUE}
      auth:
        mode: headers
        headers:
          Authorization: {literal: SUPER_SECRET_AUTH_VALUE}
`
	writeFile(t, filepath.Join(root, testManifestFile), invalidManifest)
	markers := []string{"SUPER_SECRET_URL_VALUE", "SUPER_SECRET_HEADER_VALUE", "SUPER_SECRET_AUTH_VALUE"}
	testCases := []struct {
		args   []string
		format string
	}{
		{args: []string{testRootFlag, root, testCheck, testFormatFlag, mcpJSONFormat}, format: mcpJSONFormat},
		{args: []string{testDoctorName, testRootFlag, root, testFormatFlag, diTextFormat}, format: diTextFormat},
	}
	for _, testCase := range testCases {
		code, stdout, stderr := runDI(t, testCase.args...)
		require.Equal(t, 1, code, "%v exit = %d, want findings exit, stderr %q", testCase.args, code, stderr)
		require.Empty(t, stderr)
		require.NotEmpty(t, stdout)
		if testCase.format == mcpJSONFormat {
			var report struct {
				Errors   []struct{ Code, Path string } `json:"errors"`
				Warnings []struct{ Code, Path string } `json:"warnings"`
			}
			require.NoError(t, json.Unmarshal([]byte(stdout), &report), "%v report invalid: %q", testCase.args, stdout)
			require.NotEmpty(t, report.Errors)
			assert.NotNil(t, report.Warnings)
			for _, finding := range report.Errors {
				assert.Equal(t, "manifest.schema_invalid", finding.Code)
				assert.Equal(t, testManifestFile, finding.Path)
			}
		} else {
			assert.Contains(t, stdout, "Errors (")
			assert.NotContains(t, stdout, "Errors (0)")
			assert.Contains(t, stdout, "[manifest.schema_invalid] "+testManifestFile)
		}
		combined := stdout + stderr
		for _, marker := range markers {
			assert.NotContains(t, combined, marker, "%v leaked MCP value", testCase.args)
		}
	}
}
