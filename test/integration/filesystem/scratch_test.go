package filesystem_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
)

const (
	scratchPattern         = "chameleon-skills-*"
	scratchSentinel        = "SCRATCH_SENTINEL_DATA"
	scratchPrivateDirMode  = os.FileMode(0o700)
	scratchPrivateFileMode = os.FileMode(0o600)
	scratchInsideMessage   = "acquisition scratch must be outside the selected harness root"
	scratchHarnessKeepFile = "keep.txt"
	scratchWriterLimit     = 4
	scratchWriterContent   = "abcd"
	scratchWriterOverflow  = "overflow"
)

func TestScratchOutsideRootModesLimitsAndCleanup(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	resolvedOutside, err := filepath.EvalSymlinks(outside)
	require.NoError(t, err)
	t.Setenv("TMPDIR", outside)
	sentinelPath := filepath.Join(resolvedOutside, scratchHarnessKeepFile)
	require.NoError(t, os.WriteFile(sentinelPath, []byte(scratchSentinel), scratchPrivateFileMode))

	scratch, err := filesystem.NewMutator("", nil).CreateScratch(context.Background(), root)
	require.NoError(t, err)
	t.Cleanup(func() { _ = scratch.Cleanup() })
	matches, err := filepath.Glob(filepath.Join(resolvedOutside, scratchPattern))
	require.NoError(t, err)
	require.Len(t, matches, 1)
	scratchPath := matches[0]
	info, err := os.Lstat(scratchPath)
	require.NoError(t, err)
	assert.True(t, info.IsDir())
	assert.Equal(t, scratchPrivateDirMode, info.Mode().Perm())

	_, _, err = scratch.CreateWriter(-1)
	require.Error(t, err)
	entries, err := os.ReadDir(scratchPath)
	require.NoError(t, err)
	assert.Empty(t, entries)

	name, writer, err := scratch.CreateWriter(scratchWriterLimit)
	require.NoError(t, err)
	require.NotEmpty(t, name)
	filePath := filepath.Join(scratchPath, name)
	fileInfo, err := os.Lstat(filePath)
	require.NoError(t, err)
	assert.Equal(t, scratchPrivateFileMode, fileInfo.Mode().Perm())
	written, err := writer.Write([]byte(scratchWriterContent))
	require.NoError(t, err)
	assert.Equal(t, len(scratchWriterContent), written)
	written, err = writer.Write([]byte(scratchWriterOverflow))
	require.Error(t, err)
	assert.Zero(t, written)
	require.NoError(t, writer.Close())
	data, err := os.ReadFile(filePath)
	require.NoError(t, err)
	assert.Equal(t, []byte(scratchWriterContent), data)

	require.NoError(t, scratch.Cleanup())
	_, err = os.Lstat(scratchPath)
	assert.ErrorIs(t, err, os.ErrNotExist)
	data, err = os.ReadFile(sentinelPath)
	require.NoError(t, err)
	assert.Equal(t, []byte(scratchSentinel), data)
}

func TestScratchInsideHarnessRootRefusedBeforeWrites(t *testing.T) {
	root := t.TempDir()
	inside := filepath.Join(root, "tmp")
	require.NoError(t, os.Mkdir(inside, scratchPrivateDirMode))
	keepPath := filepath.Join(root, scratchHarnessKeepFile)
	require.NoError(t, os.WriteFile(keepPath, []byte(scratchSentinel), scratchPrivateFileMode))
	t.Setenv("TMPDIR", inside)

	_, err := filesystem.NewMutator("", nil).CreateScratch(context.Background(), root)
	require.Error(t, err)
	assert.Contains(t, err.Error(), scratchInsideMessage)
	entries, err := os.ReadDir(inside)
	require.NoError(t, err)
	assert.Empty(t, entries)
	rootEntries, err := os.ReadDir(root)
	require.NoError(t, err)
	for _, entry := range rootEntries {
		assert.False(t, strings.HasPrefix(entry.Name(), "chameleon-skills-"))
	}
	data, err := os.ReadFile(keepPath)
	require.NoError(t, err)
	assert.Equal(t, []byte(scratchSentinel), data)
}
