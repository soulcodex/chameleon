package synchronize

import (
	"io/fs"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type priorStagePaths struct {
	byLower map[string]lowerStagePath
}

func planStage(
	snapshot Snapshot,
	rendered []RenderedFile,
	selectedProfile string,
) ([]change.Action, []diagnostic.Diagnostic, error) {
	stageRoot := snapshot.Stage.Path
	desired, desiredConflicts := prepareDesired(stageRoot, rendered)
	if len(desiredConflicts) > 0 {
		return nil, desiredConflicts, nil
	}
	prior, hasPrior, actual, existingConflicts, err := inspectExistingStage(snapshot)
	if err != nil {
		return nil, nil, err
	}
	if len(existingConflicts) > 0 {
		return nil, existingConflicts, nil
	}
	if hasPrior {
		if conflicts := priorDesiredConflicts(stageRoot, prior, desired); len(conflicts) > 0 {
			return nil, conflicts, nil
		}
	}
	receiptDirs := mergeReceiptDirectories(prior, hasPrior, desired.dirs)
	rootMode := change.DirectoryModePrivate
	if hasPrior {
		rootMode = prior.RootMode
	}
	newReceipt := stageReceipt{
		SchemaVersion: stageReceiptSchemaVersion,
		Profile:       selectedProfile,
		RootMode:      rootMode,
		ReceiptMode:   change.FileModeRegular,
		Files:         make([]receiptFile, 0, len(desired.files)),
		Directories:   receiptDirs,
	}
	for _, file := range desired.files {
		newReceipt.Files = append(newReceipt.Files, receiptFile{
			Path:   file.Path,
			SHA256: desired.digests[file.Path],
			Mode:   desiredFileMode(file.Executable),
		})
	}
	receiptBytes, err := encodeStageReceipt(newReceipt)
	if err != nil {
		return nil, nil, err
	}
	actions := make([]change.Action, 0)
	actions = append(actions, missingDirectoryActions(snapshot, receiptDirs, actual)...)
	writes, removes := stageFileActions(snapshot, desired, prior, hasPrior, actual)
	actions = append(actions, writes...)
	actions = append(actions, removes...)
	if action, ok := receiptAction(snapshot, hasPrior, prior, newReceipt, receiptBytes); ok {
		actions = append(actions, action)
	}
	return actions, nil, nil
}

func mergeReceiptDirectories(prior stageReceipt, hasPrior bool, desired []string) []receiptDirectory {
	seen := make(map[string]bool, len(desired))
	merged := make([]receiptDirectory, 0, len(desired))
	if hasPrior {
		for _, directory := range prior.Directories {
			if !seen[directory.Path] {
				seen[directory.Path] = true
				merged = append(merged, directory)
			}
		}
	}
	for _, path := range desired {
		if !seen[path] {
			seen[path] = true
			merged = append(merged, receiptDirectory{Path: path, Mode: change.DirectoryModePrivate})
		}
	}
	sort.Slice(merged, func(i, j int) bool { return merged[i].Path < merged[j].Path })
	return merged
}

func missingDirectoryActions(
	snapshot Snapshot,
	receiptDirs []receiptDirectory,
	actual map[string]change.TreeEntry,
) []change.Action {
	existingDirs := make(map[string]bool, len(actual))
	for path, entry := range actual {
		if entry.Kind == change.TreeDirectory {
			existingDirs[path] = true
		}
	}
	missing := make(map[string]bool)
	for _, directory := range snapshot.Stage.MissingDirectories {
		missing[directory] = true
	}
	for _, directory := range receiptDirs {
		if !existingDirs[directory.Path] {
			missing[string(snapshot.Stage.Path)+"/"+directory.Path] = true
		}
	}
	paths := make([]string, 0, len(missing))
	for path := range missing {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	statePath := string(snapshot.Manifest.Locations.State)
	actions := make([]change.Action, 0, len(paths))
	for _, path := range paths {
		if path == statePath {
			actions = append(actions, change.DirectoryAction(path))
			continue
		}
		actions = append(actions, change.DirectoryActionWithMode(path, change.DirectoryModePrivate))
	}
	return actions
}

func stageFileActions(
	snapshot Snapshot,
	desired desiredStage,
	prior stageReceipt,
	hasPrior bool,
	actual map[string]change.TreeEntry,
) ([]change.Action, []change.Action) {
	priorFiles := make(map[string]receiptFile, len(prior.Files))
	if hasPrior {
		for _, file := range prior.Files {
			priorFiles[file.Path] = file
		}
	}
	writes := make([]change.Action, 0, len(desired.files))
	for _, file := range desired.files {
		fullPath := string(snapshot.Stage.Path) + "/" + file.Path
		expectedMode := desiredFileMode(file.Executable)
		priorFile, owned := priorFiles[file.Path]
		if hasPrior && owned {
			existing := actual[file.Path]
			if desired.digests[file.Path] == priorFile.SHA256 && expectedMode == priorFile.Mode {
				continue
			}
			action := change.ReplaceAction(fullPath, file.Data, treeEntrySnapshot(existing))
			action.Mode = expectedMode
			writes = append(writes, action)
			continue
		}
		action := change.CreateAction(fullPath, file.Data)
		action.Mode = expectedMode
		writes = append(writes, action)
	}
	stale := make([]string, 0)
	for path := range priorFiles {
		if _, wanted := desired.byPath[path]; !wanted {
			stale = append(stale, path)
		}
	}
	sort.Strings(stale)
	removes := make([]change.Action, 0, len(stale))
	for _, path := range stale {
		existing := actual[path]
		removes = append(removes, change.RemoveAction(
			string(snapshot.Stage.Path)+"/"+path, treeEntrySnapshot(existing),
		))
	}
	return writes, removes
}

func receiptAction(
	snapshot Snapshot,
	hasPrior bool,
	prior, next stageReceipt,
	receiptBytes []byte,
) (change.Action, bool) {
	fullPath := string(snapshot.Stage.ReceiptPath)
	if hasPrior {
		if receiptSemanticsEqual(prior, next) {
			return change.Action{}, false
		}
		return change.ReplaceAction(fullPath, receiptBytes, snapshot.Stage.Receipt), true
	}
	return change.CreateAction(fullPath, receiptBytes), true
}

func priorDesiredConflicts(
	stageRoot harness.ResourcePath,
	prior stageReceipt,
	desired desiredStage,
) []diagnostic.Diagnostic {
	paths := priorStagePaths{
		byLower: make(map[string]lowerStagePath, len(prior.Files)+len(prior.Directories)),
	}
	for _, file := range prior.Files {
		paths.byLower[strings.ToLower(file.Path)] = lowerStagePath{path: file.Path, isFile: true}
	}
	for _, directory := range prior.Directories {
		paths.byLower[strings.ToLower(directory.Path)] = lowerStagePath{path: directory.Path, isFile: false}
	}
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, file := range desired.files {
		if priorPathConflict(file.Path, true, paths) {
			conflicts = append(conflicts, stageCollision(string(stageRoot)+"/"+file.Path))
		}
	}
	for _, directory := range desired.dirs {
		if priorPathConflict(directory, false, paths) {
			conflicts = append(conflicts, stageCollision(string(stageRoot)+"/"+directory))
		}
	}
	return conflicts
}

func priorPathConflict(path string, file bool, paths priorStagePaths) bool {
	lower := strings.ToLower(path)
	if existing, ok := paths.byLower[lower]; ok {
		if existing.path != path || existing.isFile != file {
			return true
		}
	}
	segments := strings.Split(lower, "/")
	for index := 1; index < len(segments); index++ {
		ancestor := strings.Join(segments[:index], "/")
		if existing, ok := paths.byLower[ancestor]; ok && existing.isFile {
			return true
		}
	}
	if !file {
		return false
	}
	prefix := lower + "/"
	for existingLower := range paths.byLower {
		if strings.HasPrefix(existingLower, prefix) {
			return true
		}
	}
	return false
}

func treeEntrySnapshot(entry change.TreeEntry) change.Snapshot {
	return change.Snapshot{
		Exists:  true,
		Regular: entry.Kind == change.TreeRegular,
		Mode:    entry.Mode.Perm(),
		Data:    entry.Data,
	}
}

func desiredFileMode(executable bool) fs.FileMode {
	if executable {
		return change.FileModeExecutable
	}
	return change.FileModeRegular
}
