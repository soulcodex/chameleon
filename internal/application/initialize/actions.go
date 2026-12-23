package initialize

import (
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func ensureStateIgnore(existing change.Snapshot, folder harness.Folder, eol string) (change.Action, bool) {
	if eol == "" {
		eol = "\n"
	}
	entry := string(folder) + "/"
	if !existing.Exists {
		return change.CreateAction(gitignoreName, []byte(entry+eol)), true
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
	return change.ReplaceAction(gitignoreName, []byte(builder.String()), existing), true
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
