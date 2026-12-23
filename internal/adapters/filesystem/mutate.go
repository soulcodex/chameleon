package filesystem

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	defaultFileMode        = 0o644
	directoryMode          = 0o755
	messageOpenHarnessRoot = "open harness root"
)

var errRootParent = errors.New("harness root parent must be an existing real directory")

// Mutator implements confined read-only planning and locked source-preserving commits.
type Mutator struct {
	cwd       string
	validator *schema.Validator
}

// NewMutator constructs a mutation adapter rooted at cwd for selection resolution.
func NewMutator(cwd string, validator *schema.Validator) *Mutator {
	return &Mutator{cwd: cwd, validator: validator}
}

// Inspect resolves the init target and reads read-only preflight snapshots without locking.
func (m *Mutator) Inspect(ctx context.Context, selection initialize.RootSelection) (initialize.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return initialize.Snapshot{}, err
	}
	rootPath, exists, err := resolveInitRoot(selection, m.cwd)
	if err != nil {
		return initialize.Snapshot{}, err
	}
	snapshot := initialize.Snapshot{Root: rootPath, RootExists: exists}
	if !exists {
		return snapshot, nil
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return initialize.Snapshot{}, safeError(messageOpenHarnessRoot, err)
	}
	defer func() { _ = root.Close() }()
	_, manifestErr := root.Lstat(string(harness.ManifestFileName))
	if manifestErr == nil {
		snapshot.ManifestExists = true
	} else if !errors.Is(manifestErr, fs.ErrNotExist) {
		return initialize.Snapshot{}, safeError("inspect manifest path", manifestErr)
	}
	if snapshot.Agents, err = readMutationSnapshot(root, harness.AgentsFileName); err != nil {
		return initialize.Snapshot{}, err
	}
	if snapshot.Router, err = readMutationSnapshot(root, harness.RouterFileName); err != nil {
		return initialize.Snapshot{}, err
	}
	if snapshot.Gitignore, err = readMutationSnapshot(root, harness.GitignoreFileName); err != nil {
		return initialize.Snapshot{}, err
	}
	if snapshot.Lock, err = readMutationSnapshot(root, harness.LockFileName); err != nil {
		return initialize.Snapshot{}, err
	}
	return snapshot, nil
}

func resolveInitRoot(selection initialize.RootSelection, cwd string) (string, bool, error) {
	raw := "."
	if selection.Positional != "" {
		raw = selection.Positional
	} else if selection.Explicit {
		if selection.Path == "" {
			return "", false, errRootNotDirectory
		}
		raw = selection.Path
	}
	path := raw
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	path = filepath.Clean(path)
	info, err := os.Lstat(path)
	if err == nil {
		if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", false, errRootNotDirectory
		}
		return path, true, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return "", false, safeError("inspect harness root", err)
	}
	parent := filepath.Dir(path)
	parentInfo, parentErr := os.Lstat(parent)
	if parentErr != nil || parentInfo.Mode()&os.ModeSymlink != 0 || !parentInfo.IsDir() {
		return "", false, errRootParent
	}
	return path, false, nil
}

func readMutationSnapshot(root *os.Root, rel string) (change.Snapshot, error) {
	info, err := root.Lstat(rel)
	if errors.Is(err, fs.ErrNotExist) {
		return change.Snapshot{}, nil
	}
	if err != nil {
		return change.Snapshot{}, safeError("inspect planned target", err)
	}
	snapshot := change.Snapshot{Exists: true}
	if info.Mode()&os.ModeSymlink != 0 {
		snapshot.Symlink = true
		target, readErr := root.Readlink(rel)
		if readErr != nil {
			return change.Snapshot{}, safeError("read planned symlink", readErr)
		}
		snapshot.LinkTarget = target
		return snapshot, nil
	}
	if !info.Mode().IsRegular() {
		return snapshot, nil
	}
	snapshot.Regular = true
	snapshot.Mode = info.Mode().Perm()
	file, err := root.Open(rel)
	if err != nil {
		return change.Snapshot{}, safeError("open planned target", err)
	}
	data, readErr := io.ReadAll(file)
	closeErr := file.Close()
	if readErr != nil {
		return change.Snapshot{}, safeError("read planned target", readErr)
	}
	if closeErr != nil {
		return change.Snapshot{}, safeError("close planned target", closeErr)
	}
	snapshot.Data = data
	return snapshot, nil
}

func snapshotsEqual(left, right change.Snapshot) bool {
	if left.Exists != right.Exists {
		return false
	}
	if !left.Exists {
		return true
	}
	if left.Symlink || right.Symlink {
		return left.Symlink && right.Symlink && left.LinkTarget == right.LinkTarget
	}
	if left.Regular != right.Regular || left.Mode != right.Mode {
		return false
	}
	return bytes.Equal(left.Data, right.Data)
}
