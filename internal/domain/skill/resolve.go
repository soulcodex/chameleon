package skill

import (
	"fmt"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeRemoteLockMissing  = "skill.remote_lock_missing"
	codeRemoteLockConflict = "skill.remote_lock_conflict"
	codeRemoteLockOrphan   = "skill.remote_lock_orphan"
	codeLocalLockInvalid   = "skill.local_lock_invalid"

	messageRemoteLockMissing  = "Remote skill declaration %s requires existing immutable lock evidence."
	messageRemoteLockConflict = "Remote skill declaration %s does not match a valid immutable lock pin and unchanged installed digest."
	messageRemoteLockOrphan   = "Remote skills lock entry %s has no matching remote declaration."
	messageLocalLockInvalid   = "Local skill declaration %s cannot be resolved into a valid lock entry."

	fixLockRemote = "Restore the matching immutable remote lock entry or acquire the declared remote source explicitly."
	fixLockLocal  = "Repair the local skill payload and declaration before refreshing the lock."
)

// PayloadResource is the safe path and executable intent of one scanned payload file.
type PayloadResource struct {
	Path       string
	Executable bool
}

// EntryScan is the confined payload scan result for one manifest declaration.
type EntryScan struct {
	Entry           harness.SkillEntry
	HarnessBase     string
	PayloadSHA256   string
	DigestAvailable bool
	Missing         bool
	Resources       []PayloadResource
	Files           []PayloadFile
	Findings        []diagnostic.Diagnostic
}

// Valid reports whether the payload was completely scanned with no error findings.
func (s EntryScan) Valid() bool {
	return s.DigestAvailable && s.PayloadSHA256 != "" && !diagnostic.HasErrors(s.Findings)
}

// ResolveLock computes one deterministic lock from declarations and resolved payload scans.
func ResolveLock(manifest harness.Manifest, existing LockState, scans []EntryScan) (Lock, []diagnostic.Diagnostic) {
	if existing.Present && !existing.Valid {
		return Lock{}, []diagnostic.Diagnostic{diagnostic.NewError(
			codeLockInvalid, harness.LockFileName, diagnostic.Position{}, messageLockInvalid, fixLockInspect,
		)}
	}
	conflicts := make([]diagnostic.Diagnostic, 0)
	scanByKey := make(map[Key]EntryScan, len(scans))
	for _, scan := range scans {
		scanByKey[EntryKey(scan.Entry)] = scan
	}
	existingEntries := make(map[Key]LockEntry, len(existing.Lock.Entries))
	if existing.Present {
		for _, entry := range existing.Lock.Entries {
			existingEntries[LockKey(entry)] = entry
		}
	}
	declared := make(map[Key]bool, len(manifest.Locations.Skills.Entries))
	resolved := make([]LockEntry, 0, len(manifest.Locations.Skills.Entries))
	addConflict := func(finding diagnostic.Diagnostic) {
		conflicts = appendUniqueDiagnostic(conflicts, finding)
	}
	for _, entry := range manifest.Locations.Skills.Entries {
		key := EntryKey(entry)
		declared[key] = true
		scan, hasScan := scanByKey[key]
		if !hasScan || !scan.Valid() {
			if hasScan && len(diagnostic.Errors(scan.Findings)) > 0 {
				for _, finding := range diagnostic.Errors(scan.Findings) {
					addConflict(finding)
				}
			} else {
				addConflict(resolutionConflict(entry))
			}
			continue
		}
		old, hasOld := existingEntries[key]
		if entry.Source.Kind == harness.SkillSourceLocal {
			if hasOld && old.Source.Type == harness.SkillSourceGit {
				addConflict(remoteConflict(entry))
				continue
			}
			localEntry, ok := localLockEntry(entry, scan)
			if !ok {
				addConflict(resolutionConflict(entry))
				continue
			}
			resolved = append(resolved, localEntry)
			continue
		}
		if !hasOld {
			addConflict(remoteMissing(entry))
			continue
		}
		if !remoteMatches(entry, old, scan.PayloadSHA256) {
			addConflict(remoteConflict(entry))
			continue
		}
		resolved = append(resolved, old)
	}
	if existing.Present {
		for _, old := range existing.Lock.Entries {
			if declared[LockKey(old)] || old.Source.Type != harness.SkillSourceGit {
				continue
			}
			addConflict(remoteOrphan(old))
		}
	}
	if len(conflicts) > 0 {
		return Lock{}, conflicts
	}
	return SortLock(Lock{SchemaVersion: LockSchemaVersion, Entries: resolved}), nil
}

func localLockEntry(entry harness.SkillEntry, scan EntryScan) (LockEntry, bool) {
	if !scan.Valid() {
		return LockEntry{}, false
	}
	declaration, err := DeclarationSHA256(entry)
	if err != nil {
		return LockEntry{}, false
	}
	return LockEntry{
		Scope:             entry.Scope,
		ID:                entry.ID,
		DeclarationSHA256: declaration,
		Source:            Source{Type: harness.SkillSourceLocal, Path: entry.Source.Path},
		Destination:       Destination(entry),
		ContentSHA256:     scan.PayloadSHA256,
	}, true
}

