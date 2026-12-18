package skill

import (
	"context"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Remove unregisters one selected declaration, its lock record and unchanged owned remote payload.
func (s *Service) Remove(ctx context.Context, request RemoveRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	scope, id, err := parseSkillKey(request.Key)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := skillConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	entry, ok := findManifestEntry(snapshot.Manifest, scope, id)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRemoveSelection, manifestName, messageRemoveSelection, fixRemoveSelection),
		}), nil
	}
	if entry.Source.Kind == harness.SkillSourceLocal {
		return s.removeLocal(ctx, request, snapshot, entry)
	}
	return s.removeRemote(ctx, request, snapshot, entry)
}

func (s *Service) removeLocal(ctx context.Context, request RemoveRequest, snapshot Snapshot, entry harness.SkillEntry) (change.Report, error) {
	edit, err := s.editor.DeleteEntry(snapshot.ManifestSnapshot.Data, entry.Scope, entry.ID)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	actions := []change.Action{
		change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot),
	}
	if snapshot.Lock.Present {
		lock, removed, lockConflicts := skilldomain.RemoveLockEntry(snapshot.Lock.Lock, entry.Scope, entry.ID)
		if len(lockConflicts) > 0 {
			return conflictReport(request.DryRun, lockConflicts), nil
		}
		if removed {
			lockBytes, encodeErr := s.codec.Encode(lock)
			if encodeErr != nil {
				return change.Report{}, encodeErr
			}
			actions = append(actions, lockAction(snapshot.LockSnapshot, lockBytes))
		}
	}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: actions})
}

func (s *Service) removeRemote(ctx context.Context, request RemoveRequest, snapshot Snapshot, entry harness.SkillEntry) (change.Report, error) {
	if !snapshot.Lock.Present || !snapshot.Lock.Valid {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRemoveBlocked, lockName, messageRemoveBlocked, fixRemoveBlocked),
		}), nil
	}
	lockEntry, _, ok := findLockEntry(snapshot.Lock.Lock, entry.Scope, entry.ID)
	if !ok || lockEntry.Source.Type != harness.SkillSourceGit ||
		!skilldomain.CommitID(lockEntry.Source.ResolvedCommit) || !skilldomain.DeclarationMatches(entry, lockEntry) {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRemoveBlocked, lockName, messageRemoveBlocked, fixRemoveBlocked),
		}), nil
	}
	target, ok := snapshot.Manifest.Locations.Skills.DestinationPath(entry)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRemoveBlocked, manifestName, messageRemoveBlocked, fixRemoveBlocked),
		}), nil
	}
	inspection, err := s.installStore.InspectInstall(ctx, InstallInspectRequest{
		Selection: request.Selection,
		Manifest:  snapshot.Manifest,
		Targets:   []harness.ResourcePath{target},
	})
	if err != nil {
		return change.Report{}, err
	}
	files, targetConflicts, err := validateCurrentOwnedTarget(
		snapshot.Root, target, inspection.Targets[0], inspection.Ownership, entry, lockEntry,
	)
	if err != nil {
		return change.Report{}, err
	}
	if len(targetConflicts) > 0 {
		return conflictReport(request.DryRun, targetConflicts), nil
	}
	edit, err := s.editor.DeleteEntry(snapshot.ManifestSnapshot.Data, entry.Scope, entry.ID)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	lock, removed, lockConflicts := skilldomain.RemoveLockEntry(snapshot.Lock.Lock, entry.Scope, entry.ID)
	if len(lockConflicts) > 0 {
		return conflictReport(request.DryRun, lockConflicts), nil
	}
	if !removed {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeRemoveBlocked, lockName, messageRemoveBlocked, fixRemoveBlocked),
		}), nil
	}
	lockBytes, err := s.codec.Encode(lock)
	if err != nil {
		return change.Report{}, err
	}
	receipt, receiptConflicts, err := removeOwnershipEntry(inspection.Ownership, entry)
	if err != nil {
		return change.Report{}, err
	}
	if len(receiptConflicts) > 0 {
		return conflictReport(request.DryRun, receiptConflicts), nil
	}
	receiptBytes, err := s.installStore.EncodeOwnership(receipt)
	if err != nil {
		return change.Report{}, err
	}
	actions := make([]change.Action, 0, len(files))
	for _, file := range sortedReceiptFiles(inspection.Ownership, entry) {
		existing, exists := files[file]
		if !exists {
			continue
		}
		actions = append(actions, change.RemoveAction(string(target)+"/"+file, existingSnapshot(existing)))
	}
	sort.SliceStable(actions, func(i, j int) bool { return actions[i].Path < actions[j].Path })
	actions = append(actions, change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot))
	actions = append(actions, lockAction(snapshot.LockSnapshot, lockBytes))
	actions = append(actions, change.ReplaceAction(inspection.Ownership.Path, receiptBytes, inspection.Ownership.Snapshot))
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: actions})
}

func removeOwnershipEntry(ownership OwnershipInspection, entry harness.SkillEntry) (skilldomain.Ownership, []diagnostic.Diagnostic, error) {
	receipt := ownership.Receipt
	entries := make([]skilldomain.OwnershipEntry, 0, len(receipt.Entries))
	removed := false
	for _, existing := range receipt.Entries {
		if existing.Scope == entry.Scope && existing.ID == entry.ID {
			if removed {
				return skilldomain.Ownership{}, []diagnostic.Diagnostic{
					conflict(codeRemoveBlocked, ownership.Path, messageRemoveBlocked, fixRemoveBlocked),
				}, nil
			}
			removed = true
			continue
		}
		entries = append(entries, existing)
	}
	if !removed {
		return skilldomain.Ownership{}, []diagnostic.Diagnostic{
			conflict(codeRemoveBlocked, ownership.Path, messageRemoveBlocked, fixRemoveBlocked),
		}, nil
	}
	receipt.Entries = entries
	return skilldomain.SortOwnership(receipt), nil, nil
}

func sortedReceiptFiles(ownership OwnershipInspection, entry harness.SkillEntry) []string {
	index := ownershipEntryIndex(ownership.Receipt.Entries, entry.Scope, entry.ID)
	if index < 0 {
		return nil
	}
	files := append([]string(nil), ownership.Receipt.Entries[index].Files...)
	sort.Strings(files)
	return files
}
