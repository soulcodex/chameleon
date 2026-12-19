package skill

import (
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// EntryCondition summarizes one declared skill's offline lock and payload status.
type EntryCondition string

// Supported entry conditions derived from existing lock and payload scan evidence.
const (
	EntryCurrent  EntryCondition = "current"
	EntryMissing  EntryCondition = "missing"
	EntryUnlocked EntryCondition = "unlocked"
	EntryDrifted  EntryCondition = "drifted"
	EntryStale    EntryCondition = "stale"
	EntryInvalid  EntryCondition = "invalid"
)

// EntryInspection is the current offline lock, scan and finding view of one declared skill.
type EntryInspection struct {
	Entry        harness.SkillEntry
	Condition    EntryCondition
	LockEntry    LockEntry
	HasLockEntry bool
	Drift        bool
	Scan         EntryScan
	HasScan      bool
	Findings     []diagnostic.Diagnostic
}

// InspectEntry classifies and reports one declaration from indexed lock and scan evidence.
func (index EvidenceIndex) InspectEntry(entry harness.SkillEntry) EntryInspection {
	key := EntryKey(entry)
	scan, hasScan := index.scanByKey[key]
	result := EntryInspection{Entry: entry, Scan: scan, HasScan: hasScan}
	switch {
	case !index.state.Present:
		result.Condition = EntryUnlocked
		result.Findings = []diagnostic.Diagnostic{lockMissingFinding()}
	case !index.state.Valid:
		result.Condition = EntryInvalid
	default:
		lockEntry, hasLockEntry := index.lockByKey[key]
		evaluation := evaluateEntry(entry, lockEntry, hasLockEntry, scan, hasScan)
		result.Findings = entryEvaluationFindings(entry, evaluation, scan)
		result.Condition, result.LockEntry, result.HasLockEntry, result.Drift =
			classifyEntry(evaluation, scan, hasScan)
	}
	if hasScan {
		result.Findings = append(result.Findings, scan.Findings...)
	}
	return result
}

func classifyEntry(evaluation entryEvaluation, scan EntryScan, hasScan bool) (EntryCondition, LockEntry, bool, bool) {
	if !evaluation.hasLockEntry {
		return EntryUnlocked, LockEntry{}, false, false
	}
	switch {
	case evaluation.declarationMismatch || evaluation.pinConflict:
		return EntryStale, evaluation.lockEntry, true, evaluation.contentDrift
	case !hasScan:
		return EntryInvalid, evaluation.lockEntry, true, evaluation.contentDrift
	case scan.Missing:
		return EntryMissing, evaluation.lockEntry, true, evaluation.contentDrift
	case !scan.DigestAvailable:
		return EntryInvalid, evaluation.lockEntry, true, evaluation.contentDrift
	case evaluation.contentDrift:
		return EntryDrifted, evaluation.lockEntry, true, true
	case !scan.Valid():
		return EntryInvalid, evaluation.lockEntry, true, evaluation.contentDrift
	default:
		return EntryCurrent, evaluation.lockEntry, true, evaluation.contentDrift
	}
}
