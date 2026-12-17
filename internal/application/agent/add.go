package agent

import (
	"context"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	agentdomain "github.com/soulcodex/chameleon/internal/domain/agent"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Add creates one minimal inactive Agent draft and registers its relative path membership.
func (s *Service) Add(ctx context.Context, request AddRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	target, err := agentdomain.ParseAddTarget(request.ID)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSources(ctx, source.LoadRequest{
		Selection:     request.Selection,
		Category:      source.CategoryAgents,
		InspectTarget: true,
		Target:        target.RelativePath,
		Scan:          true,
	})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	sourcePath := target.SourcePath(snapshot.Manifest.Locations.Agents.Folder)
	conflicts = append(conflicts, addPreflightConflicts(snapshot, target.RelativePath, string(sourcePath))...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	conflicts = append(conflicts, diagnostic.Errors(snapshot.Scan.Findings)...)
	conflicts = append(conflicts, discoveredIdentityConflicts(snapshot, target.ID)...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	draft := s.markdown.AgentDraft(target.ID)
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
	edited, err := s.editor.EditMembership(snapshot.ManifestSnapshot.Data, source.CategoryAgents, source.MembershipEdit{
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
	actions := make([]change.Action, 0, len(snapshot.Target.MissingDirectories)+addBaseActionCount)
	for _, directory := range snapshot.Target.MissingDirectories {
		actions = append(actions, change.DirectoryAction(directory))
	}
	actions = append(actions,
		change.CreateAction(string(sourcePath), draft),
		change.ReplaceAction(manifestName, edited.Data, snapshot.ManifestSnapshot),
	)
	return s.finish(ctx, snapshot.Root, request.DryRun, actions)
}

func addPreflightConflicts(snapshot source.Snapshot, rel harness.RelativePath, sourcePath string) []diagnostic.Diagnostic {
	conflicts := diagnostic.Errors(snapshot.Target.Findings)
	conflicts = append(conflicts, membershipCollisionConflicts(snapshot.Manifest, snapshot.Manifest.Locations.Agents.Entries)...)
	if snapshot.Target.Exists {
		conflicts = append(conflicts, conflict(
			codeTargetExists, sourcePath, messageTargetExists, fixTargetExists,
		))
	}
	for _, entry := range snapshot.Manifest.Locations.Agents.Entries {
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
