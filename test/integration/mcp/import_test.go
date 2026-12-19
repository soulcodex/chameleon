package mcp_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testTargetID      = "target"
	testImportStdio   = "imports/stdio.yaml"
	testImportHTTP    = "imports/http.yaml"
	testImportInvalid = "imports/invalid.yaml"
)

func TestAddImportPreservesIntentDisablesAndKeepsInput(t *testing.T) {
	f := newFixture(t)
	importText := "# yaml-language-server: $schema=https://example.invalid/mcp-server.schema.json\n" +
		"# import comment\n" +
		"transport: stdio\n" +
		"enabled: true\n" +
		"command: [example-mcp, --stdio]\n" +
		"cwd: .\n" +
		"environment:\n" +
		"  LOG_LEVEL: {literal: safe-level}\n" +
		"  EXAMPLE_TOKEN: {env: EXAMPLE_TOKEN, prefix: 'PrefixMarker '}\n"
	f.writeMode(testImportStdio, importText, 0o600)
	importPath := filepath.Join(f.root, filepath.FromSlash(testImportStdio))
	report, err := f.add("local", testImportStdio, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "Add() report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.Equal(t, testManifest, report.Committed[0].Path)
	assert.Equal(t, importText, f.read(testImportStdio), "add rewrote imported file bytes")
	info, err := os.Lstat(importPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm(), "import mode must be preserved")
	snapshot := f.load()
	require.True(t, snapshot.ManifestValid, "manifest after add findings=%#v", snapshot.Findings)
	require.Len(t, snapshot.Manifest.MCP.Servers, 1)
	server := snapshot.Manifest.MCP.Servers[0]
	assert.Equal(t, harness.PortableID("local"), server.ID)
	assert.Equal(t, harness.MCPTransportStdio, server.Transport)
	assert.False(t, server.Enabled)
	assert.Equal(t, []string{"example-mcp", "--stdio"}, server.Command)
	assert.Equal(t, harness.MCPWorkingDirectoryRoot, server.WorkingDirectory.Kind)
	assert.Empty(t, server.WorkingDirectory.Path)
	assert.Equal(t, harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "safe-level"}, server.Environment["LOG_LEVEL"])
	assert.Equal(t, harness.MCPValue{
		Kind: harness.MCPValueEnvironment, Env: testTokenEnvName, Prefix: "PrefixMarker ",
	}, server.Environment[testTokenEnvName])
	manifestText := f.read(testManifest)
	assert.NotContains(t, manifestText, "mcp-server.schema.json")
	assert.Contains(t, manifestText, "# import comment")
	checkReport := f.check()
	require.False(t, checkReport.HasErrors(), "check after add = %#v", checkReport)
	require.Len(t, checkReport.Warnings, 1)
	assert.Equal(t, testEnvMissingCode, checkReport.Warnings[0].Code)
	assert.Equal(t, "warning", string(checkReport.Warnings[0].Severity))
	assert.Contains(t, checkReport.Warnings[0].Message, testTokenEnvName)
	rendered := fmt.Sprintf(debugFormat, checkReport)
	for _, secret := range []string{"safe-level", "PrefixMarker "} {
		assert.NotContains(t, rendered, secret, "report leaked MCP value")
	}
}

func TestAddHTTPAuthModesStayDistinct(t *testing.T) {
	f := newFixture(t)
	files := map[string]string{
		"remote-absent": "transport: streamable-http\n" +
			"url: https://example.invalid/absent\n" +
			"headers:\n  X-Trace: {literal: trace-safe}\n",
		"remote-oauth": "transport: streamable-http\n" +
			"url: https://example.invalid/oauth\n" +
			"auth: {mode: oauth}\n",
		"remote-none": "transport: streamable-http\n" +
			"url: https://example.invalid/none\n" +
			"auth: {mode: none}\n",
		"remote-headers": "id: remote-headers\n" +
			"transport: streamable-http\n" +
			"url: https://example.invalid/headers\n" +
			"headers:\n  X-Trace: {env: TRACE_TOKEN, prefix: 'Trace '}\n" +
			"auth:\n  mode: headers\n  headers:\n    Authorization: {env: EXAMPLE_TOKEN, prefix: 'Bearer '}\n",
	}
	ids := []string{"remote-absent", "remote-oauth", "remote-none", "remote-headers"}
	for _, id := range ids {
		rel := testImportHTTP + "-" + id
		f.write(rel, files[id])
		report, err := f.add(id, rel, false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "Add(%s) report=%#v", id, report)
	}
	snapshot := f.load()
	byID := make(map[harness.PortableID]harness.MCPServer)
	for _, server := range snapshot.Manifest.MCP.Servers {
		byID[server.ID] = server
	}
	absent := byID["remote-absent"]
	assert.Equal(t, harness.MCPAuthAbsent, absent.Auth.Mode)
	assert.Equal(t, "https://example.invalid/absent", absent.URL)
	assert.Equal(t, harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "trace-safe"}, absent.Headers["X-Trace"])
	assert.Equal(t, harness.MCPAuthOAuth, byID["remote-oauth"].Auth.Mode)
	assert.Equal(t, harness.MCPAuthNone, byID["remote-none"].Auth.Mode)
	headers := byID["remote-headers"]
	assert.Equal(t, harness.MCPAuthHeaders, headers.Auth.Mode)
	assert.Equal(t, harness.MCPEnvRef{Env: testTokenEnvName, Prefix: "Bearer "}, headers.Auth.Headers["Authorization"])
	assert.Equal(t, harness.MCPValue{Kind: harness.MCPValueEnvironment, Env: "TRACE_TOKEN", Prefix: "Trace "}, headers.Headers["X-Trace"])
	assert.False(t, headers.Enabled)
}

