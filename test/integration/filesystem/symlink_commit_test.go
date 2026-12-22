package filesystem_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
)

const (
	symlinkExternalSentinel = "EXTERNAL_SENTINEL\n"
	symlinkSecondSentinel   = "SECOND_SENTINEL\n"
	symlinkAgentsDir        = "agents"
	symlinkArchitectRel     = "agents/architect.md"
	symlinkSkillsDir        = "skills"
	symlinkRegularFileName  = "regular.txt"
	symlinkRegularRel       = "skills/regular.txt"
	symlinkLinksDir         = "links"
	symlinkOwnedLink        = "owned-link"
	symlinkBackingFile      = "backing.md"
	symlinkReceiptFile      = "receipt.json"
	symlinkLaterData        = "LATER"
)

func linkSnapshot(t *testing.T, root, rel string) change.Snapshot {
	t.Helper()
	target, err := os.Readlink(filepath.Join(root, filepath.FromSlash(rel)))
	require.NoError(t, err)
	return change.Snapshot{Exists: true, Symlink: true, LinkTarget: target}
}

func TestCommitSymlinkCreateReplaceRemoveAndExternalSentinel(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	external := filepath.Join(outside, "sentinel.txt")
	externalSecond := filepath.Join(outside, "sentinel-second.txt")
	require.NoError(t, os.WriteFile(external, []byte(symlinkExternalSentinel), 0o600))
	require.NoError(t, os.WriteFile(externalSecond, []byte(symlinkSecondSentinel), 0o600))

	plan := change.Plan{Actions: []change.Action{
		{Kind: change.Directory, Path: symlinkAgentsDir},
		change.SymlinkAction(symlinkArchitectRel, external, change.Snapshot{}),
	}}
	outcome, err := commitForTest(t, root, plan)
	require.NoError(t, err)
	assert.Empty(t, outcome.Failed)
	assert.Empty(t, outcome.Remaining)
	link := filepath.Join(root, symlinkAgentsDir, "architect.md")
	assert.Equal(t, external, symlinkTargetFS(t, link))
	assert.Equal(t, symlinkExternalSentinel, readFS(t, external))

	existingLink := linkSnapshot(t, root, symlinkArchitectRel)
	require.NoError(t, os.MkdirAll(filepath.Join(root, symlinkSkillsDir), 0o755))
	writeHarnessFile(t, root, symlinkRegularRel, "OLD_REGULAR\n")
	regular := existingSnapshot(t, root, symlinkRegularRel)
	replaceLink := change.ReplaceAction(symlinkArchitectRel, []byte("NEW_TARGET\n"), existingLink)
	replaceLink.Mode = 0o644
	outcome, err = commitForTest(t, root, change.Plan{Actions: []change.Action{
		change.SymlinkAction(symlinkRegularRel, external, regular),
		replaceLink,
	}})
	require.NoError(t, err)
	assert.Empty(t, outcome.Failed)
	assert.Equal(t, external, symlinkTargetFS(t, filepath.Join(root, symlinkSkillsDir, symlinkRegularFileName)))
	assert.Equal(t, symlinkExternalSentinel, readFS(t, external))
	assert.Equal(t, external, symlinkTargetFS(t, filepath.Join(root, symlinkSkillsDir, symlinkRegularFileName)))
	link = filepath.Join(root, symlinkAgentsDir, "architect.md")
	assert.Equal(t, os.FileMode(0o644), modeFS(t, link, false))
	assert.Equal(t, "NEW_TARGET\n", readFS(t, link))

	regularLink := linkSnapshot(t, root, symlinkRegularRel)
	require.NoError(t, os.MkdirAll(filepath.Join(root, symlinkLinksDir), 0o755))
	copyAgain := change.ReplaceAction(symlinkRegularRel, []byte("COPY_AGAIN\n"), regularLink)
	copyAgain.Mode = 0o644
	outcome, err = commitForTest(t, root, change.Plan{Actions: []change.Action{copyAgain}})
	require.NoError(t, err)
	assert.Empty(t, outcome.Failed)
	assert.Equal(t, os.FileMode(0o644), modeFS(t, filepath.Join(root, symlinkSkillsDir, symlinkRegularFileName), false))
	assert.Equal(t, "COPY_AGAIN\n", readFS(t, filepath.Join(root, symlinkSkillsDir, symlinkRegularFileName)))
	assert.Equal(t, symlinkExternalSentinel, readFS(t, external))

	require.NoError(t, os.Symlink(externalSecond, filepath.Join(root, symlinkLinksDir, "entry")))
	require.NoError(t, os.Symlink(external, filepath.Join(root, symlinkLinksDir, "removed")))
	changedLink := linkSnapshot(t, root, "links/entry")
	removedLink := linkSnapshot(t, root, "links/removed")
	outcome, err = commitForTest(t, root, change.Plan{Actions: []change.Action{
		change.SymlinkAction("links/entry", external, changedLink),
		change.RemoveAction("links/removed", removedLink),
	}})
	require.NoError(t, err)
	assert.Empty(t, outcome.Failed)
	assert.Equal(t, external, symlinkTargetFS(t, filepath.Join(root, symlinkLinksDir, "entry")))
	_, err = os.Lstat(filepath.Join(root, symlinkLinksDir, "removed"))
	assert.True(t, errors.Is(err, os.ErrNotExist))
	assert.Equal(t, symlinkExternalSentinel, readFS(t, external))
	assert.Equal(t, symlinkSecondSentinel, readFS(t, externalSecond))
	assertNoTempEntries(t, root)
}

