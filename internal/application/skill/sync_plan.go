package skill

import (
	"bytes"
	"reflect"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

func (s *Service) buildSyncPlan(
	paths skilldomain.ProfileStagePaths,
	stage StageInspection,
	selected []syncEntry,
) (change.Plan, []diagnostic.Diagnostic, error) {
	actual, conflicts := inspectStageTree(stage, paths)
	if len(conflicts) > 0 {
		return change.Plan{}, conflicts, nil
	}
	desiredByID := make(map[harness.PortableID]syncEntry, len(selected))
	for _, item := range selected {
		desiredByID[item.entry.ID] = item
	}
	creates := make([]change.Action, 0)
	removes := make([]change.Action, 0)
	missingDirs := make(map[string]bool)
	if len(selected) > 0 {
		for _, directory := range stage.MissingDirectories {
			missingDirs[directory] = true
		}
	}
	for _, item := range selected {
		conflicts = append(conflicts, planStagedSkill(item, paths, actual, missingDirs, &creates, &removes)...)
	}
	removeStaleStagedFiles(desiredByID, paths, actual, &removes)
	if len(conflicts) > 0 {
		return change.Plan{}, conflicts, nil
	}
	desiredReceipt := buildStagedReceipt(stage.Root, paths, selected)
	receiptAction, err := s.stagedReceiptAction(stage, paths, desiredReceipt, len(selected) > 0)
	if err != nil {
		return change.Plan{}, nil, err
	}
	actions := make([]change.Action, 0)
	if len(creates) > 0 || len(removes) > 0 || receiptAction != nil {
		for _, directory := range sortedMissingDirectories(missingDirs) {
			if directory == string(paths.StateFolder) {
				actions = append(actions, change.DirectoryAction(directory))
				continue
			}
			actions = append(actions, change.DirectoryActionWithMode(directory, change.DirectoryModePrivate))
		}
	}
	sort.SliceStable(creates, func(i, j int) bool { return creates[i].Path < creates[j].Path })
	sort.SliceStable(removes, func(i, j int) bool { return removes[i].Path < removes[j].Path })
	actions = append(actions, creates...)
	actions = append(actions, removes...)
	if receiptAction != nil {
		actions = append(actions, *receiptAction)
	}
	return change.Plan{Actions: actions}, nil, nil
}

func planStagedSkill(
	item syncEntry,
	paths skilldomain.ProfileStagePaths,
	actual stageActual,
	missingDirs map[string]bool,
	creates *[]change.Action,
	removes *[]change.Action,
) []diagnostic.Diagnostic {
	target := paths.Target(item.entry.ID)
	conflicts := make([]diagnostic.Diagnostic, 0)
	desired := make(map[string]bool, len(item.files))
	for _, file := range item.files {
		desired[file.Path] = true
		relProfile := "skills/" + string(item.entry.ID) + "/" + file.Path
		fullPath := string(target) + "/" + file.Path
		if kind, exists := actual.kinds[relProfile]; exists && kind != change.TreeRegular {
			conflicts = append(conflicts, conflict(
				codeSyncUnknownData, fullPath, messageSyncUnknownData, fixSyncUnknownData,
			))
			continue
		}
		existing, exists := actual.files[item.entry.ID][file.Path]
		if exists {
			if treeEntryExecutable(existing) == file.Executable && bytes.Equal(existing.Data, file.Content) {
				continue
			}
			action := change.ReplaceAction(fullPath, file.Content, existingSnapshot(existing))
			action.Mode = change.DesiredFileMode(file.Executable)
			*creates = append(*creates, action)
			continue
		}
		action := change.CreateAction(fullPath, file.Content)
		action.Mode = change.DesiredFileMode(file.Executable)
		*creates = append(*creates, action)
	}
	for _, filePath := range sortedExistingPaths(actual.files[item.entry.ID]) {
		if desired[filePath] {
			continue
		}
		existing := actual.files[item.entry.ID][filePath]
		*removes = append(*removes, change.RemoveAction(
			string(target)+"/"+filePath, existingSnapshot(existing),
		))
	}
	neededDirs := map[string]bool{
		"skills":                          true,
		"skills/" + string(item.entry.ID): true,
	}
	for _, file := range item.files {
		for _, parent := range parentSegments(file.Path) {
			neededDirs["skills/"+string(item.entry.ID)+"/"+parent] = true
		}
	}
	for relDir := range neededDirs {
		fullDir := string(paths.ProfileRoot) + "/" + relDir
		if kind, exists := actual.kinds[relDir]; exists {
			if kind != change.TreeDirectory {
				conflicts = append(conflicts, conflict(
					codeSyncUnknownData, fullDir, messageSyncUnknownData, fixSyncUnknownData,
				))
			}
			continue
		}
		missingDirs[fullDir] = true
	}
	return conflicts
}

func removeStaleStagedFiles(
	desiredByID map[harness.PortableID]syncEntry,
	paths skilldomain.ProfileStagePaths,
	actual stageActual,
	removes *[]change.Action,
) {
	staleIDs := make([]harness.PortableID, 0)
	for id := range actual.files {
		if _, ok := desiredByID[id]; !ok {
			staleIDs = append(staleIDs, id)
		}
	}
	sort.Slice(staleIDs, func(i, j int) bool { return staleIDs[i] < staleIDs[j] })
	for _, id := range staleIDs {
		if len(actual.files[id]) == 0 {
			continue
		}
		target := paths.Target(id)
		for _, filePath := range sortedExistingPaths(actual.files[id]) {
			existing := actual.files[id][filePath]
			*removes = append(*removes, change.RemoveAction(
				string(target)+"/"+filePath, existingSnapshot(existing),
			))
		}
	}
}

func buildStagedReceipt(
	root string,
	paths skilldomain.ProfileStagePaths,
	selected []syncEntry,
) skilldomain.Ownership {
	receipt := skilldomain.Ownership{
		SchemaVersion: skilldomain.OwnershipSchemaVersion,
		Root:          root,
		Entries:       make([]skilldomain.OwnershipEntry, 0, len(selected)),
	}
	for _, item := range selected {
		files := make([]string, 0, len(item.files))
		for _, file := range item.files {
			files = append(files, file.Path)
		}
		receipt.Entries = append(receipt.Entries, skilldomain.OwnershipEntry{
			Scope:             item.entry.Scope,
			ID:                item.entry.ID,
			Target:            paths.Target(item.entry.ID),
			DeclarationSHA256: item.declaration,
			ContentSHA256:     item.lockEntry.ContentSHA256,
			Files:             files,
		})
	}
	return skilldomain.SortOwnership(receipt)
}

func (s *Service) stagedReceiptAction(
	stage StageInspection,
	paths skilldomain.ProfileStagePaths,
	desired skilldomain.Ownership,
	hasSelected bool,
) (*change.Action, error) {
	if stage.Receipt.Present && ownershipEqual(stage.Receipt.Receipt, desired) {
		return nil, nil
	}
	if !stage.Receipt.Present && !hasSelected {
		return nil, nil
	}
	receiptBytes, err := s.installStore.EncodeOwnership(desired)
	if err != nil {
		return nil, err
	}
	action := change.CreateAction(string(paths.ReceiptPath), receiptBytes)
	if stage.Receipt.Present {
		action = change.ReplaceAction(string(paths.ReceiptPath), receiptBytes, stage.Receipt.Snapshot)
	}
	return &action, nil
}

func ownershipEqual(left, right skilldomain.Ownership) bool {
	return reflect.DeepEqual(skilldomain.SortOwnership(left), skilldomain.SortOwnership(right))
}

func sortedExistingPaths(files map[string]change.TreeEntry) []string {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
