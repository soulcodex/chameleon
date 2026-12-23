package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func TestCommitReplacesPreservingModeCreatesAndRemoves(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testKeepFile, "OLD")
	require.NoError(t, os.Chmod(filepath.Join(root, testKeepFile), 0o640))
	writeHarnessFile(t, root, testRemoveFile, "OWNED")
	keepSnapshot := existingSnapshot(t, root, testKeepFile)
	removeSnapshot := existingSnapshot(t, root, testRemoveFile)
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Replace, Path: testKeepFile, Data: []byte(testNewContent), Expected: keepSnapshot},
		{Kind: change.Create, Path: "created.txt", Data: []byte("NEW FILE")},
		{Kind: change.Remove, Path: testRemoveFile, Expected: removeSnapshot},
	}}
	previousMask := syscall.Umask(0o077)
	outcome, err := commitForTest(t, root, plan)
	syscall.Umask(previousMask)
	require.NoError(t, err)
	assert.Equal(t, []string{
		"replace keep.txt", "create created.txt", "remove remove.txt",
	}, summaryList(outcome.Committed))
	assert.Empty(t, outcome.Failed)
	assert.Empty(t, outcome.Remaining)
	keepInfo, err := os.Lstat(filepath.Join(root, testKeepFile))
	require.NoError(t, err)
	keepData, err := os.ReadFile(filepath.Join(root, testKeepFile))
	require.NoError(t, err)
	assert.Equal(t, testNewContent, string(keepData))
	assert.Equal(t, os.FileMode(0o640), keepInfo.Mode().Perm())
	createdInfo, err := os.Lstat(filepath.Join(root, "created.txt"))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o644), createdInfo.Mode().Perm(), "created mode must ignore umask")
	_, err = os.Lstat(filepath.Join(root, testRemoveFile))
	assert.True(t, errors.Is(err, os.ErrNotExist), "owned file still exists: %v", err)
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	for _, entry := range entries {
		assert.False(t, strings.HasPrefix(entry.Name(), ".chameleon-tmp-"), "scratch file left after commit: %s", entry.Name())
	}
}

func TestCommitRefusesSnapshotDriftBeforeContentWrites(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testFileB, "ORIGINAL")
	expectedB := existingSnapshot(t, root, testFileB)
	writeHarnessFile(t, root, testFileB, "DRIFTED")
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: testFileA, Data: []byte("A")},
		{Kind: change.Replace, Path: testFileB, Data: []byte("REPLACEMENT"), Expected: expectedB},
		{Kind: change.Create, Path: testFileC, Data: []byte("C")},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err, "Commit() succeeded despite drifted target")
	assert.Empty(t, outcome.Committed)
	assert.Equal(t, []string{"replace b.txt"}, summaryList(outcome.Failed))
	assert.Equal(t, []string{testCreateA, testCreateC}, summaryList(outcome.Remaining))
	_, err = os.Lstat(filepath.Join(root, testFileA))
	assert.True(t, errors.Is(err, os.ErrNotExist), "drift still wrote earlier action: %v", err)
	_, err = os.Lstat(filepath.Join(root, testFileC))
	assert.True(t, errors.Is(err, os.ErrNotExist), "drift still wrote later action: %v", err)
	data, err := os.ReadFile(filepath.Join(root, testFileB))
	require.NoError(t, err)
	assert.Equal(t, "DRIFTED", string(data))
}

func TestCommitRefusesModeOnlySnapshotDriftBeforeWrites(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testFileB, testSameContent)
	expectedB := existingSnapshot(t, root, testFileB)
	require.NoError(t, os.Chmod(filepath.Join(root, testFileB), 0o640))
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: testFileA, Data: []byte("A")},
		{Kind: change.Replace, Path: testFileB, Data: []byte("REPLACEMENT"), Expected: expectedB},
		{Kind: change.Create, Path: testFileC, Data: []byte("C")},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err, "Commit() succeeded despite mode-only drifted target")
	assert.Empty(t, outcome.Committed)
	assert.Equal(t, []string{"replace b.txt"}, summaryList(outcome.Failed))
	assert.Equal(t, []string{testCreateA, testCreateC}, summaryList(outcome.Remaining))
	_, err = os.Lstat(filepath.Join(root, testFileA))
	assert.True(t, errors.Is(err, os.ErrNotExist), "mode drift still wrote earlier action: %v", err)
	_, err = os.Lstat(filepath.Join(root, testFileC))
	assert.True(t, errors.Is(err, os.ErrNotExist), "mode drift still wrote later action: %v", err)
	data, err := os.ReadFile(filepath.Join(root, testFileB))
	require.NoError(t, err)
	assert.Equal(t, testSameContent, string(data))
	info, err := os.Lstat(filepath.Join(root, testFileB))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o640), info.Mode().Perm())
}

func TestCommitRefusesFinalSymlinkMutationTarget(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testOutsideFile, "OUTSIDE_SENTINEL")
	require.NoError(t, os.Symlink(testOutsideFile, filepath.Join(root, testLinkFile)))
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: testLinkFile, Data: []byte("OVERWRITE")},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err, "Commit() overwrote final symlink target")
	assert.Equal(t, []string{"create link.txt"}, summaryList(outcome.Failed))
	info, err := os.Lstat(filepath.Join(root, testLinkFile))
	require.NoError(t, err)
	assert.NotZero(t, info.Mode()&os.ModeSymlink)
	data, err := os.ReadFile(filepath.Join(root, testOutsideFile))
	require.NoError(t, err)
	assert.Equal(t, "OUTSIDE_SENTINEL", string(data))
}
