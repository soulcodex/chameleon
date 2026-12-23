package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func TestCommitHonorsRealDirectoryLockAndRelease(t *testing.T) {
	root := t.TempDir()
	before, err := os.Lstat(root)
	require.NoError(t, err)
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: testFileA, Data: []byte("A")},
	}}
	lockFile := acquireTestDirLock(t, root)
	outcome, commitErr := commitForTest(t, root, plan)
	require.Error(t, commitErr, "Commit() succeeded while cooperating writer held directory lock")
	blocking := errors.Is(commitErr, syscall.EWOULDBLOCK) || errors.Is(commitErr, syscall.EAGAIN)
	assert.True(t, blocking, "Commit() lock error = %v, want blocking contention error", commitErr)
	assert.Empty(t, outcome.Committed)
	assert.Empty(t, outcome.Failed)
	assert.Equal(t, []string{testCreateA}, summaryList(outcome.Remaining))
	_, err = os.Lstat(filepath.Join(root, testFileA))
	assert.True(t, errors.Is(err, os.ErrNotExist), "contended commit wrote target: %v", err)
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	assert.Empty(t, entries, "lock contention created files or dirs")
	after, err := os.Lstat(root)
	require.NoError(t, err)
	assert.Equal(t, before.Mode(), after.Mode())
	assert.True(t, before.ModTime().Equal(after.ModTime()), "lock refusal changed directory metadata")
	require.NoError(t, lockFile.Close())
	outcome, commitErr = commitForTest(t, root, plan)
	require.NoError(t, commitErr)
	assert.Equal(t, []string{testCreateA}, summaryList(outcome.Committed))
	data, err := os.ReadFile(filepath.Join(root, testFileA))
	require.NoError(t, err)
	assert.Equal(t, "A", string(data))
}
