package filesystem

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"sort"
	"syscall"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func readTreeSnapshot(root *os.Root, rel string) (change.TreeSnapshot, error) {
	info, err := root.Lstat(rel)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return change.TreeSnapshot{}, nil
		}
		return change.TreeSnapshot{}, safeError("inspect directory tree", err)
	}
	snapshot := change.TreeSnapshot{Exists: true, Mode: info.Mode()}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return snapshot, nil
	}
	snapshot.Directory = true
	treeRoot, err := root.OpenRoot(rel)
	if err != nil {
		return change.TreeSnapshot{}, safeError("open directory tree", err)
	}
	defer func() { _ = treeRoot.Close() }()
	entries := make([]change.TreeEntry, 0)
	if err := readTreeDir(treeRoot, "", &entries); err != nil {
		return change.TreeSnapshot{}, err
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
	snapshot.Entries = entries
	return snapshot, nil
}

func readTreeDir(root *os.Root, dirRel string, entries *[]change.TreeEntry) error {
	directory, err := root.Open(directoryOpenPath(dirRel))
	if err != nil {
		return safeError("open directory tree entry", err)
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return safeError("list directory tree entries", readErr)
	}
	if closeErr != nil {
		return safeError("close directory tree entry", closeErr)
	}
	sort.Strings(names)
	for _, name := range names {
		rel := joinCategoryPath(dirRel, name)
		info, err := root.Lstat(rel)
		if err != nil {
			return safeError("inspect directory tree entry", err)
		}
		entry := change.TreeEntry{Path: rel, Mode: info.Mode()}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			target, readErr := root.Readlink(rel)
			if readErr != nil {
				return safeError("read directory tree link", readErr)
			}
			entry.Kind = change.TreeSymlink
			entry.LinkTarget = target
		case info.IsDir():
			entry.Kind = change.TreeDirectory
		case info.Mode().IsRegular():
			data, readErr := readTreeFile(root, rel)
			if readErr != nil {
				return readErr
			}
			entry.Kind = change.TreeRegular
			entry.Data = data
		default:
			entry.Kind = change.TreeOther
		}
		*entries = append(*entries, entry)
		if entry.Kind == change.TreeDirectory {
			if err := readTreeDir(root, rel, entries); err != nil {
				return err
			}
		}
	}
	return nil
}

func readTreeFile(root *os.Root, rel string) ([]byte, error) {
	file, err := root.Open(rel)
	if err != nil {
		return nil, safeError("open directory tree file", err)
	}
	data, readErr := io.ReadAll(file)
	closeErr := file.Close()
	if readErr != nil {
		return nil, safeError("read directory tree file", readErr)
	}
	if closeErr != nil {
		return nil, safeError("close directory tree file", closeErr)
	}
	return data, nil
}

func treeSnapshotsEqual(left, right change.TreeSnapshot) bool {
	if left.Exists != right.Exists || left.Directory != right.Directory ||
		left.Mode != right.Mode || len(left.Entries) != len(right.Entries) {
		return false
	}
	for index := range left.Entries {
		leftEntry := left.Entries[index]
		rightEntry := right.Entries[index]
		if leftEntry.Path != rightEntry.Path || leftEntry.Kind != rightEntry.Kind ||
			leftEntry.Mode != rightEntry.Mode || leftEntry.LinkTarget != rightEntry.LinkTarget ||
			!bytes.Equal(leftEntry.Data, rightEntry.Data) {
			return false
		}
	}
	return true
}

func verifyRenameSnapshot(root *os.Root, action change.Action) error {
	if action.Path == "" || action.Target == "" || action.Path == action.Target ||
		!action.ExpectedTree.Exists || !action.ExpectedTree.Directory {
		return errPlanShape
	}
	current, err := readTreeSnapshot(root, action.Path)
	if err != nil {
		return err
	}
	if !treeSnapshotsEqual(current, action.ExpectedTree) {
		return errSnapshotChange
	}
	_, err = root.Lstat(action.Target)
	if err == nil {
		return errSnapshotChange
	}
	if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
		return safeError("inspect planned rename target", err)
	}
	return nil
}
