package skill

import (
	"fmt"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeLockMissing             = "lock.missing"
	codeLockEntryMissing        = "lock.entry_missing"
	codeLockEntryOrphan         = "lock.entry_orphan"
	codeLockDeclarationMismatch = "lock.declaration_mismatch"
	// CodeLockContentDrift is the public diagnostic code for locked payload content drift.
	CodeLockContentDrift = "lock.content_drift"

	messageLockMissing             = "Skills lock is missing at the harness root."
	messageLockEntryMissing        = "Declared skill %s has no skills lock entry."
	messageLockEntryOrphan         = "Skills lock contains an entry for undeclared skill %s."
	messageLockDeclarationMismatch = "Skills lock entry for %s does not match the current skill declaration."
	messageLockContentDrift        = "Skill payload content does not match the locked content digest."

	fixLockEntry   = "Update the manifest declaration or refresh the lock explicitly."
	fixLockMissing = "Run chameleon skill lock to generate the version1 lock from validated local declarations."
	fixLockDrift   = "Restore the locked payload bytes or explicitly re-lock validated local edits."
)

type entryEvaluation struct {
	lockEntry           LockEntry
	hasLockEntry        bool
	declarationMismatch bool
	pinConflict         bool
	contentDrift        bool
}

func evaluateEntry(entry harness.SkillEntry, lockEntry LockEntry, hasLockEntry bool, scan EntryScan, hasScan bool) entryEvaluation {
	result := entryEvaluation{lockEntry: lockEntry, hasLockEntry: hasLockEntry}
	if !hasLockEntry {
		return result
	}
	result.declarationMismatch = !DeclarationMatches(entry, lockEntry)
	result.pinConflict = entry.Source.Kind == harness.SkillSourceGit &&
		ExactCommitRef(entry.Source.Ref) && lockEntry.Source.ResolvedCommit != entry.Source.Ref
	result.contentDrift = hasScan && scan.DigestAvailable && scan.PayloadSHA256 != lockEntry.ContentSHA256
	return result
}

func entryEvaluationFindings(entry harness.SkillEntry, evaluation entryEvaluation, scan EntryScan) []diagnostic.Diagnostic {
	if !evaluation.hasLockEntry {
		return []diagnostic.Diagnostic{diagnostic.NewError(
			codeLockEntryMissing, harness.LockFileName, diagnostic.Position{},
			fmt.Sprintf(messageLockEntryMissing, formatScopeID(entry.Scope, entry.ID)), fixLockEntry,
		)}
	}
	findings := make([]diagnostic.Diagnostic, 0)
	if evaluation.declarationMismatch {
		findings = append(findings, diagnostic.NewError(
			codeLockDeclarationMismatch, harness.LockFileName, diagnostic.Position{},
			fmt.Sprintf(messageLockDeclarationMismatch, formatScopeID(entry.Scope, entry.ID)), fixLockEntry,
		))
	}
	if evaluation.pinConflict {
		findings = append(findings, diagnostic.NewError(
			codeLockPinConflict, harness.LockFileName, diagnostic.Position{},
			messageLockPinConflict, fixLockPinConflict,
		))
	}
	if evaluation.contentDrift {
		findings = append(findings, diagnostic.NewError(
			CodeLockContentDrift, scan.HarnessBase, diagnostic.Position{}, messageLockContentDrift, fixLockDrift,
		))
	}
	return findings
}

func lockMissingFinding() diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeLockMissing, harness.LockFileName, diagnostic.Position{}, messageLockMissing, fixLockMissing,
	)
}

// DeclarationFindings reports prior resolution issues that a new declaration must preserve rather than refresh.
func (index EvidenceIndex) DeclarationFindings() []diagnostic.Diagnostic {
	if !index.state.Present && len(index.manifest.Locations.Skills.Entries) == 0 {
		return nil
	}
	findings := index.IntegrityFindings()
	for _, scan := range index.scans {
		for _, finding := range diagnostic.Errors(scan.Findings) {
			findings = appendUniqueDiagnostic(findings, finding)
		}
	}
	return findings
}

// IntegrityFindings reports missing, stale, orphan and drifted lock entries for offline check.
func (index EvidenceIndex) IntegrityFindings() []diagnostic.Diagnostic {
	if !index.state.Present {
		return []diagnostic.Diagnostic{lockMissingFinding()}
	}
	if !index.state.Valid {
		return nil
	}
	findings := make([]diagnostic.Diagnostic, 0)
	declared := make(map[Key]bool, len(index.manifest.Locations.Skills.Entries))
	for _, entry := range index.manifest.Locations.Skills.Entries {
		key := EntryKey(entry)
		declared[key] = true
		scan, hasScan := index.scanByKey[key]
		lockEntry, hasLockEntry := index.lockByKey[key]
		evaluation := evaluateEntry(entry, lockEntry, hasLockEntry, scan, hasScan)
		findings = append(findings, entryEvaluationFindings(entry, evaluation, scan)...)
	}
	for _, lockEntry := range index.state.Lock.Entries {
		if declared[LockKey(lockEntry)] {
			continue
		}
		findings = append(findings, diagnostic.NewError(
			codeLockEntryOrphan, harness.LockFileName, diagnostic.Position{},
			fmt.Sprintf(messageLockEntryOrphan, formatScopeID(lockEntry.Scope, lockEntry.ID)), fixLockEntry,
		))
	}
	return findings
}

// DeclarationMatches reports whether a lock entry records the current declaration identity.
func DeclarationMatches(entry harness.SkillEntry, lockEntry LockEntry) bool {
	declaration, err := DeclarationSHA256(entry)
	return err == nil && declarationIdentityMatches(entry, lockEntry, declaration)
}

func declarationIdentityMatches(entry harness.SkillEntry, lockEntry LockEntry, declaration string) bool {
	if lockEntry.Source.Type != entry.Source.Kind || lockEntry.Destination != Destination(entry) {
		return false
	}
	switch entry.Source.Kind {
	case harness.SkillSourceLocal:
		if lockEntry.Source.Path != entry.Source.Path {
			return false
		}
	case harness.SkillSourceGit:
		if lockEntry.Source.Repository != entry.Source.Repository ||
			lockEntry.Source.SkillPath != entry.Source.SkillPath ||
			lockEntry.Source.RequestedRef != entry.Source.Ref {
			return false
		}
	default:
		return false
	}
	return lockEntry.DeclarationSHA256 == declaration
}
