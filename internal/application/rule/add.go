package rule

import (
	"context"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Add creates one minimal inactive Guidance draft, registers its relative membership and refreshes derived routing.
func (s *Service) Add(ctx context.Context, request AddRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	if request.Format != SourceFormatMarkdown {
		return change.Report{}, ErrUnsupportedFormat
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
	conflicts = append(conflicts, addPreflightConflicts(snapshot, target.RelativePath, string(sourcePath))...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	draft := s.markdown.GuidanceDraft()
	document, parseFindings := s.markdown.Parse(draft, string(sourcePath))
	sources := make([]source.Document, 0, len(snapshot.Entries)+1)
	for _, entry := range snapshot.Entries {
		sources = append(sources, entry.SourceDocument())
	}
	sources = append(sources, source.Document{
		Path: target.RelativePath, Raw: draft, Document: document, Findings: parseFindings,
	})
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
		Add: []harness.RelativePath{target.RelativePath},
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
	actions := make([]change.Action, 0, len(snapshot.Target.MissingDirectories)+3+len(routingActions))
	for _, directory := range snapshot.Target.MissingDirectories {
		actions = append(actions, change.DirectoryAction(directory))
	}
	actions = append(actions,
		change.CreateAction(string(sourcePath), draft),
		change.ReplaceAction(manifestName, edited.Data, snapshot.ManifestSnapshot),
	)
	actions = append(actions, routingActions...)
	return s.finish(ctx, snapshot.Root, request.DryRun, actions)
}

func addPreflightConflicts(snapshot Snapshot, rel harness.RelativePath, sourcePath string) []diagnostic.Diagnostic {
	conflicts := diagnostic.Errors(snapshot.Target.Findings)
	conflicts = append(conflicts, membershipCollisionConflicts(snapshot.Manifest, snapshot.Manifest.Locations.Rules.Entries)...)
	if snapshot.Target.Exists {
		conflicts = append(conflicts, conflict(
			codeTargetExists, sourcePath, messageTargetExists, fixTargetExists,
		))
	}
	for _, entry := range snapshot.Manifest.Locations.Rules.Entries {
		switch {
		case entry == rel:
			conflicts = append(conflicts, conflict(
				codeAlreadyRegistered, sourcePath, messageAlreadyRegistered, fixAlreadyRegistered,
			))
		case strings.EqualFold(string(entry), string(rel)):
			conflicts = append(conflicts, conflict(
				codePathCollision, sourcePath, messagePathCollision, fixPathCollision,
			))
		}
	}
	return conflicts
}
