package filesystem

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
)

// InspectSelectedTarget classifies a selected target root and any finite missing directory chain.
func (m *Mutator) InspectSelectedTarget(ctx context.Context, root string) (source.TargetRootState, error) {
	if err := ctx.Err(); err != nil {
		return source.TargetRootState{}, err
	}
	state := source.TargetRootState{Path: filepath.Clean(root)}
	missing := make([]string, 0)
	current := state.Path
	for {
		info, err := os.Lstat(current)
		if err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				if current == state.Path {
					state.Exists = true
					state.Symlink = true
					return state, nil
				}
				state.ParentConflict = true
				return state, nil
			}
			if !info.IsDir() {
				if current == state.Path {
					state.Exists = true
				} else {
					state.ParentConflict = true
				}
				return state, nil
			}
			if current == state.Path {
				state.Exists = true
				state.Directory = true
				return state, nil
			}
			for left, right := 0, len(missing)-1; left < right; left, right = left+1, right-1 {
				missing[left], missing[right] = missing[right], missing[left]
			}
			state.MissingDirectories = missing
			return state, nil
		}
		if !errors.Is(err, fs.ErrNotExist) && !errors.Is(err, syscall.ENOTDIR) {
			return source.TargetRootState{}, safeError("inspect selected target root", err)
		}
		missing = append(missing, current)
		parent := filepath.Dir(current)
		if parent == current {
			return source.TargetRootState{}, safeError("resolve selected target root", err)
		}
		current = parent
	}
}

// OpenConfinedRoot opens a confined reader over an existing real directory root.
func (m *Mutator) OpenConfinedRoot(ctx context.Context, root string) (source.RootReader, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	opened, err := os.OpenRoot(root)
	if err != nil {
		return nil, safeError("open confined root", err)
	}
	return &confinedRootReader{root: opened}, nil
}

// ReadConfinedPath reads one confined relative path below an existing root without following state links.
func (m *Mutator) ReadConfinedPath(
	ctx context.Context,
	rootPath string,
	relative string,
) (source.ConfinedPathRead, error) {
	if err := ctx.Err(); err != nil {
		return source.ConfinedPathRead{}, err
	}
	parts, ok := confinedPathParts(relative)
	if !ok {
		return source.ConfinedPathRead{InvalidPath: true}, nil
	}
	result := source.ConfinedPathRead{MissingDirectories: make([]string, 0)}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return source.ConfinedPathRead{}, safeError("open selected source root", err)
	}
	defer func() { _ = root.Close() }()
	current := ""
	for index, part := range parts {
		current = joinCategoryPath(current, part)
		last := index == len(parts)-1
		info, err := root.Lstat(current)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
				for position := index; position < len(parts)-1; position++ {
					result.MissingDirectories = append(result.MissingDirectories, strings.Join(parts[:position+1], "/"))
				}
				return result, nil
			}
			return source.ConfinedPathRead{}, safeError("inspect confined path", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if last {
				result.Snapshot = change.Snapshot{Exists: true, Symlink: true}
				target, readErr := root.Readlink(current)
				if readErr != nil {
					return source.ConfinedPathRead{}, safeError("read confined link", readErr)
				}
				result.Snapshot.LinkTarget = target
				return result, nil
			}
			result.InvalidPath = true
			return result, nil
		}
		if !last {
			if !info.IsDir() {
				result.InvalidPath = true
				return result, nil
			}
			continue
		}
		if !info.Mode().IsRegular() {
			result.Snapshot = change.Snapshot{Exists: true, Regular: false, Mode: info.Mode().Perm()}
			return result, nil
		}
		file, err := root.Open(current)
		if err != nil {
			return source.ConfinedPathRead{}, safeError("read confined file", err)
		}
		data, readErr := io.ReadAll(file)
		closeErr := file.Close()
		if readErr != nil {
			return source.ConfinedPathRead{}, safeError("read confined file", readErr)
		}
		if closeErr != nil {
			return source.ConfinedPathRead{}, safeError("close confined file", closeErr)
		}
		result.Snapshot = change.Snapshot{
			Exists:  true,
			Regular: true,
			Mode:    info.Mode().Perm(),
			Data:    data,
		}
		return result, nil
	}
	return result, nil
}

func confinedPathParts(relative string) ([]string, bool) {
	if relative == "" || strings.Contains(relative, "\\") || strings.HasPrefix(relative, "/") {
		return nil, false
	}
	parts := strings.Split(relative, "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return nil, false
		}
	}
	return parts, true
}
