package rule

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Delete removes exactly one registered regular selected rule source and its membership.
func (s *Service) Delete(ctx context.Context, request DeleteRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	target, err := guidance.ParseRuleTarget(request.Name, request.Path)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadRules(ctx, LoadRequest{
		Selection:     request.Selection,
		InspectTarget: true,
		Target:        target.RelativePath,
	})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	sourcePath := target.SourcePath(snapshot.Manifest.Locations.Rules.Folder)
	conflicts = append(conflicts, deletePreflightConflicts(snapshot, target.RelativePath, string(sourcePath))...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	sources := make([]source.Document, 0, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		if entry.Path == target.RelativePath {
			continue
		}
		sources = append(sources, entry.SourceDocument())
	}
	conflicts = append(conflicts, validateSources(snapshot.Manifest, sources)...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	routingConflicts, routingActions := s.planner.Plan(initialize.RoutingInput{
		Agents: snapshot.Agents,
		Router: snapshot.Router,
		Mode:   snapshot.Manifest.Router,
		Plan:   buildRoutingPlan(snapshot.Manifest, sources),
		Policy: snapshot.Manifest.Markdown,
	})
	if len(routingConflicts) > 0 {
		return conflictReport(request.DryRun, routingConflicts), nil
	}
	edited, err := s.editor.EditMembership(snapshot.ManifestSnapshot.Data, source.CategoryRules, source.MembershipEdit{
		Remove: []harness.RelativePath{target.RelativePath},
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
	actions := make([]change.Action, 0, deleteBaseActionCount+len(routingActions))
	actions = append(actions,
		change.RemoveAction(string(sourcePath), snapshot.Target.Snapshot),
		change.ReplaceAction(manifestName, edited.Data, snapshot.ManifestSnapshot),
	)
	actions = append(actions, routingActions...)
	return s.finish(ctx, snapshot.Root, request.DryRun, actions)
}

func deletePreflightConflicts(snapshot Snapshot, rel harness.RelativePath, sourcePath string) []diagnostic.Diagnostic {
	conflicts := membershipCollisionConflicts(snapshot.Manifest, snapshot.Manifest.Locations.Rules.Entries)
	registered := 0
	for _, entry := range snapshot.Manifest.Locations.Rules.Entries {
		if entry == rel {
			registered++
		}
	}
	if registered != 1 {
		conflicts = append(conflicts, conflict(
			codeNotRegistered, sourcePath, messageNotRegistered, fixNotRegistered,
		))
	}
	targetFindings := diagnostic.Errors(snapshot.Target.Findings)
	if len(targetFindings) > 0 {
		conflicts = append(conflicts, targetFindings...)
		return conflicts
	}
	switch {
	case !snapshot.Target.Exists:
		conflicts = append(conflicts, conflict(
			codeTargetMissing, sourcePath, messageTargetMissing, fixTargetMissing,
		))
	case !snapshot.Target.Regular || !snapshot.Target.Snapshot.Regular:
		conflicts = append(conflicts, conflict(
			codeTargetNotRegular, sourcePath, messageTargetNotRegular, fixTargetNotRegular,
		))
	}
	return conflicts
}
