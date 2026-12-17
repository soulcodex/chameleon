package rule

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
)

// Sync reconciles valid selected sources and prunes selected missing membership before routing validation.
func (s *Service) Sync(ctx context.Context, request SyncRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	selection, err := guidance.ParseRuleSelection(request.Path)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadRules(ctx, LoadRequest{
		Selection:  request.Selection,
		Scan:       true,
		ScanPrefix: selection.Prefix,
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
		source.CategoryRules,
		snapshot.Snapshot,
		source.Selection{Prefix: selection.Prefix},
	)
	conflicts = append(conflicts, problemConflicts(reconciled.Problems)...)
	conflicts = append(conflicts, validateSources(snapshot.Manifest, reconciled.Sources)...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	edited := source.MembershipResult{}
	if len(reconciled.Removals) > 0 || len(reconciled.Additions) > 0 {
		edited, err = s.editor.EditMembership(snapshot.ManifestSnapshot.Data, source.CategoryRules, source.MembershipEdit{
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
	routingConflicts, routingActions := s.planner.Plan(initialize.RoutingInput{
		Agents: snapshot.Agents,
		Router: snapshot.Router,
		Mode:   snapshot.Manifest.Router,
		Plan:   buildRoutingPlan(snapshot.Manifest, reconciled.Sources),
		Policy: snapshot.Manifest.Markdown,
	})
	if len(routingConflicts) > 0 {
		return conflictReport(request.DryRun, routingConflicts), nil
	}
	actions := make([]change.Action, 0, 1+len(routingActions))
	if edited.Changed {
		actions = append(actions, change.ReplaceAction(manifestName, edited.Data, snapshot.ManifestSnapshot))
	}
	actions = append(actions, routingActions...)
	return s.finish(ctx, snapshot.Root, request.DryRun, actions)
}
