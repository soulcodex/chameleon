package mcp_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "toggle %s report=%#v", id, report)
			assert.True(t, hasConflictCode(report.Conflicts, "mcp.manifest_alias"))
			assert.Equal(t, before, f.tree(), "toggle %s alias refusal changed tree", id)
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
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "delete anchor report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, "mcp.manifest_alias"))
		assert.Equal(t, before, f.tree(), "anchor removal refusal changed tree")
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
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "toggle with unrelated alias report=%#v", report)
		assert.Len(t, report.Committed, 1)
		manifestText := f.read(testManifest)
		assert.Contains(t, manifestText, testSharedAnchor)
		assert.Contains(t, manifestText, testSharedAlias)
		f.write(testImportStdio, "transport: stdio\ncommand: [example-mcp, three]\n")
		report, err = f.add(mcpIDThree, testImportStdio, false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "add with unrelated alias report=%#v", report)
		assert.Len(t, report.Committed, 1)
		manifestText = f.read(testManifest)
		assert.Contains(t, manifestText, testSharedAnchor)
		assert.Contains(t, manifestText, testSharedAlias)
		report, err = f.delete("plain", false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "delete plain with unrelated alias report=%#v", report)
		assert.Len(t, report.Committed, 1)
		manifestText = f.read(testManifest)
		assert.Contains(t, manifestText, testSharedAnchor)
		assert.Contains(t, manifestText, testSharedAlias)
		snapshot := f.load()
		require.True(t, snapshot.ManifestValid, "manifest after alias-preserving edits invalid: %#v", snapshot.Findings)
		wantIDs := []harness.PortableID{mcpIDOne, mcpIDTwo, mcpIDThree}
		require.Len(t, snapshot.Manifest.MCP.Servers, len(wantIDs))
		for index, server := range snapshot.Manifest.MCP.Servers {
			assert.Equal(t, wantIDs[index], server.ID)
		}
		assert.True(t, snapshot.Manifest.MCP.Servers[1].Enabled, "toggle did not enable selected server")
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
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "anchor collision report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "mcp.import_anchor_conflict"))
	assert.Equal(t, before, f.tree(), "import anchor collision changed tree")
	f.write(testImportInvalid, "transport: stdio\n"+
		"enabled: true\n"+
		"command: [example-mcp]\n"+
		"environment:\n"+
		"  FIRST: &import_value {literal: same-safe}\n"+
		"  SECOND: *import_value\n")
	report, err = f.add(mcpIDIncoming, testImportInvalid, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "internal alias import report=%#v", report)
	assert.Len(t, report.Committed, 1)
	manifestText := f.read(testManifest)
	for _, want := range []string{testSharedAnchor, "&import_value", "*import_value"} {
		assert.Contains(t, manifestText, want)
	}
	snapshot := f.load()
	require.True(t, snapshot.ManifestValid)
	require.Len(t, snapshot.Manifest.MCP.Servers, 2)
	incoming := snapshot.Manifest.MCP.Servers[1]
	assert.Equal(t, harness.PortableID(mcpIDIncoming), incoming.ID)
	assert.False(t, incoming.Enabled)
	assert.Equal(t, harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "same-safe"}, incoming.Environment["FIRST"])
	assert.Equal(t, harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: "same-safe"}, incoming.Environment["SECOND"])
}
