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
)

// ValidDesiredMode reports whether mode is an accepted payload file mode.
func ValidDesiredMode(mode fs.FileMode) bool {
	return mode == FileModeRegular || mode == FileModeExecutable
}

// DirectoryAction constructs one directory creation action.
func DirectoryAction(path string) Action {
	return Action{Kind: Directory, Path: path}
}

// CreateAction constructs one create action for a new file.
func CreateAction(path string, data []byte) Action {
	return Action{Kind: Create, Path: path, Data: data}
}

// ReplaceAction constructs one replace action bound to an expected snapshot.
func ReplaceAction(path string, data []byte, existing Snapshot) Action {
	return Action{Kind: Replace, Path: path, Data: data, Expected: existing}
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
