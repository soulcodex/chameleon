package initialize

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func initConflicts(snapshot Snapshot) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	if snapshot.ManifestExists {
		conflicts = append(conflicts, conflict(
			codeManifestExists, manifestName, messageManifestExists, fixManifestExists,
		))
		return conflicts
	}
	if snapshot.Lock.Exists {
		conflicts = append(conflicts, conflict(
			codeLockExists, lockName, messageLockExists, fixLockExists,
		))
	}
	conflicts = append(conflicts, targetConflicts(snapshot.Agents, snapshot.Router)...)
	if snapshot.Gitignore.Exists && !snapshot.Gitignore.Regular {
		conflicts = append(conflicts, conflict(
			codeTargetNotRegular, gitignoreName, messageTargetNotRegular, fixTargetNotRegular,
		))
	}
	return conflicts
}

func targetConflicts(agents, router change.Snapshot) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	if agents.Exists && !agents.Regular {
		conflicts = append(conflicts, conflict(
			codeTargetNotRegular, agentsName, messageTargetNotRegular, fixTargetNotRegular,
		))
	}
	if router.Exists && !router.Regular {
		conflicts = append(conflicts, conflict(
			codeTargetNotRegular, routerName, messageTargetNotRegular, fixTargetNotRegular,
		))
	}
	return conflicts
}

func errorFindings(findings []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	errors := make([]diagnostic.Diagnostic, 0)
	for _, finding := range findings {
		if finding.Severity == diagnostic.Error {
			errors = append(errors, finding)
		}
	}
	return errors
}

func sortConflicts(conflicts []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	ordered := append([]diagnostic.Diagnostic(nil), conflicts...)
	sort.SliceStable(ordered, func(i, j int) bool {
		left, right := ordered[i], ordered[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		if left.Line != right.Line {
			return left.Line < right.Line
		}
		if left.Column != right.Column {
			return left.Column < right.Column
		}
		return left.Message < right.Message
	})
	return ordered
}

func conflict(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}
