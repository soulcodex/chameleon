package skill

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// SetEnabled changes only one declaration's enabled intent while preserving payload, lock and ownership.
func (s *Service) SetEnabled(ctx context.Context, request SetEnabledRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	scope, id, err := parseSkillKey(request.Key)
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
	entry, ok := findManifestEntry(snapshot.Manifest, scope, id)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeEntryMissing, manifestName, messageEntryMissing, fixEntryMissing),
		}), nil
	}
	if entry.Enabled == request.Enabled {
		return change.Report{DryRun: request.DryRun}, nil
	}
	edit, err := s.editor.SetEntryEnabled(snapshot.ManifestSnapshot.Data, scope, id, request.Enabled)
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
