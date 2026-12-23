package skill_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const scopeFixtureManifest = `# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json
# keep manifest comment
api_version: chameleon.soulcodex.link/v1alpha
markdown:
  max_lines: 300
router: {mode: file}
locations:
  rules:
    folder: 'rules'
    entries: []
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
    profiles:
      default: {scopes: [shared]}
    entries: []
  adapters:
    folder: adapters
    entries: []
  state:
    folder: .chameleon
mcp:
  servers:
    - id: local
      transport: stdio
      command: [example-mcp]
`

func TestGenericScopesAddListAndDeleteWithoutDirectoryEffects(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, scopeFixtureManifest, testManifestMode)
	manifestBefore := f.read(testManifestFile)

	beforeDry := f.tree()
	report, err := f.addScope(testUniqueScope, testCustomRootPath, true)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "dry-run add scope report=%#v", report)
	assert.True(t, report.DryRun)
	require.Len(t, report.Proposed, 1)
	assert.Equal(t, testManifestFile, report.Proposed[0].Path)
	assert.Equal(t, beforeDry, f.tree(), "dry-run scope add changed tree")

	report, err = f.addScope(testUniqueScope, testCustomRootPath, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "add scope report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.Equal(t, "replace", string(report.Committed[0].Kind))
	manifest := f.read(testManifestFile)
	for _, want := range []string{
		"# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json",
		"# keep manifest comment",
		"shared: {path: shared}",
		"custom:",
		"path: custom-root",
		"router: {mode: file}",
		"command: [example-mcp]",
	} {
		assert.Contains(t, manifest, want)
	}
	info, err := os.Lstat(filepath.Join(f.root, testManifestFile))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(testManifestMode), info.Mode().Perm())
	_, err = os.Lstat(filepath.Join(f.root, fixtureSkillsFolder, testCustomRootPath))
	assert.True(t, errors.Is(err, os.ErrNotExist), "scope add created a directory: %v", err)

	for _, item := range []struct {
		id   string
		path string
	}{
		{id: remoteWorkScope, path: "work-root"},
		{id: "personal", path: "personal-root"},
	} {
		report, err = f.addScope(item.id, item.path, false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "add %s scope report=%#v", item.id, report)
	}
	list, err := f.listScopes()
	require.NoError(t, err)
	assert.Empty(t, list.Conflicts)
	ids := make([]string, 0, len(list.Scopes))
	for _, summary := range list.Scopes {
		ids = append(ids, string(summary.ID))
		assert.NotEmpty(t, summary.Path)
	}
	assert.Equal(t, []string{testUniqueScope, "personal", testSharedScope, remoteWorkScope}, ids)
	assert.Equal(t, manifestBefore != f.read(testManifestFile), true)

	beforeConflict := f.tree()
	report, err = f.addScope(testSharedScope, "other-root", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "duplicate scope report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.scope_exists"))
	assert.Equal(t, beforeConflict, f.tree(), "duplicate scope changed tree")

	report, err = f.addScope("nested", "custom-root/nested", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "overlapping scope report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "location.scope_collision"))
	assert.Equal(t, beforeConflict, f.tree(), "overlapping scope changed tree")

	_, err = f.addScope("Bad", "valid-root", false)
	assert.Error(t, err, "invalid scope id accepted")
	_, err = f.addScope("valid-id", "../escape", false)
	assert.Error(t, err, "escaping scope path accepted")
	assert.Equal(t, beforeConflict, f.tree(), "invalid scope invocation changed tree")

	workFile := "skills/work-root/keep.txt"
	f.write(workFile, "KEEP_WORK_PAYLOAD")
	beforeDelete := f.tree()
	report, err = f.deleteScope(remoteWorkScope, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "delete unreferenced scope report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.Equal(t, "KEEP_WORK_PAYLOAD", f.read(workFile), "scope delete removed payload file")
	assert.NotContains(t, f.read(testManifestFile), "work-root")
	workDirBefore := beforeDelete[workFile]
	assert.Equal(t, workDirBefore, f.tree()[workFile])

	afterDelete := f.tree()
	report, err = f.deleteScope(remoteWorkScope, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "delete missing scope report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.scope_missing"))
	assert.Equal(t, afterDelete, f.tree(), "missing scope delete changed tree")

	report, err = f.deleteScope(testSharedScope, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "delete referenced scope report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.scope_referenced"))
	assert.Equal(t, afterDelete, f.tree(), "referenced scope delete changed tree")

	joined := strings.Join(ids, ",")
	assert.Contains(t, joined, testSharedScope)
}
