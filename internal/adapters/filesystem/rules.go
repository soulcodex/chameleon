package filesystem

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

// LoadRules reads the selected harness manifest, shared rule source snapshot and routing targets.
func (m *Mutator) LoadRules(ctx context.Context, request rule.LoadRequest) (rule.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return rule.Snapshot{}, err
	}
	rootPath, root, err := openSelectedHarnessRoot(request.Selection, m.cwd)
	if err != nil {
		return rule.Snapshot{}, err
	}
	defer func() { _ = root.Close() }()
	loaded, err := loadCategorySnapshot(ctx, root, rootPath, m.validator, source.LoadRequest{
		Selection:     request.Selection,
		Category:      source.CategoryRules,
		InspectTarget: request.InspectTarget,
		Target:        request.Target,
		Scan:          request.Scan,
		ScanPrefix:    request.ScanPrefix,
	})
	if err != nil {
		return rule.Snapshot{}, err
	}
	snapshot := rule.Snapshot{Snapshot: loaded}
	if snapshot.Agents, err = readMutationSnapshot(root, agentsRootName); err != nil {
		return rule.Snapshot{}, err
	}
	if snapshot.Router, err = readMutationSnapshot(root, routerRootName); err != nil {
		return rule.Snapshot{}, err
	}
	return snapshot, nil
}
