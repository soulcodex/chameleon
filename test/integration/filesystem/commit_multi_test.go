package filesystem_test

import (
	"context"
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
	multiSourceFile     = "source.txt"
	multiSourceNewFile  = "source-new.txt"
	multiTargetFile     = "target.txt"
	multiLaterFile      = "later.txt"
	multiConfigFile     = "opencode.jsonc"
	multiMissingDir     = "missing-b"
	multiNewTargetDir   = "new-target"
	multiSourceOld      = "SOURCE_OLD"
	multiSourceNew      = "SOURCE_NEW"
	multiTargetOld      = "TARGET_OLD"
	multiTargetNew      = "TARGET_NEW"
	multiTargetDrift    = "TARGET_DRIFT"
	multiConfigDocument = `{"instructions":[]}`
)

func TestCommitMultiRefusesTargetDriftBeforeAnyContentWrites(t *testing.T) {
	sourceRoot := t.TempDir()
	targetRoot := t.TempDir()
	writeHarnessFile(t, sourceRoot, multiSourceFile, multiSourceOld)
	writeHarnessFile(t, targetRoot, multiTargetFile, multiTargetOld)
	sourceExpected := existingSnapshot(t, sourceRoot, multiSourceFile)
	targetExpected := existingSnapshot(t, targetRoot, multiTargetFile)
	plan := change.MultiPlan{
		Roots: []change.RootPlan{
			{Scope: change.ScopeSource, Path: sourceRoot},
			{Scope: change.ScopeTarget, Path: targetRoot},
		},
		Actions: []change.Action{
			{Kind: change.Replace, Scope: change.ScopeSource, Path: multiSourceFile, Data: []byte(multiSourceNew), Expected: sourceExpected},
			{Kind: change.Replace, Scope: change.ScopeTarget, Path: multiTargetFile, Data: []byte(multiTargetNew), Expected: targetExpected},
			{Kind: change.Create, Scope: change.ScopeTarget, Path: multiLaterFile, Data: []byte("LATER")},
		},
	}
	writeHarnessFile(t, targetRoot, multiTargetFile, multiTargetDrift)
	outcome, err := newMutationAdapter().CommitMulti(context.Background(), plan)
	require.Error(t, err, "CommitMulti() accepted drifted target")
	assert.Empty(t, outcome.Committed)
	require.Len(t, outcome.Failed, 1)
	assert.Equal(t, change.ScopeTarget, outcome.Failed[0].Scope)
	assert.Equal(t, "replace target.txt", string(outcome.Failed[0].Kind)+" "+outcome.Failed[0].Path)
	require.Len(t, outcome.Remaining, 2)
	assert.Equal(t, change.ScopeSource, outcome.Remaining[0].Scope)
	assert.Equal(t, change.ScopeTarget, outcome.Remaining[1].Scope)
	data, err := os.ReadFile(filepath.Join(sourceRoot, multiSourceFile))
	require.NoError(t, err)
	assert.Equal(t, multiSourceOld, string(data), "drift refusal wrote earlier source action")
	data, err = os.ReadFile(filepath.Join(targetRoot, multiTargetFile))
	require.NoError(t, err)
	assert.Equal(t, multiTargetDrift, string(data), "drift refusal overwrote target")
	_, err = os.Lstat(filepath.Join(targetRoot, multiLaterFile))
	assert.True(t, errors.Is(err, os.ErrNotExist), "drift refusal wrote later target action: %v", err)
}

func TestCommitMultiLockFailureLeavesOnlyReportedCreationDirectories(t *testing.T) {
	sourceRoot := t.TempDir()
	parent := t.TempDir()
	targetRoot := filepath.Join(parent, multiNewTargetDir)
	writeHarnessFile(t, sourceRoot, multiSourceFile, multiSourceOld)
	plan := change.MultiPlan{
		Roots: []change.RootPlan{
			{Scope: change.ScopeSource, Path: sourceRoot},
			{Scope: change.ScopeTarget, Path: targetRoot, MissingDirectories: []string{targetRoot}},
		},
		Actions: []change.Action{
			{Kind: change.Create, Scope: change.ScopeSource, Path: multiSourceNewFile, Data: []byte(multiSourceNew)},
			{Kind: change.Create, Scope: change.ScopeTarget, Path: multiConfigFile, Data: []byte(multiConfigDocument)},
		},
	}
	lock := acquireTestDirLock(t, sourceRoot)
	defer func() { _ = lock.Close() }()
	outcome, err := newMutationAdapter().CommitMulti(context.Background(), plan)
	require.Error(t, err, "CommitMulti() ignored root lock contention")
	assert.True(t, errors.Is(err, syscall.EWOULDBLOCK) || errors.Is(err, syscall.EAGAIN), "lock error = %v", err)
	require.Len(t, outcome.Committed, 1)
	assert.Equal(t, change.ScopeTarget, outcome.Committed[0].Scope)
	assert.Equal(t, change.Directory, outcome.Committed[0].Kind)
	assert.Equal(t, targetRoot, outcome.Committed[0].Path)
	assert.Empty(t, outcome.Failed)
	assert.Len(t, outcome.Remaining, 2)
	assert.Equal(t, change.ScopeSource, outcome.Remaining[0].Scope)
	assert.Equal(t, change.ScopeTarget, outcome.Remaining[1].Scope)
	entries, readErr := os.ReadDir(targetRoot)
	require.NoError(t, readErr)
	assert.Empty(t, entries, "lock failure created hidden target prefix")
	_, statErr := os.Lstat(filepath.Join(sourceRoot, multiSourceNewFile))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "lock failure wrote source content: %v", statErr)
	data, readErr := os.ReadFile(filepath.Join(sourceRoot, multiSourceFile))
	require.NoError(t, readErr)
	assert.Equal(t, multiSourceOld, string(data))
}

func TestCommitMultiCreatesFiniteMissingChainBeforeOpeningRoot(t *testing.T) {
	sourceRoot := t.TempDir()
	base := t.TempDir()
	first := filepath.Join(base, "missing-a")
	targetRoot := filepath.Join(first, multiMissingDir, "opencode")
	plan := change.MultiPlan{
		Roots: []change.RootPlan{
			{Scope: change.ScopeSource, Path: sourceRoot},
			{Scope: change.ScopeTarget, Path: targetRoot, MissingDirectories: []string{first, filepath.Join(first, multiMissingDir), targetRoot}},
		},
		Actions: []change.Action{
			{Kind: change.Create, Scope: change.ScopeSource, Path: multiSourceFile, Data: []byte("SOURCE")},
			{Kind: change.Create, Scope: change.ScopeTarget, Path: multiConfigFile, Data: []byte(multiConfigDocument)},
		},
	}
	outcome, err := newMutationAdapter().CommitMulti(context.Background(), plan)
	require.NoError(t, err)
	assert.Len(t, outcome.Committed, 5)
	assert.Len(t, outcome.Remaining, 0)
	for _, directory := range []string{first, filepath.Join(first, multiMissingDir), targetRoot} {
		info, statErr := os.Lstat(directory)
		require.NoError(t, statErr)
		assert.Equal(t, os.FileMode(0o755), info.Mode().Perm())
	}
	assert.FileExists(t, filepath.Join(targetRoot, multiConfigFile))
	assert.FileExists(t, filepath.Join(sourceRoot, multiSourceFile))
}
