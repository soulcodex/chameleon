package filesystem_test

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
)

const (
	treeSourceRoot       = "old/tree"
	treeTargetRoot       = "new/tree"
	treeSubDir           = "sub"
	treeNewDir           = "new"
	treeFailFile         = "fail.txt"
	treeBadFile          = "bad.txt"
	treeBinDir           = "bin"
	treeTailFile         = "tail.txt"
	treeTailContent      = "TAIL"
	treeTempPrefix       = ".chameleon-tmp-"
	treeRemainingFailure = "remaining action ran after failure: %v"
	treeFileMode         = 0o640
	treeExecMode         = 0o751
	treeRootMode         = 0o750
	treeNestedMode       = 0o700
	treeDefaultDir       = 0o755
	treePrivateDir       = 0o700
	treeInvalidDirOp     = 0o750
)

func TestCommitRenamesTreePreservingModesBytesAndLinks(t *testing.T) {
	root := t.TempDir()
	createMoveFixture(t, root, treeSourceRoot)
	expected := captureTreeSnapshot(t, root, treeSourceRoot)
	plan := change.Plan{Actions: []change.Action{
		change.DirectoryActionWithMode(treeNewDir, change.DirectoryModePrivate),
		change.RenameAction(treeSourceRoot, treeTargetRoot, expected),
		change.CreateAction(treeTailFile, []byte(treeTailContent)),
	}}
	outcome, err := commitForTest(t, root, plan)
	require.NoError(t, err)
	assert.Equal(t, []string{"directory new", "rename " + treeSourceRoot, "create tail.txt"}, summaryList(outcome.Committed))
	assert.Empty(t, outcome.Failed)
	assert.Empty(t, outcome.Remaining)
	assert.Equal(t, expected, captureTreeSnapshot(t, root, treeTargetRoot))
	_, statErr := os.Lstat(filepath.Join(root, treeSourceRoot))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "old source tree remains: %v", statErr)
	assert.Equal(t, os.FileMode(treePrivateDir), modeForTest(t, root, treeNewDir))
	assert.Equal(t, os.FileMode(treeRootMode), modeForTest(t, root, treeTargetRoot))
	assert.Equal(t, os.FileMode(treeNestedMode), modeForTest(t, root, treeTargetRoot+"/sub"))
	assert.Equal(t, os.FileMode(treeFileMode), modeForTest(t, root, treeTargetRoot+"/file.txt"))
	assert.Equal(t, os.FileMode(treeExecMode), modeForTest(t, root, treeTargetRoot+"/bin/tool.sh"))
	target, err := os.Readlink(filepath.Join(root, treeTargetRoot, treeSubDir, testLinkFile))
	require.NoError(t, err)
	assert.Equal(t, "../file.txt", target)
	assert.Equal(t, treeTailContent, readStringForTest(t, filepath.Join(root, treeTailFile)))
}

func TestCommitRenameRefusesDriftedTreeAndOccupiedTargetBeforeWrites(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, root string)
		target bool
	}{
		{name: "bytes", mutate: func(t *testing.T, root string) {
			writeHarnessFile(t, root, treeSourceRoot+"/file.txt", "CHANGED")
		}},
		{name: "file mode", mutate: func(t *testing.T, root string) {
			require.NoError(t, os.Chmod(filepath.Join(root, treeSourceRoot, "file.txt"), 0o600))
		}},
		{name: "directory mode", mutate: func(t *testing.T, root string) {
			require.NoError(t, os.Chmod(filepath.Join(root, treeSourceRoot, treeSubDir), 0o755))
		}},
		{name: "link target", mutate: func(t *testing.T, root string) {
			link := filepath.Join(root, treeSourceRoot, treeSubDir, testLinkFile)
			require.NoError(t, os.Remove(link))
			require.NoError(t, os.Symlink("other.txt", link))
		}},
		{name: "extra entry", mutate: func(t *testing.T, root string) {
			writeHarnessFile(t, root, treeSourceRoot+"/extra.txt", "EXTRA")
		}},
		{name: "occupied empty target", mutate: func(*testing.T, string) {}, target: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			createMoveFixture(t, root, treeSourceRoot)
			expected := captureTreeSnapshot(t, root, treeSourceRoot)
			testCase.mutate(t, root)
			if testCase.target {
				require.NoError(t, os.MkdirAll(filepath.Join(root, treeTargetRoot), 0o755))
			}
			plan := change.Plan{Actions: []change.Action{
				change.RenameAction(treeSourceRoot, treeTargetRoot, expected),
				change.CreateAction("later.txt", []byte("LATER")),
			}}
			outcome, err := commitForTest(t, root, plan)
			require.Error(t, err)
			assert.Empty(t, outcome.Committed)
			assert.Equal(t, []string{"rename " + treeSourceRoot}, summaryList(outcome.Failed))
			assert.Equal(t, []string{"create later.txt"}, summaryList(outcome.Remaining))
			_, statErr := os.Lstat(filepath.Join(root, "later.txt"))
			assert.True(t, errors.Is(statErr, os.ErrNotExist), "later action wrote after refusal: %v", statErr)
			if testCase.target {
				entries, readErr := os.ReadDir(filepath.Join(root, treeTargetRoot))
				require.NoError(t, readErr)
				assert.Empty(t, entries, "occupied empty target changed")
			} else {
				_, statErr = os.Lstat(filepath.Join(root, treeTargetRoot))
				assert.True(t, errors.Is(statErr, os.ErrNotExist), "refused rename created target: %v", statErr)
			}
			_, statErr = os.Lstat(filepath.Join(root, treeSourceRoot))
			assert.NoError(t, statErr, "refused rename removed source")
		})
	}
}

