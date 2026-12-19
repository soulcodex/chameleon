package skill

import (
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type plannedEntry struct {
	entry  harness.SkillEntry
	target harness.ResourcePath
}

func installDirectoryPlan(inspection InstallInspectResult, validated []validatedPayload, planned []plannedEntry) (map[string]bool, []diagnostic.Diagnostic) {
	missing := make(map[string]bool)
	conflicts := make([]diagnostic.Diagnostic, 0)
	for index, item := range planned {
		targetState := inspection.Targets[index]
		conflicts = append(conflicts, targetState.Findings...)
		targetPath := string(item.target)
		for _, directory := range targetState.MissingDirectories {
			missing[directory] = true
		}
		existingDirs := make(map[string]bool)
		existingLower := make(map[string]string)
		existingConflict := false
		if targetState.Tree.Exists && targetState.Tree.Directory {
			for _, existing := range targetState.Tree.Entries {
				if existing.Kind != change.TreeDirectory {
					existingConflict = true
					continue
				}
				existingDirs[existing.Path] = true
				existingLower[strings.ToLower(existing.Path)] = existing.Path
			}
		}
		if existingConflict {
			conflicts = append(conflicts, conflict(
				codeInstallTargetExists, targetPath, messageInstallTarget, fixInstallTarget,
			))
		}
		plannedFiles := make(map[string]string)
		plannedDirs := make(map[string]string)
		for _, file := range validated[index].Files {
			plannedFiles[strings.ToLower(file.Path)] = file.Path
			parents := parentSegments(file.Path)
			for _, parent := range parents {
				plannedDirs[strings.ToLower(parent)] = parent
				if existingDirs[parent] {
					continue
				}
				lowerParent := strings.ToLower(parent)
				if existing, exists := existingLower[lowerParent]; exists {
					if existing != parent {
						conflicts = append(conflicts, conflict(
							codeInstallTargetCollision, targetPath, messageInstallTargetCase, fixInstallTargetCase,
						))
					}
					continue
				}
				missing[targetPath+"/"+parent] = true
			}
		}
		for lower, exact := range existingLower {
			if _, collides := plannedFiles[lower]; collides {
				conflicts = append(conflicts, conflict(
					codeInstallTargetCollision, targetPath, messageInstallTargetCase, fixInstallTargetCase,
				))
				continue
			}
			if planned, collides := plannedDirs[lower]; collides && planned != exact {
				conflicts = append(conflicts, conflict(
					codeInstallTargetCollision, targetPath, messageInstallTargetCase, fixInstallTargetCase,
				))
			}
		}
	}
	return missing, conflicts
}

func parentSegments(payloadPath string) []string {
	segments := strings.Split(payloadPath, "/")
	parents := make([]string, 0, len(segments)-1)
	for index := 1; index < len(segments); index++ {
		parents = append(parents, strings.Join(segments[:index], "/"))
	}
	return parents
}

func sortedMissingDirectories(missing map[string]bool) []string {
	directories := make([]string, 0, len(missing))
	for directory := range missing {
		directories = append(directories, directory)
	}
	sort.Slice(directories, func(i, j int) bool {
		leftDepth := strings.Count(directories[i], "/")
		rightDepth := strings.Count(directories[j], "/")
		if leftDepth != rightDepth {
			return leftDepth < rightDepth
		}
		return directories[i] < directories[j]
	})
	return directories
}

func receiptConflicts(ownership OwnershipInspection, root string) []diagnostic.Diagnostic {
	if len(ownership.Findings) > 0 {
		return append([]diagnostic.Diagnostic(nil), ownership.Findings...)
	}
	if ownership.Present && !ownership.Valid {
		return []diagnostic.Diagnostic{conflict(
			codeOwnershipMismatch, ownership.Path, messageOwnershipMismatch, fixOwnership,
		)}
	}
	if ownership.Present && ownership.Receipt.Root != root {
		return []diagnostic.Diagnostic{conflict(
			codeOwnershipRootMismatch, ownership.Path, messageOwnershipRoot, fixOwnership,
		)}
	}
	return nil
}
