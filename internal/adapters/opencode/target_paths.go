package opencode

import (
	"context"
	"errors"
	"os"
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var (
	errTargetNotDirectory = errors.New("explicit OpenCode configuration root is not a directory")
	errTargetUnavailable  = errors.New("OpenCode configuration root is unavailable")
)

// ReadStore is the finite read-only capability consumed by selected-root planning and inspection.
type ReadStore interface {
	InspectSelectedTarget(ctx context.Context, root string) (source.TargetRootState, error)
	OpenSelectedTarget(ctx context.Context, root string) (source.RootReader, error)
	ReadConfinedPath(ctx context.Context, rootPath, relative string) (source.ConfinedPathRead, error)
}

// receiptState reports one confined ownership receipt read and its missing directory chain.
type receiptState struct {
	Path        string
	InvalidPath bool
	snapshot    change.Snapshot
	MissingDirs []string
}

func resolveTarget(cwd string, selection source.TargetSelection) (string, error) {
	if selection.Explicit {
		if selection.Path == "" {
			return "", errTargetNotDirectory
		}
		return absoluteAgainst(cwd, selection.Path)
	}
	if xdg := os.Getenv("XDG_CONFIG_HOME"); xdg != "" {
		root, err := absoluteAgainst(cwd, xdg)
		if err != nil {
			return "", err
		}
		return filepath.Join(root, "opencode"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return "", errTargetUnavailable
	}
	root, err := absoluteAgainst(cwd, home)
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".config", "opencode"), nil
}

func absoluteAgainst(cwd, path string) (string, error) {
	if !filepath.IsAbs(path) {
		path = filepath.Join(cwd, path)
	}
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", errTargetUnavailable
	}
	return filepath.Clean(absolute), nil
}

func readReceipt(
	ctx context.Context,
	store ReadStore,
	sourceRoot string,
	state harness.Folder,
	identity string,
) (receiptState, error) {
	path := string(ownershipReceiptPath(state, identity))
	read, err := store.ReadConfinedPath(ctx, sourceRoot, path)
	if err != nil {
		return receiptState{}, err
	}
	if read.InvalidPath {
		return receiptState{Path: path, InvalidPath: true}, nil
	}
	return receiptState{
		Path:        path,
		snapshot:    read.Snapshot,
		MissingDirs: append([]string(nil), read.MissingDirectories...),
	}, nil
}
