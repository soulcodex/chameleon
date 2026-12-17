package filesystem

import (
	"context"
	"os"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
)

func openSelectedHarnessRoot(selection check.RootSelection, cwd string) (string, *os.Root, error) {
	rootPath, err := resolveRoot(selection, cwd)
	if err != nil {
		return "", nil, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return "", nil, safeError(messageOpenHarnessRoot, err)
	}
	return rootPath, root, nil
}

// LoadSources reads the selected harness manifest and one confined source category snapshot.
func (m *Mutator) LoadSources(ctx context.Context, request source.LoadRequest) (source.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return source.Snapshot{}, err
	}
	rootPath, root, err := openSelectedHarnessRoot(request.Selection, m.cwd)
	if err != nil {
		return source.Snapshot{}, err
	}
	defer func() { _ = root.Close() }()
	return loadCategorySnapshot(ctx, root, rootPath, m.validator, request)
}
