package mcp_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestServiceRefusesAffectedAliasesAndPreservesUnrelatedAliases(t *testing.T) {
	t.Run("selected enabled anchor and alias refuse", func(t *testing.T) {
		f := newFixture(t)
		f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
			"    - id: one\n"+
			"      transport: stdio\n"+
			"      command: [example-mcp]\n"+
			"      enabled: &shared_flag false\n"+
			"    - id: two\n"+
			"      transport: stdio\n"+
			"      command: [example-mcp]\n"+
			"      enabled: *shared_flag\n")
		before := f.tree()
		for _, id := range []string{mcpIDOne, mcpIDTwo} {
			report, err := f.setEnabled(id, true, false)
			if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "mcp.manifest_alias") {
				t.Fatalf("toggle %s report=%#v err=%v", id, report, err)
			}
			if after := f.tree(); !reflect.DeepEqual(before, after) {
				t.Fatalf("toggle %s alias refusal changed tree", id)
			}
		}
	})
	t.Run("referenced command anchor removal refuses", func(t *testing.T) {
		f := newFixture(t)
		f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
			"    - id: one\n"+
			"      transport: stdio\n"+
			"      command: &shared_command [example-mcp]\n"+
			"    - id: two\n"+
			"      transport: stdio\n"+
			"      command: *shared_command\n")
		before := f.tree()
		report, err := f.delete(mcpIDOne, false)
		if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "mcp.manifest_alias") {
			t.Fatalf("delete anchor report=%#v err=%v", report, err)
		}
		if after := f.tree(); !reflect.DeepEqual(before, after) {
			t.Fatal("anchor removal refusal changed tree")
		}
	})
	t.Run("unrelated safe aliases accepted by toggle add and delete", func(t *testing.T) {
		f := newFixture(t)
		f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
			"    - id: one\n"+
			"      transport: stdio\n"+
			"      command: &shared_command [example-mcp]\n"+
			"    - id: two\n"+
			"      transport: stdio\n"+
			"      command: *shared_command\n"+
			"    - id: plain\n"+
			"      transport: stdio\n"+
			"      command: [example-mcp, plain]\n")
		report, err := f.setEnabled(mcpIDTwo, true, false)
		if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
			t.Fatalf("toggle with unrelated alias report=%#v err=%v", report, err)
		}
		manifest := f.read(testManifest)
		if !strings.Contains(manifest, testSharedAnchor) || !strings.Contains(manifest, testSharedAlias) {
			t.Fatalf("toggle detached unrelated alias:\n%s", manifest)
		}
		f.write(testImportStdio, "transport: stdio\ncommand: [example-mcp, three]\n")
		report, err = f.add(mcpIDThree, testImportStdio, false)
		if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
			t.Fatalf("add with unrelated alias report=%#v err=%v", report, err)
		}
		manifest = f.read(testManifest)
		if !strings.Contains(manifest, testSharedAnchor) || !strings.Contains(manifest, testSharedAlias) {
			t.Fatalf("add detached unrelated alias:\n%s", manifest)
		}
		report, err = f.delete("plain", false)
		if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
			t.Fatalf("delete plain with unrelated alias report=%#v err=%v", report, err)
		}
		manifest = f.read(testManifest)
		if !strings.Contains(manifest, testSharedAnchor) || !strings.Contains(manifest, testSharedAlias) {
			t.Fatalf("delete detached unrelated alias:\n%s", manifest)
		}
		snapshot := f.load()
		if !snapshot.ManifestValid {
			t.Fatalf("manifest after alias-preserving edits invalid: %#v", snapshot.Findings)
		}
		wantIDs := []harness.PortableID{mcpIDOne, mcpIDTwo, mcpIDThree}
		for index, server := range snapshot.Manifest.MCP.Servers {
			if server.ID != wantIDs[index] {
				t.Fatalf("server[%d] = %#v, want %s", index, server, wantIDs[index])
			}
		}
		if !snapshot.Manifest.MCP.Servers[1].Enabled {
			t.Fatal("toggle did not enable selected server")
		}
	})
}

func TestAddImportAnchorCollisionRefusesAndInternalAliasPreserved(t *testing.T) {
	f := newFixture(t)
	f.write(testManifest, testManifestHead+"mcp:\n  servers:\n"+
		"    - id: existing\n"+
		"      transport: stdio\n"+
		"      command: &shared_command [example-mcp]\n")
	f.write(testImportInvalid, "transport: stdio\ncommand: &shared_command [import-mcp]\n")
	before := f.tree()
	report, err := f.add(mcpIDIncoming, testImportInvalid, false)
	if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "mcp.import_anchor_conflict") {
		t.Fatalf("anchor collision report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(before, after) {
		t.Fatal("import anchor collision changed tree")
	}
	f.write(testImportInvalid, "transport: stdio\n"+
		"enabled: true\n"+
		"command: [example-mcp]\n"+
		"environment:\n"+
		"  FIRST: &import_value {literal: same-safe}\n"+
		"  SECOND: *import_value\n")
	report, err = f.add(mcpIDIncoming, testImportInvalid, false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("internal alias import report=%#v err=%v", report, err)
	}
	manifest := f.read(testManifest)
	for _, want := range []string{testSharedAnchor, "&import_value", "*import_value"} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("manifest missing preserved anchor %q:\n%s", want, manifest)
		}
	}
	snapshot := f.load()
	if !snapshot.ManifestValid || len(snapshot.Manifest.MCP.Servers) != 2 {
		t.Fatalf("manifest after alias import = %#v findings=%#v", snapshot.Manifest, snapshot.Findings)
	}
	incoming := snapshot.Manifest.MCP.Servers[1]
	if incoming.ID != mcpIDIncoming || incoming.Enabled ||
		incoming.Environment["FIRST"] != (harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "same-safe"}) ||
		incoming.Environment["SECOND"] != (harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "same-safe"}) {
		t.Fatalf("typed incoming server = %#v", incoming)
	}
}