func TestCommitRenameLateFailureReportsCommittedPrefixWithoutRollback(t *testing.T) {
	root := t.TempDir()
	createMoveFixture(t, root, treeSourceRoot)
	expected := captureTreeSnapshot(t, root, treeSourceRoot)
	require.NoError(t, os.Mkdir(filepath.Join(root, treeNewDir), 0o755))
	failPath := filepath.Join(root, treeFailFile)
	require.NoError(t, os.Mkdir(failPath, 0o755))
	plan := change.Plan{Actions: []change.Action{
		change.RenameAction(treeSourceRoot, treeTargetRoot, expected),
		change.ReplaceAction(treeFailFile, []byte("FAIL"), change.Snapshot{Exists: true}),
		change.CreateAction("remaining.txt", []byte("REMAIN")),
	}}
	outcome, err := commitForTest(t, root, plan)
	require.Error(t, err)
	assert.Equal(t, []string{"rename " + treeSourceRoot}, summaryList(outcome.Committed))
	assert.Equal(t, []string{"replace fail.txt"}, summaryList(outcome.Failed))
	assert.Equal(t, []string{"create remaining.txt"}, summaryList(outcome.Remaining))
	assert.Equal(t, expected, captureTreeSnapshot(t, root, treeTargetRoot))
	_, statErr := os.Lstat(filepath.Join(root, treeSourceRoot))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "source returned after partial failure: %v", statErr)
	_, statErr = os.Lstat(filepath.Join(root, "remaining.txt"))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), treeRemainingFailure, statErr)
	info, statErr := os.Lstat(failPath)
	require.NoError(t, statErr)
	assert.True(t, info.IsDir(), "failed replacement altered directory target")
	entries, readErr := os.ReadDir(root)
	require.NoError(t, readErr)
	for _, entry := range entries {
		assert.False(t, strings.HasPrefix(entry.Name(), treeTempPrefix), "temp file left after failure: %s", entry.Name())
	}
}

