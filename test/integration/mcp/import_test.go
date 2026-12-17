package mcp_test

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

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
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 ||
		report.Committed[0].Path != testManifest {
		t.Fatalf("Add() report=%#v err=%v", report, err)
	}
	if f.read(testImportStdio) != importText {
		t.Fatal("add rewrote imported file bytes")
	}
	info, err := os.Lstat(importPath)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("import mode = %v err=%v, want preserved 0600", info, err)
	}
	snapshot := f.load()
	if !snapshot.ManifestValid || len(snapshot.Manifest.MCP.Servers) != 1 {
		t.Fatalf("manifest after add = %#v findings=%#v", snapshot.Manifest, snapshot.Findings)
	}
	server := snapshot.Manifest.MCP.Servers[0]
	if server.ID != "local" || server.Transport != harness.MCPTransportStdio || server.Enabled ||
		!reflect.DeepEqual(server.Command, []string{"example-mcp", "--stdio"}) ||
		!server.WorkingDirectory.Set || !server.WorkingDirectory.Root {
		t.Fatalf("typed stdio server = %#v", server)
	}
	if server.Environment["LOG_LEVEL"] != (harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "safe-level"}) ||
		server.Environment[testTokenEnvName] != (harness.MCPValue{
			Kind: harness.MCPValueEnvironment, Env: testTokenEnvName, Prefix: "PrefixMarker ",
		}) {
		t.Fatalf("typed environment = %#v", server.Environment)
	}
	manifest := f.read(testManifest)
	if strings.Contains(manifest, "mcp-server.schema.json") || !strings.Contains(manifest, "# import comment") {
		t.Fatalf("manifest schema hint or comment handling wrong:\n%s", manifest)
	}
	checkReport := f.check()
	if checkReport.HasErrors() || len(checkReport.Warnings) != 1 ||
		checkReport.Warnings[0].Code != testEnvMissingCode ||
		checkReport.Warnings[0].Severity != "warning" ||
		!strings.Contains(checkReport.Warnings[0].Message, testTokenEnvName) {
		t.Fatalf("check after add = %#v", checkReport)
	}
	rendered := fmt.Sprintf(debugFormat, checkReport)
	for _, secret := range []string{"safe-level", "PrefixMarker "} {
		if strings.Contains(rendered, secret) {
			t.Fatalf("report leaked MCP value %q: %s", secret, rendered)
		}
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
		if err != nil || report.HasConflicts() {
			t.Fatalf("Add(%s) report=%#v err=%v", id, report, err)
		}
	}
	snapshot := f.load()
	byID := make(map[harness.PortableID]harness.MCPServer)
	for _, server := range snapshot.Manifest.MCP.Servers {
		byID[server.ID] = server
	}
	if byID["remote-absent"].Auth.Mode != harness.MCPAuthAbsent ||
		byID["remote-absent"].URL != "https://example.invalid/absent" ||
		byID["remote-absent"].Headers["X-Trace"] != (harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "trace-safe"}) {
		t.Fatalf("absent auth server = %#v", byID["remote-absent"])
	}
	if byID["remote-oauth"].Auth.Mode != harness.MCPAuthOAuth ||
		byID["remote-none"].Auth.Mode != harness.MCPAuthNone {
		t.Fatalf("oauth/none servers = %#v / %#v", byID["remote-oauth"], byID["remote-none"])
	}
	headers := byID["remote-headers"]
	if headers.Auth.Mode != harness.MCPAuthHeaders ||
		headers.Auth.Headers["Authorization"] != (harness.MCPEnvRef{Env: testTokenEnvName, Prefix: "Bearer "}) ||
		headers.Headers["X-Trace"] != (harness.MCPValue{Kind: harness.MCPValueEnvironment, Env: "TRACE_TOKEN", Prefix: "Trace "}) ||
		headers.Enabled {
		t.Fatalf("headers auth server = %#v", headers)
	}
}

func TestAddRefusesIDMismatchDuplicateAndOldShapes(t *testing.T) {
	f := newFixture(t)
	f.write(testImportStdio, "id: other\ntransport: stdio\ncommand: [example-mcp]\n")
	before := f.tree()
	report, err := f.add(testTargetID, testImportStdio, false)
	if err != nil || !report.HasConflicts() || report.Conflicts[0].Code != "mcp.id_mismatch" {
		t.Fatalf("id mismatch report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(before, after) {
		t.Fatal("id mismatch changed tree")
	}
	f.write(testImportStdio, "id: target\ntransport: stdio\ncommand: [example-mcp]\n")
	report, err = f.add(testTargetID, testImportStdio, false)
	if err != nil || report.HasConflicts() || len(report.Committed) == 0 {
		t.Fatalf("matching id add report=%#v err=%v", report, err)
	}
	beforeDuplicate := f.tree()
	report, err = f.add(testTargetID, testImportStdio, false)
	if err != nil || !report.HasConflicts() || report.Conflicts[0].Code != "mcp.duplicate_id" {
		t.Fatalf("duplicate add report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(beforeDuplicate, after) {
		t.Fatal("duplicate add changed tree")
	}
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
			if snapshot.ManifestValid || len(snapshot.Findings) == 0 {
				t.Fatalf("invalid manifest accepted: %#v findings=%#v", snapshot.Manifest, snapshot.Findings)
			}
			if snapshot.Findings[0].Code != testCase.code {
				t.Fatalf("findings = %#v, want %s", snapshot.Findings, testCase.code)
			}
			checkReport := f.check()
			if !checkReport.HasErrors() {
				t.Fatal("check accepted invalid MCP collection")
			}
			listReport, err := f.list("")
			if err != nil || len(listReport.Conflicts) == 0 {
				t.Fatalf("list report=%#v err=%v, want conflicts", listReport, err)
			}
			if after := f.tree(); !reflect.DeepEqual(before, after) {
				t.Fatal("invalid collection diagnostics changed tree")
			}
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
	if err != nil || report.HasConflicts() || !report.DryRun ||
		len(report.Proposed) != 1 || report.Proposed[0].Path != testManifest {
		t.Fatalf("dry-run add report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(before, after) {
		t.Fatal("dry-run add changed tree")
	}
	report, err = f.add(testTargetID, "./"+testImportStdio, false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("add report=%#v err=%v", report, err)
	}
	snapshot := f.load()
	if !snapshot.ManifestValid || len(snapshot.Manifest.MCP.Servers) != 1 ||
		snapshot.Manifest.MCP.Servers[0].ID != testTargetID {
		t.Fatalf("created MCP container snapshot = %#v findings=%#v", snapshot.Manifest, snapshot.Findings)
	}
}
