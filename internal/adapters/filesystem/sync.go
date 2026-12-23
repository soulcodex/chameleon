package filesystem

import (
	"context"
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	syncapp "github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// LoadSync reads the complete confined sync input, selected skill scans and stage preimages.
func (m *Mutator) LoadSync(ctx context.Context, request syncapp.LoadRequest) (syncapp.Snapshot, error) {
	return m.loadSourceSnapshot(ctx, request.Selection, true)
}

// LoadApply reads the confined source input needed for explicit apply without reading staging state.
func (m *Mutator) LoadApply(ctx context.Context, selection source.RootSelection) (syncapp.Snapshot, error) {
	return m.loadSourceSnapshot(ctx, selection, false)
}

func (m *Mutator) loadSourceSnapshot(ctx context.Context, selection source.RootSelection, includeStage bool) (syncapp.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return syncapp.Snapshot{}, err
	}
	rootPath, root, err := openSelectedHarnessRoot(selection, m.cwd)
	if err != nil {
		return syncapp.Snapshot{}, err
	}
	defer func() { _ = root.Close() }()
	normalized, err := filepath.Abs(rootPath)
	if err != nil {
		return syncapp.Snapshot{}, safeError("normalize sync harness root", err)
	}
	loaded, err := readManifestSnapshot(root, m.validator)
	if err != nil {
		return syncapp.Snapshot{}, err
	}
	snapshot := syncapp.Snapshot{
		Root:                  filepath.Clean(normalized),
		ManifestSnapshot:      loaded.Snapshot,
		Manifest:              loaded.Manifest,
		ManifestValid:         loaded.Valid,
		ManifestFindings:      append([]diagnostic.Diagnostic(nil), loaded.Findings...),
		Resources:             make([]check.Resource, 0),
		ResourceFindings:      make([]diagnostic.Diagnostic, 0),
		SkillScans:            make([]skilldomain.EntryScan, 0),
		SkillCategoryFindings: make([]diagnostic.Diagnostic, 0),
		MCPDirectoryStates:    make(map[harness.PortableID]mcpdomain.DirectoryState),
	}
	if snapshot.AgentsSnapshot, err = readMutationSnapshot(root, agentsRootName); err != nil {
		return syncapp.Snapshot{}, err
	}
	if snapshot.RouterSnapshot, err = readMutationSnapshot(root, routerRootName); err != nil {
		return syncapp.Snapshot{}, err
	}
	if snapshot.LockSnapshot, err = readMutationSnapshot(root, lockFileName); err != nil {
		return syncapp.Snapshot{}, err
	}
	if !loaded.Valid {
		return snapshot, nil
	}
	loader := &loader{
		ctx:       ctx,
		root:      root,
		validator: m.validator,
		snapshot: check.Snapshot{
			Manifest:      loaded.Manifest,
			ManifestValid: true,
			Resources:     make([]check.Resource, 0),
			Findings:      make([]diagnostic.Diagnostic, 0),
		},
	}
	if err := loader.loadCategories(); err != nil {
		return syncapp.Snapshot{}, err
	}
	snapshot.Resources = append(snapshot.Resources, loader.snapshot.Resources...)
	snapshot.ResourceFindings = append(snapshot.ResourceFindings, loader.snapshot.Findings...)
	skillResult, err := scanManifestSkillEntries(ctx, root, loaded.Manifest)
	if err != nil {
		return syncapp.Snapshot{}, err
	}
	snapshot.SkillScans = append(snapshot.SkillScans, skillResult.Scans...)
	snapshot.SkillCategoryFindings = append(snapshot.SkillCategoryFindings, skillResult.Findings...)
	beforeLock := len(loader.snapshot.Findings)
	if err := loader.loadLock(); err != nil {
		return syncapp.Snapshot{}, err
	}
	snapshot.Lock = loader.snapshot.Lock
	snapshot.ResourceFindings = append(snapshot.ResourceFindings, loader.snapshot.Findings[beforeLock:]...)
	states, err := mcpDirectoryStates(ctx, root, loaded.Manifest)
	if err != nil {
		return syncapp.Snapshot{}, err
	}
	snapshot.MCPDirectoryStates = states
	if !includeStage {
		return snapshot, nil
	}
	stage, err := inspectSyncStage(ctx, root, loaded.Manifest.Locations.State)
	if err != nil {
		return syncapp.Snapshot{}, err
	}
	snapshot.Stage = stage
	return snapshot, nil
}
