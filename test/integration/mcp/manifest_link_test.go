package mcp_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	manifestNotRegularCode = "mcp.manifest_not_regular"
	manifestEscapeCode     = "path.escape"
	manifestLinkSentinel   = "manifest-link-sentinel.txt"
	manifestLinkTarget     = "real-manifest.yaml"
	manifestOutsideTarget  = "outside-manifest.yaml"
	manifestLinkID         = "linked"
)

func TestContainedManifestLinkListsButMutationRefuses(t *testing.T) {
	f := newFixture(t)
	manifestText := testManifestHead + "mcp:\n  servers:\n    - id: " + manifestLinkID + "\n      transport: streamable-http\n      url: https://example.invalid/linked\n"
	f.writeMode(manifestLinkTarget, manifestText, 0o640)
	require.NoError(t, os.Remove(filepath.Join(f.root, testManifest)))
	require.NoError(t, os.Symlink(manifestLinkTarget, filepath.Join(f.root, testManifest)))
	f.writeMode(manifestLinkSentinel, "MANIFEST_LINK_SENTINEL\n", 0o600)
	before := f.tree()

	report, err := f.list("")
	require.NoError(t, err)
	assert.Empty(t, report.Conflicts)
	require.Len(t, report.Summaries, 1)
	assert.Equal(t, harness.PortableID(manifestLinkID), report.Summaries[0].ID)
	assert.Equal(t, before, f.tree(), "contained manifest link list changed tree")
	assert.Equal(t, manifestText, f.read(manifestLinkTarget))
	targetInfo, err := os.Lstat(filepath.Join(f.root, manifestLinkTarget))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), targetInfo.Mode().Perm(), "contained manifest target mode changed")

	mutation, err := f.setEnabled(manifestLinkID, true, false)
	require.NoError(t, err)
	require.True(t, mutation.HasConflicts(), "mutation on linked manifest report=%#v", mutation)
	matched := false
	for _, finding := range mutation.Conflicts {
		if finding.Code == manifestNotRegularCode {
			matched = true
			assert.Equal(t, testManifest, finding.Path, "manifest link finding=%#v", finding)
		}
	}
	assert.True(t, matched, "conflicts=%#v", mutation.Conflicts)
	assert.Empty(t, mutation.Proposed)
	assert.Empty(t, mutation.Committed)
	assert.Equal(t, before, f.tree(), "mutation on contained manifest link changed tree")
}

func TestEscapingManifestLinkRefusesConfinedRead(t *testing.T) {
	f := newFixture(t)
	outsidePath := filepath.Join(f.base, manifestOutsideTarget)
	outsideText := testManifestHead + "mcp:\n  servers:\n    - id: outside\n      transport: streamable-http\n      url: https://example.invalid/outside\n"
	require.NoError(t, os.WriteFile(outsidePath, []byte(outsideText), 0o600))
	f.writeMode(manifestLinkSentinel, "MANIFEST_LINK_SENTINEL\n", 0o600)
	require.NoError(t, os.Remove(filepath.Join(f.root, testManifest)))
	require.NoError(t, os.Symlink("../"+manifestOutsideTarget, filepath.Join(f.root, testManifest)))
	before := f.tree()

	report, err := f.list("")
	require.NoError(t, err)
	assert.Empty(t, report.Summaries)
	require.Len(t, report.Conflicts, 1)
	assert.Equal(t, manifestEscapeCode, report.Conflicts[0].Code)
	assert.Equal(t, testManifest, report.Conflicts[0].Path)
	assert.Equal(t, before, f.tree(), "escaping manifest link refusal changed tree")
	outsideData, err := os.ReadFile(outsidePath)
	require.NoError(t, err)
	assert.Equal(t, outsideText, string(outsideData))
	outsideInfo, err := os.Lstat(outsidePath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), outsideInfo.Mode().Perm(), "outside manifest target mode changed")
	linkTarget, err := os.Readlink(filepath.Join(f.root, testManifest))
	require.NoError(t, err)
	assert.Equal(t, "../"+manifestOutsideTarget, linkTarget)
}
