package mcp_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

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
	if !checkReport.HasErrors() || len(checkReport.Errors) != 1 ||
		checkReport.Errors[0].Code != testEnvMissingCode ||
		checkReport.Errors[0].Path != testManifest ||
		!strings.Contains(checkReport.Errors[0].Message, "SYNTHETIC_MISSING_TOKEN") {
		t.Fatalf("check errors = %#v", checkReport.Errors)
	}
	if len(checkReport.Warnings) != 2 {
		t.Fatalf("check warnings = %#v, want disabled missing-name and plain-http warnings", checkReport.Warnings)
	}
	if !hasDiagnosticCode(checkReport.Warnings, testEnvMissingCode) ||
		!hasDiagnosticCode(checkReport.Warnings, testInsecureHTTPCode) {
		t.Fatalf("warning codes = %#v", checkReport.Warnings)
	}
	for _, warning := range checkReport.Warnings {
		if warning.Code == testInsecureHTTPCode &&
			(!strings.Contains(warning.Message, "plain-http") || strings.Contains(warning.Message, "loop-http")) {
			t.Fatalf("insecure HTTP warning = %#v", warning)
		}
	}
	rendered := fmt.Sprintf(debugFormat, checkReport)
	for _, secret := range []string{"REPAIR_LITERAL_SENTINEL", "StalePrefix "} {
		if strings.Contains(rendered, secret) {
			t.Fatalf("check report leaked MCP value %q: %s", secret, rendered)
		}
	}
	noOpTree := f.tree()
	report, err := f.setEnabled(mcpIDNeedsEnv, true, false)
	if err != nil || report.HasConflicts() || len(report.Proposed) != 0 || len(report.Committed) != 0 {
		t.Fatalf("repeat same-effective toggle report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(noOpTree, after) {
		t.Fatal("repeat same-effective toggle changed tree")
	}
	report, err = f.setEnabled("warn-env", true, false)
	if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, testEnvMissingCode) {
		t.Fatalf("enable missing ref report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(noOpTree, after) {
		t.Fatal("enable missing ref changed tree")
	}
	report, err = f.setEnabled(mcpIDNeedsEnv, false, false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("disable repair report=%#v err=%v", report, err)
	}
	checkReport = f.check()
	if checkReport.HasErrors() || len(checkReport.Warnings) != 3 {
		t.Fatalf("check after disable repair = %#v", checkReport)
	}
	report, err = f.setEnabled("literal-env", true, false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("enable literal server report=%#v err=%v", report, err)
	}
	report, err = f.delete(mcpIDNeedsEnv, false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("delete repaired server report=%#v err=%v", report, err)
	}
	checkReport = f.check()
	if checkReport.HasErrors() || len(checkReport.Warnings) != 2 {
		t.Fatalf("check after delete = %#v", checkReport)
	}
	snapshot := f.load()
	if len(snapshot.Manifest.MCP.Servers) != 4 || snapshot.Manifest.MCP.Servers[0].ID != "warn-env" {
		t.Fatalf("servers after delete = %#v", snapshot.Manifest.MCP.Servers)
	}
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
	if report := f.check(); !report.HasErrors() {
		t.Fatal("fixture check should fail before delete repair")
	}
	report, err := f.delete("enabled-target", false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("delete enabled missing-ref report=%#v err=%v", report, err)
	}
	if checkReport := f.check(); checkReport.HasErrors() {
		t.Fatalf("check after delete repair = %#v", checkReport)
	}
	snapshot := f.load()
	if len(snapshot.Manifest.MCP.Servers) != 1 || snapshot.Manifest.MCP.Servers[0].ID != "keep" {
		t.Fatalf("servers after delete repair = %#v", snapshot.Manifest.MCP.Servers)
	}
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
	if len(report.Errors) != 1 || report.Errors[0].Code != "mcp.cwd_missing" ||
		report.Errors[0].Path != testManifest {
		t.Fatalf("cwd errors = %#v", report.Errors)
	}
	if len(report.Warnings) != 1 || report.Warnings[0].Code != testInsecureHTTPCode ||
		!strings.Contains(report.Warnings[0].Message, "plain") {
		t.Fatalf("http warnings = %#v", report.Warnings)
	}
	if after := f.tree(); !reflect.DeepEqual(before, after) {
		t.Fatal("check changed harness tree")
	}
	if _, err := os.Lstat(filepath.Join(f.root, "missing-dir")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("check created cwd directory: %v", err)
	}
}

func hasDiagnosticCode(findings []diagnostic.Diagnostic, code string) bool {
	for _, finding := range findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}
