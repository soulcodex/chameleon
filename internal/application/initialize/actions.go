package initialize

import (
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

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

func ensureStateIgnore(existing change.Snapshot, folder harness.Folder, eol string) (change.Action, bool) {
	if eol == "" {
		eol = "\n"
	}
	entry := string(folder) + "/"
	if !existing.Exists {
		return createAction(gitignoreName, []byte(entry+eol)), true
	}
	if hasIgnoreEntry(existing.Data, string(folder), entry) {
		return change.Action{}, false
	}
	var builder strings.Builder
	builder.Write(existing.Data)
	if len(existing.Data) > 0 && !endsWithLineTerminator(existing.Data) {
		builder.WriteString(eol)
	}
	builder.WriteString(entry)
	builder.WriteString(eol)
	return replaceAction(gitignoreName, []byte(builder.String()), existing), true
}

func hasIgnoreEntry(data []byte, candidates ...string) bool {
	for _, rawLine := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(rawLine, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		for _, candidate := range candidates {
			if line == candidate {
				return true
			}
		}
	}
	return false
}

func endsWithLineTerminator(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	last := data[len(data)-1]
	return last == '\n' || last == '\r'
}