func TestCommitRefusesChangedRawSymlinkPreimageWithoutWrites(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	first := filepath.Join(outside, "first.txt")
	second := filepath.Join(outside, "second.txt")
	require.NoError(t, os.WriteFile(first, []byte("FIRST\n"), 0o600))
	require.NoError(t, os.WriteFile(second, []byte("SECOND\n"), 0o600))
	require.NoError(t, os.Symlink(first, filepath.Join(root, symlinkOwnedLink)))
	expected := linkSnapshot(t, root, symlinkOwnedLink)
	require.NoError(t, os.Remove(filepath.Join(root, symlinkOwnedLink)))
	require.NoError(t, os.Symlink(second, filepath.Join(root, symlinkOwnedLink)))
	plan := change.Plan{Actions: []change.Action{
		change.CreateAction("earlier.txt", []byte("EARLIER")),
		change.SymlinkAction(symlinkOwnedLink, first, expected),
		change.CreateAction(multiLaterFile, []byte(symlinkLaterData)),
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err)
	assert.Empty(t, outcome.Committed)
	require.Len(t, outcome.Failed, 1)
	assert.Equal(t, change.Symlink, outcome.Failed[0].Kind)
	assert.Equal(t, symlinkOwnedLink, outcome.Failed[0].Path)
	assert.Len(t, outcome.Remaining, 2)
	assert.Equal(t, second, symlinkTargetFS(t, filepath.Join(root, symlinkOwnedLink)))
	_, err = os.Lstat(filepath.Join(root, "earlier.txt"))
	assert.True(t, errors.Is(err, os.ErrNotExist))
	_, err = os.Lstat(filepath.Join(root, multiLaterFile))
	assert.True(t, errors.Is(err, os.ErrNotExist))
	assert.Equal(t, "FIRST\n", readFS(t, first))
	assert.Equal(t, "SECOND\n", readFS(t, second))
	assertNoTempEntries(t, root)
}

func TestCommitMultiSymlinkFailureReportsSourcePrefixFailedAndRemaining(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires non-root permission denial for later-write failure")
	}
	sourceRoot := t.TempDir()
	targetRoot := t.TempDir()
	writeHarnessFile(t, sourceRoot, symlinkBackingFile, "OLD_BACKING\n")
	backingExpected := existingSnapshot(t, sourceRoot, symlinkBackingFile)
	agentsDir := filepath.Join(targetRoot, symlinkAgentsDir)
	require.NoError(t, os.Mkdir(agentsDir, 0o755))
	require.NoError(t, os.Chmod(agentsDir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(agentsDir, 0o755) })
	backingTarget := filepath.Join(sourceRoot, symlinkBackingFile)
	plan := change.MultiPlan{
		Roots: []change.RootPlan{
			{Scope: change.ScopeSource, Path: sourceRoot},
			{Scope: change.ScopeTarget, Path: targetRoot},
		},
		Actions: []change.Action{
			{Kind: change.Replace, Scope: change.ScopeSource, Path: symlinkBackingFile,
				Data: []byte("NEW_BACKING\n"), Expected: backingExpected, Mode: 0o644},
			changeWithScope(change.SymlinkAction("agents/first.md", backingTarget, change.Snapshot{}), change.ScopeTarget),
			changeWithScope(change.SymlinkAction("agents/second.md", backingTarget, change.Snapshot{}), change.ScopeTarget),
			{Kind: change.Create, Scope: change.ScopeSource, Path: symlinkReceiptFile, Data: []byte("{}\n")},
		},
	}
	outcome, err := newMutationAdapter().CommitMulti(context.Background(), plan)
	require.Error(t, err)
	require.Len(t, outcome.Committed, 1)
	assert.Equal(t, change.ScopeSource, outcome.Committed[0].Scope)
	assert.Equal(t, change.Replace, outcome.Committed[0].Kind)
	assert.Equal(t, symlinkBackingFile, outcome.Committed[0].Path)
	require.Len(t, outcome.Failed, 1)
	assert.Equal(t, change.ScopeTarget, outcome.Failed[0].Scope)
	assert.Equal(t, change.Symlink, outcome.Failed[0].Kind)
	assert.Equal(t, "agents/first.md", outcome.Failed[0].Path)
	require.Len(t, outcome.Remaining, 2)
	assert.Equal(t, "agents/second.md", outcome.Remaining[0].Path)
	assert.Equal(t, symlinkReceiptFile, outcome.Remaining[1].Path)
	assert.Equal(t, "NEW_BACKING\n", readFS(t, backingTarget))
	_, err = os.Lstat(filepath.Join(targetRoot, symlinkAgentsDir, "first.md"))
	assert.True(t, errors.Is(err, os.ErrNotExist))
	_, err = os.Lstat(filepath.Join(targetRoot, symlinkAgentsDir, "second.md"))
	assert.True(t, errors.Is(err, os.ErrNotExist))
	_, err = os.Lstat(filepath.Join(sourceRoot, symlinkReceiptFile))
	assert.True(t, errors.Is(err, os.ErrNotExist))
	entries, err := os.ReadDir(agentsDir)
	require.NoError(t, err)
	assert.Empty(t, entries)
}

func changeWithScope(action change.Action, scope change.Scope) change.Action {
	action.Scope = scope
	return action
}

func symlinkTargetFS(t *testing.T, path string) string {
	t.Helper()
	info, err := os.Lstat(path)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&os.ModeSymlink)
	target, err := os.Readlink(path)
	require.NoError(t, err)
	return target
}

func readFS(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func modeFS(t *testing.T, path string, follow bool) os.FileMode {
	t.Helper()
	var info os.FileInfo
	var err error
	if follow {
		info, err = os.Stat(path)
	} else {
		info, err = os.Lstat(path)
	}
	require.NoError(t, err)
	return info.Mode().Perm()
}

func assertNoTempEntries(t *testing.T, root string) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if strings.HasPrefix(entry.Name(), treeTempPrefix) {
			t.Fatalf("temporary entry survived commit: %s", path)
		}
		return nil
	})
	require.NoError(t, err)
}
