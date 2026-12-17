package skill

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// AddProfile adds explicit profile scope composition without precedence overrides.
func (s *Service) AddProfile(ctx context.Context, request ProfileAddRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := harness.ParsePortableID(request.ID)
	if err != nil {
		return change.Report{}, ErrProfileID
	}
	scopes, err := parseProfileScopes(request.Scopes)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSkillManifest(ctx, ManifestLoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := intentConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	if _, exists := snapshot.Manifest.Locations.Skills.Profiles[id]; exists {
		conflicts = append(conflicts, conflict(
			codeProfileExists, manifestName, messageProfileExists, fixProfileExists,
		))
	}
	if duplicateScope(scopes) {
		conflicts = append(conflicts, conflict(
			codeProfileScopeDup, manifestName, messageProfileScopeDup, fixProfileScopeDup,
		))
	}
	for _, scope := range scopes {
		if _, exists := snapshot.Manifest.Locations.Skills.Scopes[scope]; !exists {
			conflicts = append(conflicts, conflict(
				codeScopeReference, manifestName, messageScopeReference, fixScopeReference,
			))
		}
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	edit, err := s.editor.AddProfile(snapshot.ManifestSnapshot.Data, id, scopes)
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

// DeleteProfile removes one non-default profile definition without payload effects.
func (s *Service) DeleteProfile(ctx context.Context, request ProfileDeleteRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := harness.ParsePortableID(request.ID)
	if err != nil {
		return change.Report{}, ErrProfileID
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
	if _, exists := skills.Profiles[id]; !exists {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeProfileMissing, manifestName, messageProfileMissing, fixProfileMissing),
		}), nil
	}
	if skills.DefaultProfile != nil && *skills.DefaultProfile == id {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeDefaultProfile, manifestName, messageDefaultProfile, fixDefaultProfile),
		}), nil
	}
	edit, err := s.editor.DeleteProfile(snapshot.ManifestSnapshot.Data, id)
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

// ListProfiles returns sorted safe profile summaries without writing.
func (s *Service) ListProfiles(ctx context.Context, request ProfileListRequest) (ProfileListReport, error) {
	if err := ctx.Err(); err != nil {
		return ProfileListReport{}, err
	}
	snapshot, err := s.store.LoadSkillManifest(ctx, ManifestLoadRequest(request))
	if err != nil {
		return ProfileListReport{}, err
	}
	conflicts := intentConflicts(snapshot)
	if len(conflicts) > 0 {
		return ProfileListReport{Conflicts: change.SortConflicts(conflicts)}, nil
	}
	return ProfileListReport{Profiles: skilldomain.ProfileSummaries(snapshot.Manifest.Locations.Skills)}, nil
}
