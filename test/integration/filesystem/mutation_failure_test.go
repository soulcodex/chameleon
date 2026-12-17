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

func TestCommitStopsOnLaterWriteFailureWithPartialReport(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires non-root permission denial for later-write failure")
	}
	root := t.TempDir()
	writeHarnessFile(t, root, testFirstFile, "OLD")
	require.NoError(t, os.Chmod(filepath.Join(root, testFirstFile), 0o640))
	lockedDir := filepath.Join(root, "locked")
	require.NoError(t, os.Mkdir(lockedDir, 0o755))
	require.NoError(t, os.Chmod(lockedDir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(lockedDir, 0o755) })
	expectedFirst := existingSnapshot(t, root, testFirstFile)
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Replace, Path: testFirstFile, Data: []byte("NEW"), Expected: expectedFirst},
		{Kind: change.Create, Path: "locked/fail.txt", Data: []byte("FAIL")},
		{Kind: change.Create, Path: "last.txt", Data: []byte("LAST")},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err, "Commit() succeeded despite later write failure")
	assert.Equal(t, []string{"replace first.txt"}, summaryList(outcome.Committed))
	assert.Equal(t, []string{"create locked/fail.txt"}, summaryList(outcome.Failed))
	assert.Equal(t, []string{"create last.txt"}, summaryList(outcome.Remaining))
	firstData, err := os.ReadFile(filepath.Join(root, testFirstFile))
	require.NoError(t, err)
	firstInfo, err := os.Lstat(filepath.Join(root, testFirstFile))
	require.NoError(t, err)
	assert.Equal(t, "NEW", string(firstData))
	assert.Equal(t, os.FileMode(0o640), firstInfo.Mode().Perm())
	_, err = os.Lstat(filepath.Join(root, "locked", "fail.txt"))
	assert.True(t, errors.Is(err, os.ErrNotExist), "failed action created target: %v", err)
	_, err = os.Lstat(filepath.Join(root, "last.txt"))
	assert.True(t, errors.Is(err, os.ErrNotExist), "remaining action ran after failure: %v", err)
	entries, err := os.ReadDir(lockedDir)
	require.NoError(t, err)
	assert.Empty(t, entries, "failed action left scratch or files")
}