func TestCommitDirectoryModesAndRegularModePolicy(t *testing.T) {
	root := t.TempDir()
	plan := change.Plan{Actions: []change.Action{
		change.DirectoryAction("default-dir"),
		change.DirectoryActionWithMode("private-dir", change.DirectoryModePrivate),
		change.CreateAction("default-dir/file.txt", []byte("DEFAULT")),
		change.CreateAction("private-dir/file.txt", []byte("PRIVATE")),
	}}
	outcome, err := commitForTest(t, root, plan)
	require.NoError(t, err)
	assert.Empty(t, outcome.Failed)
	assert.Equal(t, os.FileMode(treeDefaultDir), modeForTest(t, root, "default-dir"))
	assert.Equal(t, os.FileMode(treePrivateDir), modeForTest(t, root, "private-dir"))
	assert.Equal(t, os.FileMode(0o644), modeForTest(t, root, "private-dir/file.txt"))

	invalidRoot := t.TempDir()
	invalid := change.Plan{Actions: []change.Action{
		change.DirectoryActionWithMode("bad-dir", treeInvalidDirOp),
		change.CreateAction("after.txt", []byte("AFTER")),
	}}
	outcome, err = commitForTest(t, invalidRoot, invalid)
	require.Error(t, err)
	assert.Empty(t, outcome.Committed)
	assert.Equal(t, []string{"directory bad-dir"}, summaryList(outcome.Failed))
	assert.Equal(t, []string{"create after.txt"}, summaryList(outcome.Remaining))
	_, statErr := os.Lstat(filepath.Join(invalidRoot, "bad-dir"))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "invalid directory mode created target: %v", statErr)
	_, statErr = os.Lstat(filepath.Join(invalidRoot, "after.txt"))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "remaining action ran: %v", statErr)

	regularRoot := t.TempDir()
	badMode := change.Plan{Actions: []change.Action{
		{Kind: change.Create, Path: treeBadFile, Data: []byte("BAD"), Mode: 0o700},
	}}
	outcome, err = commitForTest(t, regularRoot, badMode)
	require.Error(t, err)
	assert.Equal(t, []string{"create " + treeBadFile}, summaryList(outcome.Failed))
	_, statErr = os.Lstat(filepath.Join(regularRoot, treeBadFile))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "invalid regular mode created target: %v", statErr)
}

func createMoveFixture(t *testing.T, root, source string) {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(source))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, treeSubDir), treeNestedMode))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, treeBinDir), treeDefaultDir))
	writeHarnessFile(t, root, source+"/file.txt", "FILE")
	writeHarnessFile(t, root, source+"/"+treeBinDir+"/tool.sh", "#!/bin/sh\necho ok\n")
	require.NoError(t, os.Chmod(filepath.Join(dir, "file.txt"), treeFileMode))
	require.NoError(t, os.Chmod(filepath.Join(dir, treeBinDir, "tool.sh"), treeExecMode))
	require.NoError(t, os.Chmod(dir, treeRootMode))
	require.NoError(t, os.Chmod(filepath.Join(dir, treeSubDir), treeNestedMode))
	require.NoError(t, os.Symlink("../file.txt", filepath.Join(dir, treeSubDir, testLinkFile)))
}

func captureTreeSnapshot(t *testing.T, root, rel string) change.TreeSnapshot {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	info, err := os.Lstat(path)
	require.NoError(t, err)
	snapshot := change.TreeSnapshot{Exists: true, Directory: info.IsDir(), Mode: info.Mode()}
	if !info.IsDir() {
		return snapshot
	}
	snapshot.Entries = make([]change.TreeEntry, 0)
	require.NoError(t, captureTreeDir(t, path, "", &snapshot.Entries))
	sort.Slice(snapshot.Entries, func(i, j int) bool { return snapshot.Entries[i].Path < snapshot.Entries[j].Path })
	return snapshot
}

func captureTreeDir(t *testing.T, base, dirRel string, entries *[]change.TreeEntry) error {
	t.Helper()
	dirPath := base
	if dirRel != "" {
		dirPath = filepath.Join(base, filepath.FromSlash(dirRel))
	}
	items, err := os.ReadDir(dirPath)
	require.NoError(t, err)
	for _, item := range items {
		rel := item.Name()
		if dirRel != "" {
			rel = dirRel + "/" + item.Name()
		}
		full := filepath.Join(base, filepath.FromSlash(rel))
		info, infoErr := os.Lstat(full)
		require.NoError(t, infoErr)
		entry := change.TreeEntry{Path: rel, Mode: info.Mode()}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, readErr := os.Readlink(full)
			require.NoError(t, readErr)
			entry.Kind = change.TreeSymlink
			entry.LinkTarget = target
		case info.IsDir():
			entry.Kind = change.TreeDirectory
		case info.Mode().IsRegular():
			data, readErr := os.ReadFile(full)
			require.NoError(t, readErr)
			entry.Kind = change.TreeRegular
			entry.Data = data
		default:
			entry.Kind = change.TreeOther
		}
		*entries = append(*entries, entry)
		if entry.Kind == change.TreeDirectory {
			if err := captureTreeDir(t, base, rel, entries); err != nil {
				return err
			}
		}
	}
	return nil
}

func modeForTest(t *testing.T, root, rel string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	require.NoError(t, err)
	return info.Mode().Perm()
}

func readStringForTest(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}
