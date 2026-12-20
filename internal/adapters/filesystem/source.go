// Package filesystem reads confined, read-only check snapshots through os.Root.
package filesystem

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const manifestName = string(harness.ManifestFileName)

var (
	errRootNotDirectory = errors.New("explicit harness root is not a real directory")
	errRootManifest     = errors.New("selected harness root does not contain chameleon.yaml")
	errRootNotFound     = errors.New("no chameleon.yaml found from the current directory")
)

// Source implements the read-only check source port over a confined harness root.
type Source struct {
	cwd       string
	validator *schema.Validator
}

// New constructs a filesystem snapshot source for cwd with the schema validator.
func New(cwd string, validator *schema.Validator) *Source {
	return &Source{cwd: cwd, validator: validator}
}

// Load resolves the selected harness root and reads one confined snapshot.
func (s *Source) Load(ctx context.Context, request check.Request) (check.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return check.Snapshot{}, err
	}
	rootPath, err := resolveRoot(request.Root, s.cwd)
	if err != nil {
		return check.Snapshot{}, err
	}
	normalized, err := filepath.Abs(rootPath)
	if err != nil {
		return check.Snapshot{}, safeError("normalize harness root", err)
	}
	rootPath = filepath.Clean(normalized)
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return check.Snapshot{}, safeError(messageOpenHarnessRoot, err)
	}
	defer func() { _ = root.Close() }()
	loader := &loader{
		ctx:       ctx,
		root:      root,
		validator: s.validator,
		snapshot: check.Snapshot{
			Root:      rootPath,
			Resources: make([]check.Resource, 0),
			Findings:  make([]diagnostic.Diagnostic, 0),
		},
	}
	if err := loader.loadManifest(); err != nil {
		return check.Snapshot{}, err
	}
	if !loader.snapshot.ManifestValid {
		return loader.snapshot, nil
	}
	if err := loader.loadCategories(); err != nil {
		return check.Snapshot{}, err
	}
	if err := loader.loadSkills(); err != nil {
		return check.Snapshot{}, err
	}
	if err := loader.loadRootDocuments(); err != nil {
		return check.Snapshot{}, err
	}
	if err := loader.loadLock(); err != nil {
		return check.Snapshot{}, err
	}
	return loader.snapshot, nil
}

func resolveRoot(selection source.RootSelection, cwd string) (string, error) {
	if selection.Explicit {
		if selection.Path == "" {
			return "", errRootNotDirectory
		}
		path := selection.Path
		if !filepath.IsAbs(path) {
			path = filepath.Join(cwd, path)
		}
		path = filepath.Clean(path)
		info, err := os.Lstat(path)
		if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
			return "", errRootNotDirectory
		}
		manifestInfo, err := os.Stat(filepath.Join(path, manifestName))
		if err != nil || !manifestInfo.Mode().IsRegular() {
			return "", errRootManifest
		}
		return path, nil
	}
	directory := filepath.Clean(cwd)
	for {
		candidate := filepath.Join(directory, manifestName)
		info, err := os.Lstat(candidate)
		if err == nil {
			if info.Mode()&os.ModeDir == 0 {
				rootInfo, rootErr := os.Lstat(directory)
				if rootErr != nil || rootInfo.Mode()&os.ModeSymlink != 0 || !rootInfo.IsDir() {
					return "", errRootNotDirectory
				}
				return directory, nil
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return "", safeError("inspect manifest search path", err)
		}
		parent := filepath.Dir(directory)
		if parent == directory {
			return "", errRootNotFound
		}
		directory = parent
	}
}
