package skill

import (
	"bytes"
	"io/fs"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type updateEntryState struct {
	entry          harness.SkillEntry
	lockEntry      skilldomain.LockEntry
	resolvedCommit string
	validated      validatedPayload
	target         harness.ResourcePath
	targetIndex    int
	files          map[string]change.TreeEntry
	hasUpdate      bool
	pending        bool
}

func (s *Service) buildUpdatePlan(
	snapshot Snapshot,
	inspection InstallInspectResult,
	states []updateEntryState,
) (change.Plan, []diagnostic.Diagnostic, error) {
	missingDirs := make(map[string]bool)
	creates := make([]change.Action, 0)
	removes := make([]change.Action, 0)
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, state := range states {
		if !state.hasUpdate {
			continue
		}
		targetState := inspection.Targets[state.targetIndex]
		targetCreates, targetRemoves, targetConflicts := updateTargetActions(state, targetState, missingDirs)
		creates = append(creates, targetCreates...)
		removes = append(removes, targetRemoves...)
		conflicts = append(conflicts, targetConflicts...)
	}
	if len(conflicts) > 0 {
		return change.Plan{}, conflicts, nil
	}
	lock := snapshot.Lock.Lock
	for _, state := range states {
		if !state.hasUpdate {
			continue
		}
		next, lockConflicts := skilldomain.UpdateRemoteLock(
			lock, state.entry, state.resolvedCommit, state.validated.Digest,
		)
		if len(lockConflicts) > 0 {
			conflicts = append(conflicts, lockConflicts...)
			continue
		}
		lock = next
	}
	if len(conflicts) > 0 {
		return change.Plan{}, conflicts, nil
	}
	lockBytes, err := s.codec.Encode(lock)
	if err != nil {
		return change.Plan{}, nil, err
	}
	receipt := inspection.Ownership.Receipt
	entries := append([]skilldomain.OwnershipEntry(nil), receipt.Entries...)
	receiptChanged := false
	for _, state := range states {
		if !state.hasUpdate {
			continue
		}
		desired, desiredErr := updateOwnershipEntry(state)
		if desiredErr != nil {
			return change.Plan{}, nil, desiredErr
		}
		index := ownershipEntryIndex(entries, state.entry.Scope, state.entry.ID)
		if index < 0 {
			conflicts = append(conflicts, conflict(
				codeOwnershipMismatch, inspection.Ownership.Path, messageOwnershipMismatch, fixOwnership,
			))
			continue
		}
		if ownershipEntryMatches(entries[index], desired) {
			continue
		}
		entries[index] = desired
		receiptChanged = true
	}
	if len(conflicts) > 0 {
		return change.Plan{}, conflicts, nil
	}
	actions := make([]change.Action, 0)
	for _, directory := range sortedMissingDirectories(missingDirs) {
		actions = append(actions, change.DirectoryAction(directory))
	}
	sort.SliceStable(creates, func(i, j int) bool { return creates[i].Path < creates[j].Path })
	sort.SliceStable(removes, func(i, j int) bool { return removes[i].Path < removes[j].Path })
	actions = append(actions, creates...)
	actions = append(actions, removes...)
	actions = append(actions, lockAction(snapshot.LockSnapshot, lockBytes))
	if !receiptChanged {
		return change.Plan{Actions: actions}, nil, nil
	}
	receipt.Entries = entries
	receiptBytes, err := s.installStore.EncodeOwnership(skilldomain.SortOwnership(receipt))
	if err != nil {
		return change.Plan{}, nil, err
	}
	actions = append(actions, change.ReplaceAction(
		inspection.Ownership.Path, receiptBytes, inspection.Ownership.Snapshot,
	))
	return change.Plan{Actions: actions}, nil, nil
}

func updateTargetActions(
	state updateEntryState,
	targetState TargetInspection,
	missingDirs map[string]bool,
) ([]change.Action, []change.Action, []diagnostic.Diagnostic) {
	targetPath := string(state.target)
	expectedFiles := make(map[string]skilldomain.PayloadFile, len(state.validated.Files))
	expectedOrdered := append([]skilldomain.PayloadFile(nil), state.validated.Files...)
	sort.Slice(expectedOrdered, func(i, j int) bool { return expectedOrdered[i].Path < expectedOrdered[j].Path })
	newFileLower := make(map[string]string, len(expectedOrdered))
	newDirs := make(map[string]bool)
	newDirLower := make(map[string]string)
	for _, file := range expectedOrdered {
		expectedFiles[file.Path] = file
		newFileLower[strings.ToLower(file.Path)] = file.Path
		for _, parent := range parentSegments(file.Path) {
			newDirs[parent] = true
			newDirLower[strings.ToLower(parent)] = parent
		}
	}
	existingDirs := make(map[string]bool)
	existingDirLower := make(map[string]string)
	conflicts := append([]diagnostic.Diagnostic(nil), targetState.Findings...)
	for _, existing := range targetState.Tree.Entries {
		if existing.Kind == change.TreeDirectory {
			existingDirs[existing.Path] = true
			existingDirLower[strings.ToLower(existing.Path)] = existing.Path
			continue
		}
		if _, collides := newFileLower[strings.ToLower(existing.Path)]; collides && existing.Kind != change.TreeRegular {
			conflicts = append(conflicts, updateTargetConflict(targetPath, existing.Path))
		}
	}
	for _, existing := range targetState.Tree.Entries {
		lower := strings.ToLower(existing.Path)
		if existing.Kind == change.TreeDirectory {
			if _, collides := newFileLower[lower]; collides {
				conflicts = append(conflicts, updateTargetConflict(targetPath, existing.Path))
			}
			if planned, collides := newDirLower[lower]; collides && planned != existing.Path {
				conflicts = append(conflicts, updateTargetConflict(targetPath, existing.Path))
			}
			continue
		}
		if existing.Kind != change.TreeRegular {
			continue
		}
		if planned, collides := newFileLower[lower]; collides && planned != existing.Path {
			conflicts = append(conflicts, updateTargetConflict(targetPath, existing.Path))
		}
		if _, collides := newDirLower[lower]; collides {
			conflicts = append(conflicts, updateTargetConflict(targetPath, existing.Path))
		}
	}
	for directory := range newDirs {
		if existingDirs[directory] {
			continue
		}
		if _, exists := existingDirLower[strings.ToLower(directory)]; exists {
			continue
		}
		missingDirs[targetPath+"/"+directory] = true
	}
	creates := make([]change.Action, 0, len(expectedOrdered))
	for _, file := range expectedOrdered {
		path := targetPath + "/" + file.Path
		existing, exists := state.files[file.Path]
		if !exists {
			action := change.CreateAction(path, file.Content)
			action.Mode = updateFileMode(file.Executable)
			creates = append(creates, action)
			continue
		}
		if treeEntryExecutable(existing) == file.Executable && bytes.Equal(existing.Data, file.Content) {
			continue
		}
		action := change.ReplaceAction(path, file.Content, existingSnapshot(existing))
		action.Mode = updateFileMode(file.Executable)
		creates = append(creates, action)
	}
	oldNames := make([]string, 0, len(state.files))
	for name := range state.files {
		oldNames = append(oldNames, name)
	}
	sort.Strings(oldNames)
	removes := make([]change.Action, 0)
	for _, name := range oldNames {
		if _, kept := expectedFiles[name]; kept {
			continue
		}
		existing := state.files[name]
		removes = append(removes, change.RemoveAction(targetPath+"/"+name, existingSnapshot(existing)))
	}
	return creates, removes, conflicts
}

func updateFileMode(executable bool) fs.FileMode {
	if executable {
		return change.FileModeExecutable
	}
	return change.FileModeRegular
}

func updateTargetConflict(targetPath, relative string) diagnostic.Diagnostic {
	path := targetPath
	if relative != "" {
		path = path + "/" + relative
	}
	return conflict(codeUpdateTarget, path, messageUpdateTarget, fixUpdateTarget)
}

func updateOwnershipEntry(state updateEntryState) (skilldomain.OwnershipEntry, error) {
	declaration, err := skilldomain.DeclarationSHA256(state.entry)
	if err != nil {
		return skilldomain.OwnershipEntry{}, err
	}
	files := make([]string, 0, len(state.validated.Files))
	for _, file := range state.validated.Files {
		files = append(files, file.Path)
	}
	sort.Strings(files)
	return skilldomain.OwnershipEntry{
		Scope:             state.entry.Scope,
		ID:                state.entry.ID,
		Target:            state.target,
		DeclarationSHA256: declaration,
		ContentSHA256:     state.validated.Digest,
		Files:             files,
	}, nil
}
