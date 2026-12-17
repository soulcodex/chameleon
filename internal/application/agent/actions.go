package agent

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func directoryAction(path string) change.Action {
	return change.Action{Kind: change.Directory, Path: path}
}

func createAction(path string, data []byte) change.Action {
	return change.Action{Kind: change.Create, Path: path, Data: data}
}

func replaceAction(path string, data []byte, existing change.Snapshot) change.Action {
	return change.Action{Kind: change.Replace, Path: path, Data: data, Expected: existing}
}

func removeAction(path string, existing change.Snapshot) change.Action {
	return change.Action{Kind: change.Remove, Path: path, Expected: existing}
}

func sortActions(actions []change.Action) {
	sort.SliceStable(actions, func(i, j int) bool {
		return actions[i].Path < actions[j].Path
	})
}
