package agent

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func conflict(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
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

func applyOutcome(report *Report, outcome change.Outcome) {
	report.Committed = outcome.Committed
	report.Failed = outcome.Failed
	report.Remaining = outcome.Remaining
}

func baseConflicts(snapshot source.Snapshot) []diagnostic.Diagnostic {
	conflicts := errorFindings(snapshot.Findings)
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
