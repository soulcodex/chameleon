package agent

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	agentdomain "github.com/soulcodex/chameleon/internal/domain/agent"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Delete removes exactly one registered regular source resolved by canonical frontmatter id and its membership.
func (s *Service) Delete(ctx context.Context, request DeleteRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := agentdomain.ParseID(request.ID)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSources(ctx, source.LoadRequest{
		Selection: request.Selection,
		Category:  source.CategoryAgents,
	})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	conflicts = append(conflicts, membershipCollisionConflicts(snapshot.Manifest, snapshot.Manifest.Locations.Agents.Entries)...)
	matches := matchingEntries(snapshot.Entries, id)
	switch len(matches) {
	case 0:
		conflicts = append(conflicts, conflict(
			codeNotRegistered, string(snapshot.Manifest.Locations.Agents.Folder), messageNotRegistered, fixNotRegistered,
		))
	case 1:
		conflicts = append(conflicts, deleteTargetConflicts(snapshot, matches[0])...)
	default:
		for _, duplicate := range matches[1:] {
			conflicts = append(conflicts, duplicateIDConflict(snapshot.Manifest, duplicate))
		}
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	target := matches[0]
	sources := make([]source.Document, 0, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		if entry.Path == target.Path {
			continue
		}
		sources = append(sources, entry.SourceDocument())
	}
	conflicts = append(conflicts, validateSources(snapshot.Manifest, sources)...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	edited, err := s.editor.EditMembership(snapshot.ManifestSnapshot.Data, source.CategoryAgents, source.MembershipEdit{
		Remove: []harness.RelativePath{target.Path},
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
	actions := []change.Action{
		change.RemoveAction(harnessPath(snapshot.Manifest, target.Path), target.Snapshot),
		change.ReplaceAction(manifestName, edited.Data, snapshot.ManifestSnapshot),
	}
	return s.finish(ctx, snapshot.Root, request.DryRun, actions)
}

func deleteTargetConflicts(snapshot source.Snapshot, target source.EntrySnapshot) []diagnostic.Diagnostic {
	sourcePath := harnessPath(snapshot.Manifest, target.Path)
	switch {
	case target.Status == source.StatusPresent && target.Snapshot.Regular:
		return nil
	case target.Status == source.StatusMissing:
		return []diagnostic.Diagnostic{conflict(
			codeTargetMissing, sourcePath, messageTargetMissing, fixTargetMissing,
		)}
	default:
		return []diagnostic.Diagnostic{conflict(
			codeTargetNotRegular, sourcePath, messageTargetNotRegular, fixTargetNotRegular,
		)}
	}
}

func duplicateIDConflict(manifest harness.Manifest, entry source.EntrySnapshot) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeDuplicateID,
		harnessPath(manifest, entry.Path),
		entry.Document.Metadata.IDPos,
		messageDuplicateID,
		fixDuplicateID,
	)
}
