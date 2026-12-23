package skill

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Declare registers one existing contained local skill tree and its lock entry.
func (s *Service) Declare(ctx context.Context, request DeclareRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := harness.ParsePortableID(request.ID)
	if err != nil {
		return change.Report{}, ErrSkillID
	}
	scope, err := harness.ParsePortableID(request.Scope)
	if err != nil {
		return change.Report{}, ErrScopeID
	}
	sourcePath, err := harness.ParseRelativePath(request.Path)
	if err != nil {
		return change.Report{}, ErrSkillPath
	}
	destination, err := parseDestination(request.Destination)
	if err != nil {
		return change.Report{}, err
	}
	entry := harness.SkillEntry{
		ID:          id,
		Scope:       scope,
		Enabled:     true,
		Destination: destination,
		Source:      harness.SkillSource{Kind: harness.SkillSourceLocal, Path: sourcePath},
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	conflicts := skillConflicts(snapshot)
	conflicts = append(conflicts, evidence.DeclarationFindings()...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	conflicts = append(conflicts, declarePreflight(snapshot.Manifest, entry)...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	scanned, err := s.store.ScanEntry(ctx, EntryScanRequest{
		Selection: request.Selection,
		Manifest:  snapshot.Manifest,
		Entry:     entry,
	})
	if err != nil {
		return change.Report{}, err
	}
	scanConflicts := diagnostic.Errors(scanned.Findings)
	scanConflicts = append(scanConflicts, diagnostic.Errors(scanned.Scan.Findings)...)
	if len(scanConflicts) > 0 {
		return conflictReport(request.DryRun, scanConflicts), nil
	}
	edit, err := s.editor.AddEntry(snapshot.ManifestSnapshot.Data, entry)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	baseLock := snapshot.Lock.Lock
	if !snapshot.Lock.Present {
		baseLock = skilldomain.Lock{SchemaVersion: skilldomain.LockSchemaVersion, Entries: []skilldomain.LockEntry{}}
	}
	resolved, lockConflicts := skilldomain.ExtendLocalLock(baseLock, entry, scanned.Scan)
	if len(lockConflicts) > 0 {
		return conflictReport(request.DryRun, lockConflicts), nil
	}
	lockBytes, err := s.codec.Encode(resolved)
	if err != nil {
		return change.Report{}, err
	}
	actions := []change.Action{
		change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot),
	}
	actions = append(actions, lockAction(snapshot.LockSnapshot, lockBytes))
	plan := change.Plan{Actions: actions}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, plan)
}

func parseDestination(raw string) (*harness.RelativePath, error) {
	if raw == "" {
		return nil, nil
	}
	destination, err := harness.ParseRelativePath(raw)
	if err != nil {
		return nil, ErrDestination
	}
	return &destination, nil
}

func declarePreflight(manifest harness.Manifest, entry harness.SkillEntry) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	if _, exists := manifest.Locations.Skills.Scopes[entry.Scope]; !exists {
		conflicts = append(conflicts, conflict(
			codeScopeReference, manifestName, messageScopeReference, fixScopeReference,
		))
	}
	for _, existing := range manifest.Locations.Skills.Entries {
		if existing.Scope == entry.Scope && existing.ID == entry.ID {
			conflicts = append(conflicts, conflict(
				codeDuplicateEntry, manifestName, messageDuplicateEntry, fixDuplicateEntry,
			))
			break
		}
	}
	return conflicts
}

func lockAction(existing change.Snapshot, data []byte) change.Action {
	if existing.Exists {
		return change.ReplaceAction(lockName, data, existing)
	}
	return change.CreateAction(lockName, data)
}
