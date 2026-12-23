package initialize

import (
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

func conflict(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}
