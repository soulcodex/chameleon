package skill

import (
	"fmt"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// PinnedSelector reports whether selector resolves an exact immutable commit or tag pin.
func PinnedSelector(selector string) bool {
	return ExactCommitRef(selector) || strings.HasPrefix(selector, refTagsPrefix)
}

// UpdateRemoteLock replaces one declared remote lock entry without altering other entries.
func UpdateRemoteLock(existing Lock, entry harness.SkillEntry, resolvedCommit, payloadSHA256 string) (Lock, []diagnostic.Diagnostic) {
	if existing.SchemaVersion != LockSchemaVersion {
		return Lock{}, []diagnostic.Diagnostic{lockSchemaInvalid()}
	}
	if entry.Source.Kind != harness.SkillSourceGit || !CommitID(resolvedCommit) ||
		!validSHA256Digest(payloadSHA256) ||
		ExactCommitRef(entry.Source.Ref) && entry.Source.Ref != resolvedCommit {
		return Lock{}, []diagnostic.Diagnostic{remoteConflict(entry)}
	}
	declaration, err := DeclarationSHA256(entry)
	if err != nil {
		return Lock{}, []diagnostic.Diagnostic{remoteConflict(entry)}
	}
	key := EntryKey(entry)
	index := -1
	for entryIndex, existingEntry := range existing.Entries {
		if LockKey(existingEntry) != key {
			continue
		}
		if index >= 0 {
			return Lock{}, []diagnostic.Diagnostic{diagnostic.NewError(
				codeLockDuplicateEntry, harness.LockFileName, diagnostic.Position{},
				messageLockDuplicateEntry, fixLockInspect,
			)}
		}
		index = entryIndex
	}
	if index < 0 {
		return Lock{}, []diagnostic.Diagnostic{remoteConflict(entry)}
	}
	old := existing.Entries[index]
	if old.Source.Type != harness.SkillSourceGit || old.DeclarationSHA256 != declaration ||
		old.Destination != Destination(entry) || old.Source.Repository != entry.Source.Repository ||
		old.Source.SkillPath != entry.Source.SkillPath || old.Source.RequestedRef != entry.Source.Ref {
		return Lock{}, []diagnostic.Diagnostic{remoteConflict(entry)}
	}
	updated := old
	updated.Source.ResolvedCommit = resolvedCommit
	updated.ContentSHA256 = payloadSHA256
	entries := append([]LockEntry(nil), existing.Entries...)
	entries[index] = updated
	return SortLock(Lock{SchemaVersion: LockSchemaVersion, Entries: entries}), nil
}

// RelocateLockEntry updates one selected declaration identity while preserving lock source and content.
func RelocateLockEntry(existing Lock, previous, next harness.SkillEntry) (Lock, []diagnostic.Diagnostic) {
	if existing.SchemaVersion != LockSchemaVersion {
		return Lock{}, []diagnostic.Diagnostic{lockSchemaInvalid()}
	}
	if previous.ID != next.ID || previous.Source.Kind != next.Source.Kind {
		return Lock{}, []diagnostic.Diagnostic{relocationDeclarationConflict(previous)}
	}
	declaration, err := DeclarationSHA256(next)
	if err != nil {
		return Lock{}, []diagnostic.Diagnostic{relocationDeclarationConflict(previous)}
	}
	oldKey := EntryKey(previous)
	newKey := EntryKey(next)
	index := -1
	for entryIndex, entry := range existing.Entries {
		key := LockKey(entry)
		if key == oldKey {
			if index >= 0 {
				return Lock{}, []diagnostic.Diagnostic{lockDuplicateEntryFinding()}
			}
			index = entryIndex
			continue
		}
		if key == newKey {
			return Lock{}, []diagnostic.Diagnostic{lockDuplicateEntryFinding()}
		}
	}
	if index < 0 {
		return Lock{}, []diagnostic.Diagnostic{relocationMissingConflict(previous)}
	}
	old := existing.Entries[index]
	if !DeclarationMatches(previous, old) {
		return Lock{}, []diagnostic.Diagnostic{relocationDeclarationConflict(previous)}
	}
	updated := old
	updated.Scope = next.Scope
	updated.DeclarationSHA256 = declaration
	updated.Destination = Destination(next)
	if next.Source.Kind == harness.SkillSourceLocal {
		updated.Source = Source{Type: harness.SkillSourceLocal, Path: next.Source.Path}
	}
	entries := append([]LockEntry(nil), existing.Entries...)
	entries[index] = updated
	return SortLock(Lock{SchemaVersion: LockSchemaVersion, Entries: entries}), nil
}

func relocationDeclarationConflict(entry harness.SkillEntry) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeLockDeclarationMismatch, harness.LockFileName, diagnostic.Position{},
		fmt.Sprintf(messageLockDeclarationMismatch, formatScopeID(entry.Scope, entry.ID)), fixLockEntry,
	)
}

func relocationMissingConflict(entry harness.SkillEntry) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeLockEntryMissing, harness.LockFileName, diagnostic.Position{},
		fmt.Sprintf(messageLockEntryMissing, formatScopeID(entry.Scope, entry.ID)), fixLockEntry,
	)
}

func lockDuplicateEntryFinding() diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeLockDuplicateEntry, harness.LockFileName, diagnostic.Position{},
		messageLockDuplicateEntry, fixLockInspect,
	)
}

// RemoveLockEntry removes one selected scope/id record without altering other entries.
func RemoveLockEntry(existing Lock, scope, id harness.PortableID) (Lock, bool, []diagnostic.Diagnostic) {
	if existing.SchemaVersion != LockSchemaVersion {
		return Lock{}, false, []diagnostic.Diagnostic{lockSchemaInvalid()}
	}
	key := Key{Scope: scope, ID: id}
	entries := make([]LockEntry, 0, len(existing.Entries))
	removed := false
	for _, entry := range existing.Entries {
		if LockKey(entry) != key {
			entries = append(entries, entry)
			continue
		}
		if removed {
			return Lock{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
				codeLockDuplicateEntry, harness.LockFileName, diagnostic.Position{},
				messageLockDuplicateEntry, fixLockInspect,
			)}
		}
		removed = true
	}
	return SortLock(Lock{SchemaVersion: LockSchemaVersion, Entries: entries}), removed, nil
}

func lockSchemaInvalid() diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeLockInvalid, harness.LockFileName, diagnostic.Position{}, messageLockInvalid, fixLockInspect,
	)
}
