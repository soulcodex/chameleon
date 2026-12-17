package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func TestCommitReportsManifestThenLockLateWriteFailureWithoutRollback(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, "OLD_MANIFEST")
	require.NoError(t, os.Chmod(filepath.Join(root, testManifestFile), 0o640))
	lockPath := filepath.Join(root, testLockFile)
	require.NoError(t, os.Mkdir(lockPath, 0o755))
	manifestExpected := existingSnapshot(t, root, testManifestFile)
	plan := change.Plan{Actions: []change.Action{
		{
			Kind:     change.Replace,
			Path:     testManifestFile,
			Data:     []byte("NEW_MANIFEST"),
			Expected: manifestExpected,
		},
		{
			Kind:     change.Replace,
			Path:     testLockFile,
			Data:     []byte("NEW_LOCK"),
			Expected: change.Snapshot{Exists: true},
		},
		{
			Kind: change.Create,
			Path: "tail.txt",
			Data: []byte("TAIL"),
		},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err, "Commit() succeeded despite lock replacement failure")
	assert.Equal(t, []string{"replace " + testManifestFile}, summaryList(outcome.Committed))
	assert.Equal(t, []string{"replace " + testLockFile}, summaryList(outcome.Failed))
	assert.Equal(t, []string{"create tail.txt"}, summaryList(outcome.Remaining))
	manifestData, readErr := os.ReadFile(filepath.Join(root, testManifestFile))
	require.NoError(t, readErr)
	assert.Equal(t, "NEW_MANIFEST", string(manifestData), "committed manifest action was rolled back")
	lockInfo, statErr := os.Lstat(lockPath)
	require.NoError(t, statErr)
	assert.True(t, lockInfo.IsDir(), "failed lock target was altered")
	_, tailErr := os.Lstat(filepath.Join(root, "tail.txt"))
	assert.True(t, errors.Is(tailErr, os.ErrNotExist), "remaining action ran after failure: %v", tailErr)
	entries, readDirErr := os.ReadDir(root)
	require.NoError(t, readDirErr)
	for _, entry := range entries {
		assert.False(t, strings.HasPrefix(entry.Name(), ".chameleon-tmp-"), "scratch file left after failure: %s", entry.Name())
	}
}
