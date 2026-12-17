package agent

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// Sync reconciles valid canonical agent sources and prunes missing membership in the configured category.
func (s *Service) Sync(ctx context.Context, request SyncRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSources(ctx, source.LoadRequest{
		Selection: request.Selection,
		Category:  source.CategoryAgents,
		Scan:      true,
	})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	conflicts = append(conflicts, diagnostic.Errors(snapshot.Scan.Findings)...)
	reconciled := source.Reconcile(
		snapshot.Manifest,
		source.CategoryAgents,
		snapshot,
		source.Selection{},
	)
	conflicts = append(conflicts, problemConflicts(reconciled.Problems)...)
	conflicts = append(conflicts, validateSources(snapshot.Manifest, reconciled.Sources)...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	edited := source.MembershipResult{}
	if len(reconciled.Removals) > 0 || len(reconciled.Additions) > 0 {
		edited, err = s.editor.EditMembership(snapshot.ManifestSnapshot.Data, source.CategoryAgents, source.MembershipEdit{
			Add: reconciled.Additions, Remove: reconciled.Removals,
		})
		if err != nil {
			return change.Report{}, err
		}
		if editConflicts := diagnostic.Errors(edited.Findings); len(editConflicts) > 0 {
			return conflictReport(request.DryRun, editConflicts), nil
		}
		if !edited.Changed {
			return change.Report{}, errMembershipUnchanged
		}
	}
	actions := make([]change.Action, 0, 1)
	if edited.Changed {
		actions = append(actions, change.ReplaceAction(manifestName, edited.Data, snapshot.ManifestSnapshot))
	}
	return s.finish(ctx, snapshot.Root, request.DryRun, actions)
}
