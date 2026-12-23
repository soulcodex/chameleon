package change

import (
	"io/fs"
	"sort"
)

// Supported desired payload file modes for new create or replace actions.
const (
	// FileModeRegular is the desired non-executable payload file mode.
	FileModeRegular fs.FileMode = 0o644
	// FileModeExecutable is the desired executable payload file mode.
	FileModeExecutable fs.FileMode = 0o755
	// DirectoryModePrivate is the explicit private directory creation mode.
	DirectoryModePrivate fs.FileMode = 0o700
	// DirectoryModeDefault is the explicit default directory creation mode.
	DirectoryModeDefault fs.FileMode = 0o755
)

// DesiredFileMode maps executable intent to the desired payload file mode.
func DesiredFileMode(executable bool) fs.FileMode {
	if executable {
		return FileModeExecutable
	}
	return FileModeRegular
}

// ValidDesiredMode reports whether mode is an accepted payload file mode.
func ValidDesiredMode(mode fs.FileMode) bool {
	return mode == FileModeRegular || mode == FileModeExecutable
}

// ValidDirectoryMode reports whether mode is an accepted directory action mode.
func ValidDirectoryMode(mode fs.FileMode) bool {
	return mode == DirectoryModePrivate || mode == DirectoryModeDefault
}

// DirectoryAction constructs one directory creation action.
func DirectoryAction(path string) Action {
	return Action{Kind: Directory, Path: path}
}

// DirectoryActionWithMode constructs one directory action with an explicit mode.
func DirectoryActionWithMode(path string, mode fs.FileMode) Action {
	return Action{Kind: Directory, Path: path, Mode: mode}
}

// RenameAction constructs one root-confined directory rename with its tree preimage.
func RenameAction(path, target string, expected TreeSnapshot) Action {
	return Action{Kind: Rename, Path: path, Target: target, ExpectedTree: expected}
}

// CreateAction constructs one create action for a new file.
func CreateAction(path string, data []byte) Action {
	return Action{Kind: Create, Path: path, Data: data}
}

// ReplaceAction constructs one replace action bound to an expected snapshot.
func ReplaceAction(path string, data []byte, existing Snapshot) Action {
	return Action{Kind: Replace, Path: path, Data: data, Expected: existing}
}

// SymlinkAction constructs one symlink action for an absent or unchanged existing entry.
func SymlinkAction(path, target string, existing Snapshot) Action {
	return Action{Kind: Symlink, Path: path, Target: target, Expected: existing}
}

// RemoveAction constructs one remove action bound to an expected snapshot.
func RemoveAction(path string, existing Snapshot) Action {
	return Action{Kind: Remove, Path: path, Expected: existing}
}

// SortActions stably orders actions by path without reinterpretation.
func SortActions(actions []Action) {
	sort.SliceStable(actions, func(i, j int) bool {
		return actions[i].Path < actions[j].Path
	})
}
