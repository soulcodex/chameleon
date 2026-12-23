package mcp

import (
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func conflict(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}

func baseConflicts(snapshot Snapshot) []diagnostic.Diagnostic {
	conflicts := diagnostic.Errors(snapshot.Findings)
	if !snapshot.ManifestValid && len(conflicts) == 0 {
		conflicts = append(conflicts, conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if snapshot.ManifestValid && (!snapshot.ManifestSnapshot.Exists || !snapshot.ManifestSnapshot.Regular) {
		conflicts = append(conflicts, conflict(
			codeManifestNotRegular, manifestName, messageManifestNotRegular, fixManifestNotRegular,
		))
	}
	return conflicts
}
