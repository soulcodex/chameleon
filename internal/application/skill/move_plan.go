package skill

import (
	"context"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

func (s *Service) planMove(
	ctx context.Context,
	request MoveRequest,
	snapshot Snapshot,
	previous harness.SkillEntry,
	next harness.SkillEntry,
	lockEntry skilldomain.LockEntry,
	oldTarget harness.ResourcePath,
	newTarget harness.ResourcePath,
	inspection InstallInspectResult,
) (change.Report, error) {
	edit, err := s.editor.MoveEntry(snapshot.ManifestSnapshot.Data, previous.Scope, previous.ID, next)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	movedLock, lockConflicts := skilldomain.RelocateLockEntry(snapshot.Lock.Lock, previous, next)
	if len(lockConflicts) > 0 {
		return conflictReport(request.DryRun, lockConflicts), nil
	}
	lockBytes, err := s.codec.Encode(movedLock)
	if err != nil {
		return change.Report{}, err
	}
	actions := make([]change.Action, 0)
	if oldTarget != newTarget {
		missing := moveMissingDirectories(inspection.Targets[1], newTarget)
		for _, directory := range sortedMissingDirectories(missing) {
			actions = append(actions, change.DirectoryAction(directory))
		}
		actions = append(actions, change.RenameAction(
			string(oldTarget), string(newTarget), inspection.Targets[0].Tree,
		))
	}
	actions = append(actions, change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot))
	actions = append(actions, lockAction(snapshot.LockSnapshot, lockBytes))
	if previous.Source.Kind == harness.SkillSourceGit {
		receipt, receiptConflicts, receiptErr := moveOwnershipReceipt(
			inspection.Ownership, snapshot.Root, previous, next, newTarget, lockEntry,
		)
		if receiptErr != nil {
			return change.Report{}, receiptErr
		}
		if len(receiptConflicts) > 0 {
			return conflictReport(request.DryRun, receiptConflicts), nil
		}
		receiptBytes, encodeErr := s.installStore.EncodeOwnership(receipt)
		if encodeErr != nil {
			return change.Report{}, encodeErr
		}
		actions = append(actions, change.ReplaceAction(
			inspection.Ownership.Path, receiptBytes, inspection.Ownership.Snapshot,
		))
	}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: actions})
}

func moveMissingDirectories(state TargetInspection, target harness.ResourcePath) map[string]bool {
	missing := make(map[string]bool)
	targetText := string(target)
	for _, directory := range state.MissingDirectories {
		if directory == targetText || !strings.HasPrefix(targetText, directory+"/") {
			continue
		}
		missing[directory] = true
	}
	return missing
}

func moveOwnershipReceipt(
	ownership OwnershipInspection,
	root string,
	previous harness.SkillEntry,
	next harness.SkillEntry,
	target harness.ResourcePath,
	lockEntry skilldomain.LockEntry,
) (skilldomain.Ownership, []diagnostic.Diagnostic, error) {
	if conflicts := receiptConflicts(ownership, root); len(conflicts) > 0 {
		return skilldomain.Ownership{}, conflicts, nil
	}
	if !ownership.Present || !ownership.Valid {
		return skilldomain.Ownership{}, []diagnostic.Diagnostic{conflict(
			codeOwnershipMismatch, ownership.Path, messageOwnershipMismatch, fixOwnership,
		)}, nil
	}
	oldIndex := ownershipEntryIndex(ownership.Receipt.Entries, previous.Scope, previous.ID)
	if oldIndex < 0 {
		return skilldomain.Ownership{}, []diagnostic.Diagnostic{conflict(
			codeOwnershipMismatch, ownership.Path, messageOwnershipMismatch, fixOwnership,
		)}, nil
	}
	for index, entry := range ownership.Receipt.Entries {
		if index == oldIndex {
			continue
		}
		if entry.Scope == next.Scope && entry.ID == next.ID {
			return skilldomain.Ownership{}, []diagnostic.Diagnostic{conflict(
				codeOwnershipMismatch, ownership.Path, messageOwnershipMismatch, fixOwnership,
			)}, nil
		}
	}
	declaration, err := skilldomain.DeclarationSHA256(next)
	if err != nil {
		return skilldomain.Ownership{}, nil, err
	}
	old := ownership.Receipt.Entries[oldIndex]
	files := append([]string(nil), old.Files...)
	sort.Strings(files)
	desired := skilldomain.OwnershipEntry{
		Scope:             next.Scope,
		ID:                next.ID,
		Target:            target,
		DeclarationSHA256: declaration,
		ContentSHA256:     lockEntry.ContentSHA256,
		Files:             files,
	}
	entries := append([]skilldomain.OwnershipEntry(nil), ownership.Receipt.Entries...)
	entries[oldIndex] = desired
	receipt := ownership.Receipt
	receipt.Entries = entries
	return skilldomain.SortOwnership(receipt), nil, nil
}
