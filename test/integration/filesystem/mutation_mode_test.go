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

const (
	testModeReg  = 0o644
	testModeExec = 0o755
	testModeBad  = 0o4755
)

func TestCommitAppliesDesiredPayloadModes(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testSameFile, testSameContent)
	require.NoError(t, os.Chmod(filepath.Join(root, testSameFile), testModeReg))
	existing := existingSnapshot(t, root, testSameFile)
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: "bin/tool.sh", Data: []byte("#!/bin/sh\n"), Mode: testModeExec},
		{Kind: change.Create, Path: "secret.txt", Data: []byte("data"), Mode: testModeReg},
		{Kind: change.Replace, Path: testSameFile, Data: []byte(testSameContent), Expected: existing, Mode: testModeExec},
	}}
	require.NoError(t, os.Mkdir(filepath.Join(root, "bin"), 0o755))
	previousMask := syscall.Umask(0o077)
	outcome, err := commitForTest(t, root, plan)
	syscall.Umask(previousMask)
	require.NoError(t, err)
	assert.Empty(t, outcome.Failed)
	assert.Empty(t, outcome.Remaining)
	assert.Equal(t, []string{"create bin/tool.sh", "create secret.txt", "replace same.txt"}, summaryList(outcome.Committed))
	for path, wantMode := range map[string]os.FileMode{
		"bin/tool.sh": testModeExec,
		"secret.txt":  testModeReg,
		testSameFile:  testModeExec,
	} {
		info, statErr := os.Lstat(filepath.Join(root, path))
		require.NoError(t, statErr)
		assert.Equal(t, wantMode, info.Mode().Perm(), "mode for %s", path)
	}
}

func TestCommitRefusesInvalidDesiredModeWithoutWrite(t *testing.T) {
	root := t.TempDir()
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: "bad.txt", Data: []byte("BAD"), Mode: testModeBad},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err)
	assert.Empty(t, outcome.Committed)
	assert.Equal(t, []string{"create bad.txt"}, summaryList(outcome.Failed))
	_, statErr := os.Lstat(filepath.Join(root, "bad.txt"))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "invalid mode still created target: %v", statErr)
}

func TestCommitReplaceDesiredModePreservesExpectedSnapshotCheck(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testSameFile, testSameContent)
	require.NoError(t, os.Chmod(filepath.Join(root, testSameFile), testModeExec))
	expected := existingSnapshot(t, root, testSameFile)
	require.NoError(t, os.Chmod(filepath.Join(root, testSameFile), testModeReg))
	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Replace, Path: testSameFile, Data: []byte(testSameContent), Expected: expected, Mode: testModeReg},
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err)
	assert.Equal(t, []string{"replace same.txt"}, summaryList(outcome.Failed))
	info, statErr := os.Lstat(filepath.Join(root, testSameFile))
	require.NoError(t, statErr)
	assert.Equal(t, os.FileMode(testModeReg), info.Mode().Perm())
}