// ExtendRemoteLock appends one resolved remote declaration without refreshing prior lock entries.
func ExtendRemoteLock(existing Lock, entry harness.SkillEntry, resolvedCommit, payloadSHA256 string) (Lock, []diagnostic.Diagnostic) {
	if existing.SchemaVersion != LockSchemaVersion {
		return Lock{}, []diagnostic.Diagnostic{lockSchemaInvalid()}
	}
	if entry.Source.Kind != harness.SkillSourceGit || !CommitID(resolvedCommit) ||
		!validSHA256Digest(payloadSHA256) || ExactCommitRef(entry.Source.Ref) && entry.Source.Ref != resolvedCommit {
		return Lock{}, []diagnostic.Diagnostic{remoteConflict(entry)}
	}
	declaration, err := DeclarationSHA256(entry)
	if err != nil {
		return Lock{}, []diagnostic.Diagnostic{remoteConflict(entry)}
	}
	lockEntry := LockEntry{
		Scope:             entry.Scope,
		ID:                entry.ID,
		DeclarationSHA256: declaration,
		Source: Source{
			Type:           harness.SkillSourceGit,
			Repository:     entry.Source.Repository,
			SkillPath:      entry.Source.SkillPath,
			RequestedRef:   entry.Source.Ref,
			ResolvedCommit: resolvedCommit,
		},
		Destination:   Destination(entry),
		ContentSHA256: payloadSHA256,
	}
	for _, existingEntry := range existing.Entries {
		if LockKey(existingEntry) == LockKey(lockEntry) {
			return Lock{}, []diagnostic.Diagnostic{diagnostic.NewError(
				codeLockDuplicateEntry, harness.LockFileName, diagnostic.Position{},
				messageLockDuplicateEntry, fixLockInspect,
			)}
		}
	}
	entries := append([]LockEntry(nil), existing.Entries...)
	entries = append(entries, lockEntry)
	return SortLock(Lock{SchemaVersion: LockSchemaVersion, Entries: entries}), nil
}

// ExtendLocalLock appends one new local declaration without refreshing prior lock entries.
func ExtendLocalLock(existing Lock, entry harness.SkillEntry, scan EntryScan) (Lock, []diagnostic.Diagnostic) {
	if existing.SchemaVersion != LockSchemaVersion {
		return Lock{}, []diagnostic.Diagnostic{lockSchemaInvalid()}
	}
	if !scan.Valid() {
		if scanFindings := diagnostic.Errors(scan.Findings); len(scanFindings) > 0 {
			return Lock{}, scanFindings
		}
		return Lock{}, []diagnostic.Diagnostic{resolutionConflict(entry)}
	}
	lockEntry, ok := localLockEntry(entry, scan)
	if !ok {
		return Lock{}, []diagnostic.Diagnostic{resolutionConflict(entry)}
	}
	for _, existingEntry := range existing.Entries {
		if LockKey(existingEntry) == LockKey(lockEntry) {
			return Lock{}, []diagnostic.Diagnostic{diagnostic.NewError(
				codeLockDuplicateEntry, harness.LockFileName, diagnostic.Position{},
				messageLockDuplicateEntry, fixLockInspect,
			)}
		}
	}
	entries := append([]LockEntry(nil), existing.Entries...)
	entries = append(entries, lockEntry)
	return SortLock(Lock{SchemaVersion: LockSchemaVersion, Entries: entries}), nil
}

func remoteMatches(entry harness.SkillEntry, old LockEntry, payloadSHA256 string) bool {
	if old.Source.Type != harness.SkillSourceGit || old.Destination != Destination(entry) {
		return false
	}
	if old.Source.Repository != entry.Source.Repository ||
		old.Source.SkillPath != entry.Source.SkillPath ||
		old.Source.RequestedRef != entry.Source.Ref {
		return false
	}
	if !CommitID(old.Source.ResolvedCommit) || old.ContentSHA256 != payloadSHA256 {
		return false
	}
	if ExactCommitRef(entry.Source.Ref) && old.Source.ResolvedCommit != entry.Source.Ref {
		return false
	}
	declaration, err := DeclarationSHA256(entry)
	return err == nil && old.DeclarationSHA256 == declaration
}

func remoteMissing(entry harness.SkillEntry) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeRemoteLockMissing, harness.LockFileName, diagnostic.Position{},
		fmt.Sprintf(messageRemoteLockMissing, formatScopeID(entry.Scope, entry.ID)), fixLockRemote,
	)
}

func remoteConflict(entry harness.SkillEntry) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeRemoteLockConflict, harness.LockFileName, diagnostic.Position{},
		fmt.Sprintf(messageRemoteLockConflict, formatScopeID(entry.Scope, entry.ID)), fixLockRemote,
	)
}

func resolutionConflict(entry harness.SkillEntry) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeLocalLockInvalid, harness.ManifestFileName, diagnostic.Position{},
		fmt.Sprintf(messageLocalLockInvalid, formatScopeID(entry.Scope, entry.ID)), fixLockLocal,
	)
}

func remoteOrphan(entry LockEntry) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeRemoteLockOrphan, harness.LockFileName, diagnostic.Position{},
		fmt.Sprintf(messageRemoteLockOrphan, formatScopeID(entry.Scope, entry.ID)), fixLockRemote,
	)
}
