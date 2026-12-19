package skill

import (
	"bytes"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type restoreItem struct {
	entry     harness.SkillEntry
	lock      skilldomain.LockEntry
	target    harness.ResourcePath
	validated validatedPayload
}

type restoreTargetPlan struct {
	item         restoreItem
	missingFiles []skilldomain.PayloadFile
	presentCount int
	missingCount int
}

func (p restoreTargetPlan) complete() bool {
	return p.missingCount == 0
}

func (p restoreTargetPlan) partial() bool {
	return p.missingCount > 0 && p.presentCount > 0
}

func buildRestoreTargetPlans(inspection InstallInspectResult, items []restoreItem) ([]restoreTargetPlan, map[string]bool, []diagnostic.Diagnostic) {
	plans := make([]restoreTargetPlan, 0, len(items))
	missingDirs := make(map[string]bool)
	conflicts := make([]diagnostic.Diagnostic, 0)
	for index, item := range items {
		targetState := inspection.Targets[index]
		conflicts = append(conflicts, targetState.Findings...)
		targetPath := string(item.target)
		for _, directory := range targetState.MissingDirectories {
			missingDirs[directory] = true
		}
		expected := make(map[string]skilldomain.PayloadFile, len(item.validated.Files))
		expectedLowerFiles := make(map[string]string, len(item.validated.Files))
		expectedLowerDirs := make(map[string]string)
		for _, file := range item.validated.Files {
			expected[file.Path] = file
			expectedLowerFiles[strings.ToLower(file.Path)] = file.Path
			for _, parent := range parentSegments(file.Path) {
				expectedLowerDirs[strings.ToLower(parent)] = parent
			}
		}
		existingDirs := make(map[string]bool)
		existingLower := make(map[string]string)
		present := make(map[string]bool)
		if targetState.Tree.Exists && targetState.Tree.Directory {
			for _, existing := range targetState.Tree.Entries {
				switch existing.Kind {
				case change.TreeDirectory:
					existingDirs[existing.Path] = true
					existingLower[strings.ToLower(existing.Path)] = existing.Path
					if _, collides := expectedLowerFiles[strings.ToLower(existing.Path)]; collides {
						conflicts = append(conflicts, conflict(
							codeRestoreChanged, targetPath+"/"+existing.Path, messageRestoreChanged, fixRestoreChanged,
						))
					}
					if planned, collides := expectedLowerDirs[strings.ToLower(existing.Path)]; collides && planned != existing.Path {
						conflicts = append(conflicts, conflict(
							codeRestoreChanged, targetPath+"/"+existing.Path, messageRestoreChanged, fixRestoreChanged,
						))
					}
				case change.TreeRegular:
					file, ok := expected[existing.Path]
					if !ok {
						conflicts = append(conflicts, conflict(
							codeRestoreExtra, targetPath+"/"+existing.Path, messageRestoreExtra, fixRestoreExtra,
						))
						continue
					}
					if treeEntryExecutable(existing) != file.Executable || !bytes.Equal(existing.Data, file.Content) {
						conflicts = append(conflicts, conflict(
							codeRestoreChanged, targetPath+"/"+existing.Path, messageRestoreChanged, fixRestoreChanged,
						))
						continue
					}
					present[existing.Path] = true
				default:
					code := codeRestoreExtra
					message := messageRestoreExtra
					fix := fixRestoreExtra
					if _, ok := expected[existing.Path]; ok {
						code = codeRestoreChanged
						message = messageRestoreChanged
						fix = fixRestoreChanged
					}
					conflicts = append(conflicts, conflict(
						code, targetPath+"/"+existing.Path, message, fix,
					))
				}
			}
		}
		plan := restoreTargetPlan{item: item}
		for _, file := range item.validated.Files {
			if present[file.Path] {
				plan.presentCount++
				continue
			}
			plan.missingFiles = append(plan.missingFiles, file)
			plan.missingCount++
			for _, parent := range parentSegments(file.Path) {
				if existingDirs[parent] {
					continue
				}
				lowerParent := strings.ToLower(parent)
				if existing, exists := existingLower[lowerParent]; exists {
					if existing != parent {
						conflicts = append(conflicts, conflict(
							codeRestoreChanged, targetPath+"/"+parent, messageRestoreChanged, fixRestoreChanged,
						))
					}
					continue
				}
				missingDirs[targetPath+"/"+parent] = true
			}
		}
		plans = append(plans, plan)
	}
	return plans, missingDirs, conflicts
}

func restorePayloadActions(plans []restoreTargetPlan) []change.Action {
	actions := make([]change.Action, 0)
	for _, plan := range plans {
		target := string(plan.item.target)
		for _, file := range plan.missingFiles {
			action := change.CreateAction(target+"/"+file.Path, file.Content)
			action.Mode = change.FileModeRegular
			if file.Executable {
				action.Mode = change.FileModeExecutable
			}
			actions = append(actions, action)
		}
	}
	sort.SliceStable(actions, func(i, j int) bool { return actions[i].Path < actions[j].Path })
	return actions
}

func buildRestoreReceipt(ownership OwnershipInspection, root string, plans []restoreTargetPlan) (skilldomain.Ownership, bool, []diagnostic.Diagnostic) {
	receipt := skilldomain.Ownership{
		SchemaVersion: skilldomain.OwnershipSchemaVersion,
		Root:          root,
		Entries:       make([]skilldomain.OwnershipEntry, 0),
	}
	if ownership.Present {
		findings := receiptConflicts(ownership, root)
		if len(findings) > 0 {
			return skilldomain.Ownership{}, false, findings
		}
		receipt = ownership.Receipt
	}
	entries := append([]skilldomain.OwnershipEntry(nil), receipt.Entries...)
	conflicts := make([]diagnostic.Diagnostic, 0)
	changed := false
	for _, plan := range plans {
		if plan.complete() {
			continue
		}
		desired, err := desiredOwnershipEntry(plan)
		if err != nil {
			conflicts = append(conflicts, conflict(
				codeRestoreOwnership, ownership.Path, messageRestoreOwnership, fixRestoreOwnership,
			))
			continue
		}
		index := ownershipEntryIndex(entries, plan.item.entry.Scope, plan.item.entry.ID)
		if plan.partial() {
			if index < 0 || !ownershipEntryMatches(entries[index], desired) {
				conflicts = append(conflicts, conflict(
					codeRestoreOwnership, ownership.Path, messageRestoreOwnership, fixRestoreOwnership,
				))
			}
			continue
		}
		if index >= 0 {
			if ownershipEntryMatches(entries[index], desired) {
				continue
			}
			entries[index] = desired
			changed = true
			continue
		}
		entries = append(entries, desired)
		changed = true
	}
	receipt.Entries = entries
	return skilldomain.SortOwnership(receipt), changed, conflicts
}

func desiredOwnershipEntry(plan restoreTargetPlan) (skilldomain.OwnershipEntry, error) {
	declaration, err := skilldomain.DeclarationSHA256(plan.item.entry)
	if err != nil {
		return skilldomain.OwnershipEntry{}, err
	}
	files := make([]string, 0, len(plan.item.validated.Files))
	for _, file := range plan.item.validated.Files {
		files = append(files, file.Path)
	}
	sort.Strings(files)
	return skilldomain.OwnershipEntry{
		Scope:             plan.item.entry.Scope,
		ID:                plan.item.entry.ID,
		Target:            plan.item.target,
		DeclarationSHA256: declaration,
		ContentSHA256:     plan.item.lock.ContentSHA256,
		Files:             files,
	}, nil
}

func ownershipEntryIndex(entries []skilldomain.OwnershipEntry, scope harness.PortableID, id harness.PortableID) int {
	for index, entry := range entries {
		if entry.Scope == scope && entry.ID == id {
			return index
		}
	}
	return -1
}

func ownershipEntryMatches(entry skilldomain.OwnershipEntry, desired skilldomain.OwnershipEntry) bool {
	if entry.Target != desired.Target || entry.DeclarationSHA256 != desired.DeclarationSHA256 ||
		entry.ContentSHA256 != desired.ContentSHA256 || len(entry.Files) != len(desired.Files) {
		return false
	}
	existingFiles := append([]string(nil), entry.Files...)
	sort.Strings(existingFiles)
	for index := range existingFiles {
		if existingFiles[index] != desired.Files[index] {
			return false
		}
	}
	return true
}