func TestAddRefusesIDMismatchDuplicateAndOldShapes(t *testing.T) {
	f := newFixture(t)
	f.write(testImportStdio, "id: other\ntransport: stdio\ncommand: [example-mcp]\n")
	before := f.tree()
	report, err := f.add(testTargetID, testImportStdio, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "id mismatch report=%#v", report)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, "mcp.id_mismatch", report.Conflicts[0].Code)
	assert.Equal(t, before, f.tree(), "id mismatch changed tree")
	f.write(testImportStdio, "id: target\ntransport: stdio\ncommand: [example-mcp]\n")
	report, err = f.add(testTargetID, testImportStdio, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "matching id add report=%#v", report)
	assert.NotEmpty(t, report.Committed)
	beforeDuplicate := f.tree()
	report, err = f.add(testTargetID, testImportStdio, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "duplicate add report=%#v", report)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, "mcp.duplicate_id", report.Conflicts[0].Code)
	assert.Equal(t, beforeDuplicate, f.tree(), "duplicate add changed tree")
	invalidManifests := []struct {
		name     string
		manifest string
		code     string
	}{
		{
			name: "old id-keyed map",
			manifest: "api_version: chameleon.soulcodex.link/v1alpha\nmcp:\n  servers:\n" +
				"    local:\n      transport: stdio\n      command: [example-mcp]\n",
			code: "manifest.schema_invalid",
		},
		{
			name:     "missing array id",
			manifest: "api_version: chameleon.soulcodex.link/v1alpha\nmcp:\n  servers:\n    - transport: stdio\n      command: [example-mcp]\n",
			code:     "manifest.schema_invalid",
		},
		{
			name: "duplicate array ids",
			manifest: "api_version: chameleon.soulcodex.link/v1alpha\nmcp:\n  servers:\n" +
				"    - id: dup\n      transport: stdio\n      command: [example-mcp]\n" +
				"    - id: dup\n      transport: stdio\n      command: [example-mcp]\n",
			code: "mcp.duplicate_id",
		},
	}
	for _, testCase := range invalidManifests {
		t.Run(testCase.name, func(t *testing.T) {
			f.write(testManifest, testCase.manifest)
			before := f.tree()
			snapshot := f.load()
			assert.False(t, snapshot.ManifestValid, "invalid manifest accepted: %#v", snapshot.Manifest)
			require.NotEmpty(t, snapshot.Findings)
			assert.Equal(t, testCase.code, snapshot.Findings[0].Code)
			assert.Equal(t, harness.Manifest{}, snapshot.Manifest, "invalid manifest should not be exposed")
			checkReport := f.check()
			assert.True(t, checkReport.HasErrors(), "check accepted invalid MCP collection")
			listReport, err := f.list("")
			require.NoError(t, err)
			assert.NotEmpty(t, listReport.Conflicts)
			assert.Equal(t, before, f.tree(), "invalid collection diagnostics changed tree")
		})
	}
}

func TestAddCreatesMissingMCPContainerAndDryRunWritesNothing(t *testing.T) {
	f := newFixture(t)
	manifest := "api_version: chameleon.soulcodex.link/v1alpha\n"
	f.write(testManifest, manifest)
	f.write(testImportStdio, "transport: stdio\ncommand: [example-mcp]\n")
	before := f.tree()
	report, err := f.add(testTargetID, "./"+testImportStdio, true)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "dry-run add report=%#v", report)
	assert.True(t, report.DryRun)
	require.Len(t, report.Proposed, 1)
	assert.Equal(t, testManifest, report.Proposed[0].Path)
	assert.Equal(t, before, f.tree(), "dry-run add changed tree")
	report, err = f.add(testTargetID, "./"+testImportStdio, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "add report=%#v", report)
	assert.Len(t, report.Committed, 1)
	snapshot := f.load()
	require.True(t, snapshot.ManifestValid, "created MCP container findings=%#v", snapshot.Findings)
	require.Len(t, snapshot.Manifest.MCP.Servers, 1)
	assert.Equal(t, harness.PortableID(testTargetID), snapshot.Manifest.MCP.Servers[0].ID)
	assert.Equal(t, harness.MCPWorkingDirectoryOmitted, snapshot.Manifest.MCP.Servers[0].WorkingDirectory.Kind)
	assert.Empty(t, snapshot.Manifest.MCP.Servers[0].WorkingDirectory.Path)
}
