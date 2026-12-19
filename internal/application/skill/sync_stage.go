package skill

import (
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const payloadExecutableBits = 0o111

type stageActual struct {
	kinds map[string]change.TreeEntryKind
	files map[harness.PortableID]map[string]ExistingEntry
}

func inspectStageTree(stage StageInspection, paths skilldomain.ProfileStagePaths) (stageActual, []diagnostic.Diagnostic) {
	actual := stageActual{
		kinds: make(map[string]change.TreeEntryKind),
		files: make(map[harness.PortableID]map[string]ExistingEntry),
	}
	conflicts := append([]diagnostic.Diagnostic(nil), stage.Findings...)
	receiptFindings := receiptConflicts(stage.Receipt, stage.Root)
	if len(receiptFindings) > 0 {
		return actual, append(conflicts, receiptFindings...)
	}
	if stage.Receipt.Present {
		for _, entry := range stage.Receipt.Receipt.Entries {
			if entry.Target != paths.Target(entry.ID) {
				return actual, append(conflicts, conflict(
					codeSyncReceipt, stage.Receipt.Path, messageSyncReceipt, fixSyncReceipt,
				))
			}
		}
	}
	if len(conflicts) > 0 {
		return actual, conflicts
	}
	if stage.ProfileDirectory {
		conflicts = append(conflicts, collectStageTree(stage.Tree, paths, &actual)...)
		if len(conflicts) > 0 {
			return actual, conflicts
		}
	}
	if stage.Receipt.Present {
		conflicts = append(conflicts, verifyStageReceipt(stage.Receipt, actual, paths)...)
		return actual, conflicts
	}
	if hasStageFiles(actual) {
		conflicts = append(conflicts, conflict(
			codeSyncReceipt, stage.Receipt.Path, messageSyncReceipt, fixSyncReceipt,
		))
	}
	return actual, conflicts
}

func collectStageTree(
	tree change.TreeSnapshot,
	paths skilldomain.ProfileStagePaths,
	actual *stageActual,
) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	if !tree.Exists || !tree.Directory {
		return append(conflicts, conflict(
			codeSyncUnknownData, string(paths.ProfileRoot), messageSyncUnknownData, fixSyncUnknownData,
		))
	}
	for _, entry := range tree.Entries {
		fullPath := string(paths.ProfileRoot) + "/" + entry.Path
		switch {
		case entry.Path == skilldomain.OwnershipFileName:
			if entry.Kind != change.TreeRegular {
				conflicts = append(conflicts, conflict(
					codeSyncReceipt, fullPath, messageSyncReceipt, fixSyncReceipt,
				))
			}
		case entry.Path == "skills":
			if entry.Kind != change.TreeDirectory {
				conflicts = append(conflicts, conflict(
					codeSyncUnknownData, fullPath, messageSyncUnknownData, fixSyncUnknownData,
				))
				continue
			}
			actual.kinds[entry.Path] = entry.Kind
		case strings.HasPrefix(entry.Path, "skills/"):
			actual.kinds[entry.Path] = entry.Kind
			if entry.Kind == change.TreeDirectory {
				continue
			}
			if entry.Kind != change.TreeRegular {
				conflicts = append(conflicts, conflict(
					codeSyncUnknownData, fullPath, messageSyncUnknownData, fixSyncUnknownData,
				))
				continue
			}
			rest := strings.TrimPrefix(entry.Path, "skills/")
			segments := strings.SplitN(rest, "/", stagePayloadPathParts)
			if len(segments) != 2 || !harness.ValidPortableID(segments[0]) ||
				!skilldomain.ValidResourcePath(segments[1]) {
				conflicts = append(conflicts, conflict(
					codeSyncUnknownData, fullPath, messageSyncUnknownData, fixSyncUnknownData,
				))
				continue
			}
			id := harness.PortableID(segments[0])
			if actual.files[id] == nil {
				actual.files[id] = make(map[string]ExistingEntry)
			}
			payloadPath := segments[1]
			actual.files[id][payloadPath] = ExistingEntry{
				Path:       payloadPath,
				Kind:       ExistingRegular,
				Executable: entry.Mode.Perm()&payloadExecutableBits != 0,
				Mode:       entry.Mode.Perm(),
				Data:       append([]byte(nil), entry.Data...),
			}
		default:
			conflicts = append(conflicts, conflict(
				codeSyncUnknownData, fullPath, messageSyncUnknownData, fixSyncUnknownData,
			))
		}
	}
	return conflicts
}

func verifyStageReceipt(
	receipt OwnershipInspection,
	actual stageActual,
	paths skilldomain.ProfileStagePaths,
) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	byID := make(map[harness.PortableID]skilldomain.OwnershipEntry, len(receipt.Receipt.Entries))
	for _, entry := range receipt.Receipt.Entries {
		byID[entry.ID] = entry
	}
	for id, files := range actual.files {
		entry, ok := byID[id]
		if !ok {
			conflicts = append(conflicts, conflict(
				codeSyncUnknownData, string(paths.Target(id)), messageSyncUnknownData, fixSyncUnknownData,
			))
			continue
		}
		listed := make(map[string]bool, len(entry.Files))
		for _, file := range entry.Files {
			listed[file] = true
		}
		for filePath := range files {
			if !listed[filePath] {
				conflicts = append(conflicts, conflict(
					codeSyncUnknownData, string(paths.Target(id))+"/"+filePath,
					messageSyncUnknownData, fixSyncUnknownData,
				))
			}
		}
	}
	for _, entry := range receipt.Receipt.Entries {
		target := paths.Target(entry.ID)
		actualFiles := actual.files[entry.ID]
		payloadFiles := make([]skilldomain.PayloadFile, 0, len(entry.Files))
		missing := false
		for _, filePath := range entry.Files {
			existing, ok := actualFiles[filePath]
			if !ok {
				conflicts = append(conflicts, conflict(
					codeSyncStageChanged, string(target)+"/"+filePath,
					messageSyncStageChanged, fixSyncStageChanged,
				))
				missing = true
				continue
			}
			payloadFiles = append(payloadFiles, skilldomain.PayloadFile{
				Path:       filePath,
				Content:    existing.Data,
				Executable: existing.Executable,
			})
		}
		if missing {
			continue
		}
		digest, err := skilldomain.PayloadSHA256(payloadFiles)
		if err != nil || digest != entry.ContentSHA256 {
			conflicts = append(conflicts, conflict(
				codeSyncStageChanged, string(target), messageSyncStageChanged, fixSyncStageChanged,
			))
		}
	}
	return conflicts
}

func hasStageFiles(actual stageActual) bool {
	for _, files := range actual.files {
		if len(files) > 0 {
			return true
		}
	}
	return false
}
