package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func rootPlan(file string) change.Plan {
	return change.Plan{
		RootCreate: true,
		Actions: []change.Action{
			{Kind: change.Directory, Path: change.RootPath},
			{Kind: change.Create, Path: file, Data: []byte("DATA")},
		},
	}
}

func TestCommitCreatesRootExclusivelyAndReportsFailures(t *testing.T) {
	parent := t.TempDir()
	root := filepath.Join(parent, testHarnessRoot)
	outcome, err := commitForTest(t, root, rootPlan(testFileA))
	require.NoError(t, err)
	assert.Equal(t, []string{testDirectoryRoot, testCreateA}, summaryList(outcome.Committed))
	info, err := os.Lstat(root)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	data, err := os.ReadFile(filepath.Join(root, testFileA))
	require.NoError(t, err)
	assert.Equal(t, "DATA", string(data))

	missing := filepath.Join(parent, "missing", testHarnessRoot)
	outcome, err = commitForTest(t, missing, rootPlan(testFileB))
	require.Error(t, err, "Commit() created root with missing parent")
	assert.Empty(t, outcome.Committed)
	assert.Equal(t, []string{testDirectoryRoot}, summaryList(outcome.Failed))
	assert.Equal(t, []string{"create b.txt"}, summaryList(outcome.Remaining))
	_, statErr := os.Lstat(missing)
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "missing parent path appeared: %v", statErr)

	raced := filepath.Join(parent, "raced")
	require.NoError(t, os.Mkdir(raced, 0o755))
	outcome, err = commitForTest(t, raced, rootPlan(testFileC))
	require.Error(t, err, "Commit() ignored root that appeared before exclusive creation")
	assert.Empty(t, outcome.Committed)
	assert.Equal(t, []string{testDirectoryRoot}, summaryList(outcome.Failed))
	assert.Equal(t, []string{testCreateC}, summaryList(outcome.Remaining))
	_, statErr = os.Lstat(filepath.Join(raced, testFileC))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "raced root got content: %v", statErr)
}

func TestCommitRefusesSymlinkParentForExclusiveRootWithoutOutsideCreation(t *testing.T) {
	parent := t.TempDir()
	outside := filepath.Join(parent, "outside")
	require.NoError(t, os.Mkdir(outside, 0o755))
	writeHarnessFile(t, outside, "keep.txt", "OUTSIDE_KEEP")
	linkPath := filepath.Join(parent, "linked-parent")
	require.NoError(t, os.Symlink(outside, linkPath))
	root := filepath.Join(linkPath, testHarnessRoot)
	outcome, err := commitForTest(t, root, rootPlan(testFileA))
	require.Error(t, err, "Commit() created root through symlink parent")
	assert.Empty(t, outcome.Committed)
	assert.Equal(t, []string{testDirectoryRoot}, summaryList(outcome.Failed))
	assert.Equal(t, []string{testCreateA}, summaryList(outcome.Remaining))
	entries, err := os.ReadDir(outside)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, "keep.txt", entries[0].Name())
	_, err = os.Lstat(filepath.Join(outside, testHarnessRoot))
	assert.True(t, errors.Is(err, os.ErrNotExist), "symlink parent created outside root: %v", err)
	info, err := os.Lstat(linkPath)
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
	gotTarget, err := os.Readlink(linkPath)
	require.NoError(t, err)
	assert.Equal(t, outside, gotTarget)
}

func TestCommitCreatesPlannedDirectoriesOnly(t *testing.T) {
	root := t.TempDir()
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Directory, Path: testRulesDir},
		{Kind: change.Create, Path: "rules/a.md", Data: []byte("RULE")},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.NoError(t, err)
	assert.Equal(t, []string{"directory rules", "create rules/a.md"}, summaryList(outcome.Committed))
	info, err := os.Lstat(filepath.Join(root, testRulesDir))
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	data, err := os.ReadFile(filepath.Join(root, testRulesDir, "a.md"))
	require.NoError(t, err)
	assert.Equal(t, "RULE", string(data))
}
