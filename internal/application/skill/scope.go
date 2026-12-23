package skill

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// AddScope adds generic scope intent without creating or scanning directories.
func (s *Service) AddScope(ctx context.Context, request ScopeAddRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := harness.ParsePortableID(request.ID)
	if err != nil {
		return change.Report{}, ErrScopeID
	}
	path, err := harness.ParseRelativePath(request.Path)
	if err != nil {
		return change.Report{}, ErrScopePath
	}
	snapshot, err := s.store.LoadSkillManifest(ctx, ManifestLoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := intentConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	if _, exists := snapshot.Manifest.Locations.Skills.Scopes[id]; exists {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeScopeExists, manifestName, messageScopeExists, fixScopeExists),
		}), nil
	}
	edit, err := s.editor.AddScope(snapshot.ManifestSnapshot.Data, id, path)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	plan := change.Plan{Actions: []change.Action{
		change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot),
	}}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, plan)
}

// DeleteScope removes one unreferenced scope definition without touching files.
func (s *Service) DeleteScope(ctx context.Context, request ScopeDeleteRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := harness.ParsePortableID(request.ID)
	if err != nil {
		return change.Report{}, ErrScopeID
	}
	snapshot, err := s.store.LoadSkillManifest(ctx, ManifestLoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := intentConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	skills := snapshot.Manifest.Locations.Skills
	if _, exists := skills.Scopes[id]; !exists {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeScopeMissing, manifestName, messageScopeMissing, fixScopeMissing),
		}), nil
	}
	if scopeReferenced(skills, id) {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeScopeReferenced, manifestName, messageScopeReferenced, fixScopeReferenced),
		}), nil
	}
	edit, err := s.editor.DeleteScope(snapshot.ManifestSnapshot.Data, id)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	plan := change.Plan{Actions: []change.Action{
		change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot),
	}}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, plan)
}

func scopeReferenced(skills harness.SkillLocations, id harness.PortableID) bool {
	for _, scopes := range skills.Profiles {
		for _, scope := range scopes {
			if scope == id {
				return true
			}
		}
	}
	for _, entry := range skills.Entries {
		if entry.Scope == id {
			return true
		}
	}
	return false
}

// ListScopes returns sorted safe scope summaries without writing.
func (s *Service) ListScopes(ctx context.Context, request ScopeListRequest) (ScopeListReport, error) {
	if err := ctx.Err(); err != nil {
		return ScopeListReport{}, err
	}
	snapshot, err := s.store.LoadSkillManifest(ctx, ManifestLoadRequest(request))
	if err != nil {
		return ScopeListReport{}, err
	}
	conflicts := intentConflicts(snapshot)
	if len(conflicts) > 0 {
		return ScopeListReport{Conflicts: change.SortConflicts(conflicts)}, nil
	}
	return ScopeListReport{Scopes: skilldomain.ScopeSummaries(snapshot.Manifest.Locations.Skills)}, nil
}
