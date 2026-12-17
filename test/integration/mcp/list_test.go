package mcp_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestListIsReadOnlyOrderedAndSafe(t *testing.T) {
	f := newFixture(t)
	f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
		"    - id: zeta\n"+
		"      transport: stdio\n"+
		"      enabled: true\n"+
		"      command: [example-mcp, LIST_ARGV_SENTINEL]\n"+
		"      environment:\n"+
		"        SAFE: {literal: LIST_LITERAL_SENTINEL}\n"+
		"        TOKEN: {env: LIST_ENV_NAME, prefix: 'LIST_PREFIX_SENTINEL '}\n"+
		"    - id: alpha\n"+
		"      transport: streamable-http\n"+
		"      url: https://example.invalid/mcp?value=LIST_URL_SENTINEL\n"+
		"      headers:\n"+
		"        X-Trace: {literal: LIST_HEADER_SENTINEL}\n"+
		"      auth:\n"+
		"        mode: headers\n"+
		"        headers:\n"+
		"          Authorization: {env: LIST_AUTH_ENV, prefix: 'Bearer '}\n")
	before := f.tree()
	report, err := f.list("")
	if err != nil || len(report.Conflicts) != 0 || len(report.Summaries) != 2 {
		t.Fatalf("List() report=%#v err=%v", report, err)
	}
	want := []harness.MCPTransport{harness.MCPTransportStdio, harness.MCPTransportHTTP}
	for index, summary := range report.Summaries {
		wantID := harness.PortableID("zeta")
		if index == 1 {
			wantID = mcpIDAlpha
		}
		if summary.ID != wantID || summary.Transport != want[index] || summary.Enabled != (index == 0) {
			t.Fatalf("summary[%d] = %#v", index, summary)
		}
	}
	rendered := fmt.Sprintf(debugFormat, report)
	for _, marker := range []string{
		"LIST_ARGV_SENTINEL", "LIST_LITERAL_SENTINEL", "LIST_ENV_NAME",
		"LIST_PREFIX_SENTINEL", "LIST_URL_SENTINEL", "LIST_HEADER_SENTINEL", "LIST_AUTH_ENV",
	} {
		if strings.Contains(rendered, marker) {
			t.Fatalf("list report leaked configuration value %q: %s", marker, rendered)
		}
	}
	single, err := f.list(mcpIDAlpha)
	if err != nil || len(single.Conflicts) != 0 || len(single.Summaries) != 1 ||
		single.Summaries[0].ID != mcpIDAlpha || single.Summaries[0].Transport != harness.MCPTransportHTTP ||
		single.Summaries[0].Enabled {
		t.Fatalf("List(alpha) report=%#v err=%v", single, err)
	}
	missing, err := f.list(mcpIDMissing)
	if err != nil || len(missing.Conflicts) != 1 || missing.Conflicts[0].Code != "mcp.not_found" {
		t.Fatalf("List(missing) report=%#v err=%v", missing, err)
	}
	if _, err := f.list("Bad Id"); err == nil {
		t.Fatal("List() accepted invalid id")
	}
	if after := f.tree(); !reflect.DeepEqual(before, after) {
		t.Fatal("list changed harness tree")
	}
}
