package mcp_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "dry-run toggle report=%#v", report)
	assert.True(t, report.DryRun)
	require.Len(t, report.Proposed, 1)
	assert.Equal(t, testManifest, report.Proposed[0].Path)
	assert.Equal(t, beforeDry, f.tree(), "dry-run toggle changed tree")
	report, err = f.setEnabled(mcpIDOne, true, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "enable report=%#v", report)
	assert.Len(t, report.Committed, 1)
	updated := f.read(testManifest)
	for _, want := range []string{
		"# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json",
		"folder: 'rules'", "router: {mode: file}",
		"first authored after reorder", "keep three comment",
		"command: [example-mcp, two]", "enabled: true",
	} {
		assert.Contains(t, updated, want)
	}
	info, err := os.Lstat(filepath.Join(f.root, testManifest))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
	snapshot := f.load()
	require.Len(t, snapshot.Manifest.MCP.Servers, 3)
	wantIDs := []harness.PortableID{mcpIDThree, mcpIDOne, mcpIDTwo}
	for index, server := range snapshot.Manifest.MCP.Servers {
		assert.Equal(t, wantIDs[index], server.ID)
		assert.Equal(t, server.ID == mcpIDOne, server.Enabled)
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
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "no-op toggle %v report=%#v", toggle, report)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Equal(t, noOpBytes, f.read(testManifest), "no-op toggle %v rewrote manifest", toggle)
		assert.Equal(t, noOpTree, f.tree(), "no-op toggle %v changed tree", toggle)
	}
	report, err = f.setEnabled(mcpIDMissing, true, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "unknown toggle report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "mcp.not_found"))
	assert.Equal(t, noOpTree, f.tree(), "unknown toggle changed tree")
	report, err = f.delete(mcpIDOne, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "delete report=%#v", report)
	assert.Len(t, report.Committed, 1)
	info, err = os.Lstat(filepath.Join(f.root, testManifest))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
	snapshot = f.load()
	require.Len(t, snapshot.Manifest.MCP.Servers, 2)
	assert.Equal(t, harness.PortableID(mcpIDThree), snapshot.Manifest.MCP.Servers[0].ID)
	assert.Equal(t, harness.PortableID(mcpIDTwo), snapshot.Manifest.MCP.Servers[1].ID)
	for _, want := range []string{"first authored after reorder", "keep three comment", "command: [example-mcp, two]"} {
		assert.Contains(t, f.read(testManifest), want)
	}
	deletedBytes := f.read(testManifest)
	deletedTree := f.tree()
	for _, id := range []string{mcpIDOne, mcpIDMissing} {
		report, err = f.delete(id, false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "no-op delete %q report=%#v", id, report)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Equal(t, deletedBytes, f.read(testManifest), "no-op delete %q rewrote manifest", id)
		assert.Equal(t, deletedTree, f.tree(), "no-op delete %q changed tree", id)
	}
}
