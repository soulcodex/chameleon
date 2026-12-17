package agent

import (
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func conflict(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}

func membershipCollisionConflicts(manifest harness.Manifest, entries []harness.RelativePath) []diagnostic.Diagnostic {
	return problemConflicts(source.MembershipCollisionProblems(manifest.Locations.Agents.Folder, entries))
}

func problemConflicts(problems []source.Problem) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0, len(problems))
	for _, problem := range problems {
		if problem.Kind == source.ProblemInvalidScanPath {
			conflicts = append(conflicts, conflict(
				codeScanPathInvalid, problem.Path, messageScanPathInvalid, fixScanPathInvalid,
			))
			continue
		}
		conflicts = append(conflicts, conflict(
			codePathCollision, problem.Path, messagePathCollision, fixPathCollision,
		))
	}
	return conflicts
}

func baseConflicts(snapshot source.Snapshot) []diagnostic.Diagnostic {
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
