package synchronize

import (
	"crypto/sha256"
	"encoding/hex"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type desiredStage struct {
	files   []RenderedFile
	dirs    []string
	digests map[string]string
	byPath  map[string]RenderedFile
	dirSet  map[string]bool
}

type lowerStagePath struct {
	path   string
	isFile bool
}

func prepareDesired(stageRoot harness.ResourcePath, files []RenderedFile) (desiredStage, []diagnostic.Diagnostic) {
	desired := desiredStage{
		files:   append([]RenderedFile(nil), files...),
		digests: make(map[string]string, len(files)),
		byPath:  make(map[string]RenderedFile, len(files)),
		dirSet:  make(map[string]bool),
		dirs:    make([]string, 0),
	}
	sort.Slice(desired.files, func(i, j int) bool { return desired.files[i].Path < desired.files[j].Path })
	conflicts := make([]diagnostic.Diagnostic, 0)
	lower := make(map[string]lowerStagePath, len(files))
	for _, file := range desired.files {
		if !validStagePath(file.Path) {
			conflicts = append(conflicts, stageCollision(string(stageRoot)+"/"+file.Path))
			continue
		}
		if _, duplicate := desired.byPath[file.Path]; duplicate {
			conflicts = append(conflicts, stageCollision(string(stageRoot)+"/"+file.Path))
			continue
		}
		if !addLowerStagePath(lower, file.Path, true) {
			conflicts = append(conflicts, stageCollision(string(stageRoot)+"/"+file.Path))
			continue
		}
		segments := strings.Split(file.Path, "/")
		for index := 1; index < len(segments); index++ {
			directory := strings.Join(segments[:index], "/")
			if !addLowerStagePath(lower, directory, false) {
				conflicts = append(conflicts, stageCollision(string(stageRoot)+"/"+directory))
				break
			}
			if !desired.dirSet[directory] {
				desired.dirSet[directory] = true
				desired.dirs = append(desired.dirs, directory)
			}
		}
		desired.byPath[file.Path] = file
		desired.digests[file.Path] = sha256Hex(file.Data)
	}
	checkStagePrefixCollisions(stageRoot, lower, &conflicts)
	sort.Strings(desired.dirs)
	if len(conflicts) > 0 {
		return desiredStage{}, conflicts
	}
	return desired, nil
}

func addLowerStagePath(paths map[string]lowerStagePath, path string, file bool) bool {
	key := strings.ToLower(path)
	if existing, ok := paths[key]; ok {
		return existing.path == path && existing.isFile == file
	}
	paths[key] = lowerStagePath{path: path, isFile: file}
	return true
}

func checkStagePrefixCollisions(
	stageRoot harness.ResourcePath,
	lower map[string]lowerStagePath,
	conflicts *[]diagnostic.Diagnostic,
) {
	for _, entry := range lower {
		if !entry.isFile {
			continue
		}
		prefix := strings.ToLower(entry.path) + "/"
		for key := range lower {
			if strings.HasPrefix(key, prefix) {
				*conflicts = append(*conflicts, stageCollision(string(stageRoot)+"/"+entry.path))
				return
			}
		}
	}
}

func stageCollision(path string) diagnostic.Diagnostic {
	return syncConflict(codeStageCollision, path, messageStageCollision, fixStageCollision)
}

func inspectExistingStage(
	snapshot Snapshot,
) (stageReceipt, bool, map[string]change.TreeEntry, []diagnostic.Diagnostic, error) {
	stage := snapshot.Stage
	entries := make(map[string]change.TreeEntry)
	conflicts := make([]diagnostic.Diagnostic, 0)
	if !stage.Tree.Exists {
		if stage.Receipt.Exists {
			conflicts = append(conflicts, syncConflict(
				codeStageReceipt, string(stage.ReceiptPath), messageStageReceipt, fixStageReceipt,
			))
		}
		return stageReceipt{}, false, entries, conflicts, nil
	}
	if !stage.Tree.Directory {
		conflicts = append(conflicts, syncConflict(
			codeStageNotDirectory, string(stage.Path), messageStageNotDirectory, fixStageNotDirectory,
		))
		return stageReceipt{}, false, entries, conflicts, nil
	}
	for _, entry := range stage.Tree.Entries {
		entries[entry.Path] = entry
	}
	if !stage.Receipt.Exists || !stage.Receipt.Regular {
		conflicts = append(conflicts, syncConflict(
			codeStageReceipt, string(stage.ReceiptPath), messageStageReceipt, fixStageReceipt,
		))
		return stageReceipt{}, false, entries, conflicts, nil
	}
	receipt, findings, err := decodeStageReceipt(stage.Receipt.Data, string(stage.ReceiptPath))
	if err != nil {
		return stageReceipt{}, false, entries, nil, err
	}
	if len(findings) > 0 {
		return stageReceipt{}, false, entries, findings, nil
	}
	conflicts = append(conflicts, verifyExistingStageEntries(stage, receipt, entries)...)
	if len(conflicts) > 0 {
		return stageReceipt{}, false, entries, conflicts, nil
	}
	return receipt, true, entries, nil, nil
}

func verifyExistingStageEntries(
	stage StageSnapshot,
	receipt stageReceipt,
	entries map[string]change.TreeEntry,
) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	if stage.Tree.Mode.Perm() != receipt.RootMode {
		conflicts = append(conflicts, syncConflict(
			codeStageChanged, string(stage.Path), messageStageChanged, fixStageChanged,
		))
	}
	if stage.Receipt.Mode.Perm() != receipt.ReceiptMode {
		conflicts = append(conflicts, syncConflict(
			codeStageChanged, string(stage.ReceiptPath), messageStageChanged, fixStageChanged,
		))
	}
	files := make(map[string]receiptFile, len(receipt.Files))
	for _, file := range receipt.Files {
		files[file.Path] = file
	}
	directories := make(map[string]receiptDirectory, len(receipt.Directories))
	for _, directory := range receipt.Directories {
		directories[directory.Path] = directory
	}
	receiptSeen := false
	for _, entry := range stage.Tree.Entries {
		fullPath := string(stage.Path) + "/" + entry.Path
		if entry.Path == stageReceiptFileName {
			receiptSeen = true
			if entry.Kind != change.TreeRegular {
				conflicts = append(conflicts, syncConflict(
					codeStageReceipt, string(stage.ReceiptPath), messageStageReceipt, fixStageReceipt,
				))
			}
			continue
		}
		switch entry.Kind {
		case change.TreeDirectory:
			directory, owned := directories[entry.Path]
			if !owned {
				conflicts = append(conflicts, syncConflict(
					codeStageUnknownData, fullPath, messageStageUnknownData, fixStageUnknownData,
				))
				continue
			}
			if entry.Mode.Perm() != directory.Mode {
				conflicts = append(conflicts, syncConflict(
					codeStageChanged, fullPath, messageStageChanged, fixStageChanged,
				))
			}
		case change.TreeRegular:
			file, owned := files[entry.Path]
			if !owned {
				conflicts = append(conflicts, syncConflict(
					codeStageUnknownData, fullPath, messageStageUnknownData, fixStageUnknownData,
				))
				continue
			}
			if sha256Hex(entry.Data) != file.SHA256 || entry.Mode.Perm() != file.Mode {
				conflicts = append(conflicts, syncConflict(
					codeStageChanged, fullPath, messageStageChanged, fixStageChanged,
				))
			}
		default:
			conflicts = append(conflicts, syncConflict(
				codeStageUnknownData, fullPath, messageStageUnknownData, fixStageUnknownData,
			))
		}
	}
	if !receiptSeen {
		conflicts = append(conflicts, syncConflict(
			codeStageReceipt, string(stage.ReceiptPath), messageStageReceipt, fixStageReceipt,
		))
	}
	for path := range files {
		entry, ok := entries[path]
		if !ok || entry.Kind != change.TreeRegular {
			conflicts = append(conflicts, syncConflict(
				codeStageChanged, string(stage.Path)+"/"+path, messageStageChanged, fixStageChanged,
			))
		}
	}
	for directory := range directories {
		entry, ok := entries[directory]
		if !ok || entry.Kind != change.TreeDirectory {
			conflicts = append(conflicts, syncConflict(
				codeStageChanged, string(stage.Path)+"/"+directory, messageStageChanged, fixStageChanged,
			))
		}
	}
	return conflicts
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
