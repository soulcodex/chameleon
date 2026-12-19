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
	codeLockContentDrift        = "lock.content_drift"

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

func evaluateEntry(entry harness.SkillEntry, lockByKey map[Key]LockEntry, scanByKey map[Key]EntryScan) entryEvaluation {
	lockEntry, ok := lockByKey[EntryKey(entry)]
	result := entryEvaluation{lockEntry: lockEntry, hasLockEntry: ok}
	if !ok {
		return result
	}
	result.declarationMismatch = !DeclarationMatches(entry, lockEntry)
	result.pinConflict = entry.Source.Kind == harness.SkillSourceGit &&
		ExactCommitRef(entry.Source.Ref) && lockEntry.Source.ResolvedCommit != entry.Source.Ref
	scan, hasScan := scanByKey[EntryKey(entry)]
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
			codeLockContentDrift, scan.HarnessBase, diagnostic.Position{}, messageLockContentDrift, fixLockDrift,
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
func DeclarationFindings(manifest harness.Manifest, state LockState, scans []EntryScan) []diagnostic.Diagnostic {
	if !state.Present && len(manifest.Locations.Skills.Entries) == 0 {
		return nil
	}
	findings := IntegrityFindings(manifest, state, scans)
	for _, scan := range scans {
		for _, finding := range diagnostic.Errors(scan.Findings) {
			findings = appendUniqueDiagnostic(findings, finding)
		}
	}
	return findings
}

// IntegrityFindings reports missing, stale, orphan and drifted lock entries for offline check.
func IntegrityFindings(manifest harness.Manifest, state LockState, scans []EntryScan) []diagnostic.Diagnostic {
	if !state.Present {
		return []diagnostic.Diagnostic{lockMissingFinding()}
	}
	if !state.Valid {
		return nil
	}
	findings := make([]diagnostic.Diagnostic, 0)
	scanByKey := make(map[Key]EntryScan, len(scans))
	for _, scan := range scans {
		scanByKey[EntryKey(scan.Entry)] = scan
	}
	lockByKey := make(map[Key]LockEntry, len(state.Lock.Entries))
	for _, entry := range state.Lock.Entries {
		lockByKey[LockKey(entry)] = entry
	}
	declared := make(map[Key]bool, len(manifest.Locations.Skills.Entries))
	for _, entry := range manifest.Locations.Skills.Entries {
		key := EntryKey(entry)
		declared[key] = true
		evaluation := evaluateEntry(entry, lockByKey, scanByKey)
		scan := scanByKey[key]
		findings = append(findings, entryEvaluationFindings(entry, evaluation, scan)...)
	}
	for _, lockEntry := range state.Lock.Entries {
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
	if lockEntry.Destination != Destination(entry) || lockEntry.Source.Type != entry.Source.Kind {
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
	}
	declaration, err := DeclarationSHA256(entry)
	return err == nil && declaration == lockEntry.DeclarationSHA256
}
