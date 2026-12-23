package mcp_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func TestPresenceRepairWarningsAndEnabledRefusal(t *testing.T) {
	f := newFixture(t)
	manifest := testManifestHead + "mcp:\n  servers:\n" +
		"    - id: needs-env\n" +
		"      transport: stdio\n" +
		"      enabled: true\n" +
		"      command: [example-mcp]\n" +
		"      environment:\n" +
		"        SYNTHETIC_MISSING_TOKEN: {env: SYNTHETIC_MISSING_TOKEN, prefix: 'StalePrefix '}\n" +
		"    - id: warn-env\n" +
		"      transport: stdio\n" +
		"      command: [example-mcp]\n" +
		"      environment:\n" +
		"        SYNTHETIC_DISABLED_TOKEN: {env: SYNTHETIC_DISABLED_TOKEN}\n" +
		"    - id: literal-env\n" +
		"      transport: stdio\n" +
		"      command: [example-mcp]\n" +
		"      environment:\n" +
		"        SAFE_LEVEL: {literal: 'REPAIR_LITERAL_SENTINEL'}\n" +
		"    - id: plain-http\n" +
		"      transport: streamable-http\n" +
		"      url: http://example.invalid/mcp\n" +
		"    - id: loop-http\n" +
		"      transport: streamable-http\n" +
		"      url: http://127.0.0.1:9/mcp\n"
	f.write(testManifest, manifest)
	checkReport := f.check()
	require.True(t, checkReport.HasErrors(), "check errors = %#v", checkReport.Errors)
	require.Len(t, checkReport.Errors, 1)
	assert.Equal(t, testEnvMissingCode, checkReport.Errors[0].Code)
	assert.Equal(t, testManifest, checkReport.Errors[0].Path)
	assert.Contains(t, checkReport.Errors[0].Message, "SYNTHETIC_MISSING_TOKEN")
	require.Len(t, checkReport.Warnings, 2)
	assert.True(t, hasDiagnosticCode(checkReport.Warnings, testEnvMissingCode))
	assert.True(t, hasDiagnosticCode(checkReport.Warnings, testInsecureHTTPCode))
	for _, warning := range checkReport.Warnings {
		if warning.Code == testInsecureHTTPCode {
			assert.Contains(t, warning.Message, "plain-http")
			assert.NotContains(t, warning.Message, "loop-http")
		}
	}
	rendered := fmt.Sprintf(debugFormat, checkReport)
	for _, secret := range []string{"REPAIR_LITERAL_SENTINEL", "StalePrefix "} {
		assert.NotContains(t, rendered, secret, "check report leaked MCP value")
	}
	noOpTree := f.tree()
	report, err := f.setEnabled(mcpIDNeedsEnv, true, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat same-effective toggle report=%#v", report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, noOpTree, f.tree(), "repeat same-effective toggle changed tree")
	report, err = f.setEnabled("warn-env", true, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "enable missing ref report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, testEnvMissingCode))
	assert.Equal(t, noOpTree, f.tree(), "enable missing ref changed tree")
	report, err = f.setEnabled(mcpIDNeedsEnv, false, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "disable repair report=%#v", report)
	assert.Len(t, report.Committed, 1)
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors())
	require.Len(t, checkReport.Warnings, 3)
	report, err = f.setEnabled("literal-env", true, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "enable literal server report=%#v", report)
	assert.Len(t, report.Committed, 1)
	report, err = f.delete(mcpIDNeedsEnv, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "delete repaired server report=%#v", report)
	assert.Len(t, report.Committed, 1)
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors())
	require.Len(t, checkReport.Warnings, 2)
	snapshot := f.load()
	require.Len(t, snapshot.Manifest.MCP.Servers, 4)
	assert.Equal(t, "warn-env", string(snapshot.Manifest.MCP.Servers[0].ID))
}

func TestDeleteRepairsOwnEnabledMissingRefTarget(t *testing.T) {
	f := newFixture(t)
	f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
		"    - id: enabled-target\n"+
		"      transport: stdio\n"+
		"      enabled: true\n"+
		"      command: [example-mcp]\n"+
		"      environment:\n"+
		"        MISSING_TARGET_TOKEN: {env: MISSING_TARGET_TOKEN}\n"+
		"    - id: keep\n"+
		"      transport: stdio\n"+
		"      command: [example-mcp]\n")
	assert.True(t, f.check().HasErrors(), "fixture check should fail before delete repair")
	report, err := f.delete("enabled-target", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "delete enabled missing-ref report=%#v", report)
	assert.Len(t, report.Committed, 1)
	assert.False(t, f.check().HasErrors(), "check after delete repair")
	snapshot := f.load()
	require.Len(t, snapshot.Manifest.MCP.Servers, 1)
	assert.Equal(t, "keep", string(snapshot.Manifest.MCP.Servers[0].ID))
}

func TestCheckReportsMissingCwdAndPlainHTTPWithoutProbe(t *testing.T) {
	f := newFixture(t)
	f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
		"    - id: missing-cwd\n"+
		"      transport: stdio\n"+
		"      command: [example-mcp]\n"+
		"      cwd: missing-dir\n"+
		"    - id: plain\n"+
		"      transport: streamable-http\n"+
		"      url: http://example.invalid/mcp\n"+
		"    - id: local\n"+
		"      transport: streamable-http\n"+
		"      url: http://127.0.0.1:9/mcp\n")
	before := f.tree()
	report := f.check()
	require.Len(t, report.Errors, 1)
	assert.Equal(t, "mcp.cwd_missing", report.Errors[0].Code)
	assert.Equal(t, testManifest, report.Errors[0].Path)
	require.Len(t, report.Warnings, 1)
	assert.Equal(t, testInsecureHTTPCode, report.Warnings[0].Code)
	assert.Contains(t, report.Warnings[0].Message, "plain")
	assert.Equal(t, before, f.tree(), "check changed harness tree")
	_, err := os.Lstat(filepath.Join(f.root, "missing-dir"))
	assert.True(t, errors.Is(err, os.ErrNotExist), "check created cwd directory: %v", err)
}

func hasDiagnosticCode(findings []diagnostic.Diagnostic, code string) bool {
	for _, finding := range findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}
