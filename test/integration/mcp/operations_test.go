package mcp_test

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestOperationsTargetByIDPreservePresentationAndNoOps(t *testing.T) {
	f := newFixture(t)
	manifest := testManifestHead + "mcp:\n  servers:\n" +
		"    - id: three # first authored after reorder\n" +
		"      transport: stdio\n" +
		"      command: [example-mcp, three]\n" +
		"      # keep three comment\n" +
		"    - id: one\n" +
		"      transport: stdio\n" +
		"      command: [example-mcp, one]\n" +
		"      enabled: false\n" +
		"    - id: two\n" +
		"      transport: stdio\n" +
		"      command: [example-mcp, two]\n"
	f.write(testManifest, manifest)
	f.chmod(testManifest, 0o640)
	beforeDry := f.tree()
	report, err := f.setEnabled(mcpIDOne, true, true)
	if err != nil || report.HasConflicts() || !report.DryRun ||
		len(report.Proposed) != 1 || report.Proposed[0].Path != testManifest {
		t.Fatalf("dry-run toggle report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(beforeDry, after) {
		t.Fatal("dry-run toggle changed tree")
	}
	report, err = f.setEnabled(mcpIDOne, true, false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("enable report=%#v err=%v", report, err)
	}
	updated := f.read(testManifest)
	for _, want := range []string{
		"# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json",
		"folder: 'rules'", "router: {mode: file}",
		"first authored after reorder", "keep three comment",
		"command: [example-mcp, two]", "enabled: true",
	} {
		if !strings.Contains(updated, want) {
			t.Fatalf("enable lost presentation %q:\n%s", want, updated)
		}
	}
	assertManifestMode(t, f, 0o640)
	snapshot := f.load()
	if len(snapshot.Manifest.MCP.Servers) != 3 {
		t.Fatalf("servers = %#v", snapshot.Manifest.MCP.Servers)
	}
	wantIDs := []harness.PortableID{mcpIDThree, mcpIDOne, mcpIDTwo}
	for index, server := range snapshot.Manifest.MCP.Servers {
		if server.ID != wantIDs[index] || server.Enabled != (server.ID == mcpIDOne) {
			t.Fatalf("server[%d] = %#v, want ordered id %s", index, server, wantIDs[index])
		}
	}
	noOpBytes := f.read(testManifest)
	noOpTree := f.tree()
	for _, toggle := range []struct {
		id      string
		enabled bool
	}{
		{id: mcpIDTwo, enabled: false},
		{id: mcpIDOne, enabled: true},
	} {
		report, err = f.setEnabled(toggle.id, toggle.enabled, false)
		if err != nil || report.HasConflicts() || len(report.Proposed) != 0 || len(report.Committed) != 0 {
			t.Fatalf("no-op toggle %v report=%#v err=%v", toggle, report, err)
		}
		if f.read(testManifest) != noOpBytes {
			t.Fatalf("no-op toggle %v rewrote manifest", toggle)
		}
		if after := f.tree(); !reflect.DeepEqual(noOpTree, after) {
			t.Fatalf("no-op toggle %v changed tree", toggle)
		}
	}
	report, err = f.setEnabled(mcpIDMissing, true, false)
	if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, "mcp.not_found") {
		t.Fatalf("unknown toggle report=%#v err=%v", report, err)
	}
	if after := f.tree(); !reflect.DeepEqual(noOpTree, after) {
		t.Fatal("unknown toggle changed tree")
	}
	report, err = f.delete(mcpIDOne, false)
	if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
		t.Fatalf("delete report=%#v err=%v", report, err)
	}
	assertManifestMode(t, f, 0o640)
	snapshot = f.load()
	if len(snapshot.Manifest.MCP.Servers) != 2 ||
		snapshot.Manifest.MCP.Servers[0].ID != mcpIDThree ||
		snapshot.Manifest.MCP.Servers[1].ID != mcpIDTwo {
		t.Fatalf("servers after delete = %#v", snapshot.Manifest.MCP.Servers)
	}
	for _, want := range []string{"first authored after reorder", "keep three comment", "command: [example-mcp, two]"} {
		if !strings.Contains(f.read(testManifest), want) {
			t.Fatalf("delete lost unrelated content %q:\n%s", want, f.read(testManifest))
		}
	}
	deletedBytes := f.read(testManifest)
	deletedTree := f.tree()
	for _, id := range []string{mcpIDOne, mcpIDMissing} {
		report, err = f.delete(id, false)
		if err != nil || report.HasConflicts() || len(report.Proposed) != 0 || len(report.Committed) != 0 {
			t.Fatalf("no-op delete %q report=%#v err=%v", id, report, err)
		}
		if f.read(testManifest) != deletedBytes {
			t.Fatalf("no-op delete %q rewrote manifest", id)
		}
		if after := f.tree(); !reflect.DeepEqual(deletedTree, after) {
			t.Fatalf("no-op delete %q changed tree", id)
		}
	}
}

func assertManifestMode(t *testing.T, f *fixture, want os.FileMode) {
	t.Helper()
	info, err := os.Lstat(filepath.Join(f.root, testManifest))
	if err != nil || info.Mode().Perm() != want {
		t.Fatalf("manifest mode = %v err=%v, want %04o", info, err, want)
	}
}
