package skill

import (
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type parsedUpdateSelection struct {
	keyScope    harness.PortableID
	keyID       harness.PortableID
	hasKey      bool
	scopeFilter harness.PortableID
	hasScope    bool
}

func parseUpdateSelection(rawKey, rawScope string, all bool) (parsedUpdateSelection, error) {
	if all && (rawKey != "" || rawScope != "") {
		return parsedUpdateSelection{}, ErrUpdateSelection
	}
	keyScope, keyID, hasKey, err := parseRestoreKey(rawKey)
	if err != nil {
		return parsedUpdateSelection{}, ErrUpdateSelection
	}
	scopeFilter, hasScope, err := parseRestoreScope(rawScope)
	if err != nil {
		return parsedUpdateSelection{}, err
	}
	if hasKey && hasScope && keyScope != scopeFilter {
		return parsedUpdateSelection{}, ErrUpdateSelection
	}
	return parsedUpdateSelection{
		keyScope:    keyScope,
		keyID:       keyID,
		hasKey:      hasKey,
		scopeFilter: scopeFilter,
		hasScope:    hasScope,
	}, nil
}

func parseSkillKey(raw string) (harness.PortableID, harness.PortableID, error) {
	if raw == "" {
		return "", "", ErrSkillKey
	}
	parts := strings.Split(raw, "/")
	if len(parts) != restoreKeyParts {
		return "", "", ErrSkillKey
	}
	scope, err := harness.ParsePortableID(parts[0])
	if err != nil {
		return "", "", ErrSkillKey
	}
	id, err := harness.ParsePortableID(parts[1])
	if err != nil {
		return "", "", ErrSkillKey
	}
	return scope, id, nil
}

func findManifestEntry(manifest harness.Manifest, scope, id harness.PortableID) (harness.SkillEntry, bool) {
	for _, entry := range manifest.Locations.Skills.Entries {
		if entry.Scope == scope && entry.ID == id {
			return entry, true
		}
	}
	return harness.SkillEntry{}, false
}

func findLockEntry(lock skilldomain.Lock, scope, id harness.PortableID) (skilldomain.LockEntry, int, bool) {
	for index, entry := range lock.Entries {
		if entry.Scope == scope && entry.ID == id {
			return entry, index, true
		}
	}
	return skilldomain.LockEntry{}, -1, false
}

func selectUpdateEntries(manifest harness.Manifest, selection parsedUpdateSelection) ([]harness.SkillEntry, []diagnostic.Diagnostic) {
	entries := manifest.Locations.Skills.Entries
	if selection.hasKey {
		entry, ok := findManifestEntry(manifest, selection.keyScope, selection.keyID)
		if !ok {
			return nil, []diagnostic.Diagnostic{conflict(
				codeUpdateSelection, manifestName, messageUpdateSelection, fixUpdateSelection,
			)}
		}
		return []harness.SkillEntry{entry}, nil
	}
	selected := make([]harness.SkillEntry, 0, len(entries))
	for _, entry := range entries {
		if selection.hasScope && entry.Scope != selection.scopeFilter {
			continue
		}
		selected = append(selected, entry)
	}
	if len(selected) == 0 {
		return nil, []diagnostic.Diagnostic{conflict(
			codeUpdateSelection, manifestName, messageUpdateSelection, fixUpdateSelection,
		)}
	}
	sortRestoreEntries(selected)
	return selected, nil
}

func entryLockBlocked(snapshot Snapshot, entry harness.SkillEntry) bool {
	lockEntry, _, ok := findLockEntry(snapshot.Lock.Lock, entry.Scope, entry.ID)
	if !snapshot.Lock.Present || !snapshot.Lock.Valid || !ok {
		return true
	}
	if !skilldomain.DeclarationMatches(entry, lockEntry) {
		return true
	}
	if entry.Source.Kind == harness.SkillSourceGit {
		if lockEntry.Source.Type != harness.SkillSourceGit || !skilldomain.CommitID(lockEntry.Source.ResolvedCommit) {
			return true
		}
		if skilldomain.ExactCommitRef(entry.Source.Ref) && lockEntry.Source.ResolvedCommit != entry.Source.Ref {
			return true
		}
	}
	scan, hasScan := entryScanByKey(snapshot.Scans, entry)
	if !hasScan || !scan.Valid() {
		return true
	}
	return scan.PayloadSHA256 != lockEntry.ContentSHA256
}

func entryScanByKey(scans []skilldomain.EntryScan, entry harness.SkillEntry) (skilldomain.EntryScan, bool) {
	for _, scan := range scans {
		if scan.Entry.Scope == entry.Scope && scan.Entry.ID == entry.ID {
			return scan, true
		}
	}
	return skilldomain.EntryScan{}, false
}

func validateCurrentOwnedTarget(
	root string,
	target harness.ResourcePath,
	targetState TargetInspection,
	ownership OwnershipInspection,
	entry harness.SkillEntry,
	lockEntry skilldomain.LockEntry,
) (map[string]ExistingEntry, []diagnostic.Diagnostic, error) {
	conflicts := receiptConflicts(ownership, root)
	conflicts = append(conflicts, targetState.Findings...)
	files := make(map[string]ExistingEntry)
	if !targetState.RealDirectory {
		conflicts = append(conflicts, conflict(
			codeOwnershipMismatch, string(target), messageOwnershipMismatch, fixOwnership,
		))
		return files, conflicts, nil
	}
	names := make([]string, 0)
	for _, existing := range targetState.Entries {
		if existing.Kind == ExistingDirectory {
			continue
		}
		if existing.Kind != ExistingRegular {
			conflicts = append(conflicts, conflict(
				codeOwnershipMismatch, string(target)+"/"+existing.Path, messageOwnershipMismatch, fixOwnership,
			))
			continue
		}
		files[existing.Path] = existing
		names = append(names, existing.Path)
	}
	sort.Strings(names)
	declaration, err := skilldomain.DeclarationSHA256(entry)
	if err != nil {
		return nil, nil, err
	}
	desired := skilldomain.OwnershipEntry{
		Scope:             entry.Scope,
		ID:                entry.ID,
		Target:            target,
		DeclarationSHA256: declaration,
		ContentSHA256:     lockEntry.ContentSHA256,
		Files:             names,
	}
	if len(conflicts) == 0 {
		index := ownershipEntryIndex(ownership.Receipt.Entries, entry.Scope, entry.ID)
		if index < 0 || !ownershipEntryMatches(ownership.Receipt.Entries[index], desired) {
			conflicts = append(conflicts, conflict(
				codeOwnershipMismatch, ownership.Path, messageOwnershipMismatch, fixOwnership,
			))
		}
	}
	payloadFiles := make([]skilldomain.PayloadFile, 0, len(names))
	for _, name := range names {
		existing := files[name]
		payloadFiles = append(payloadFiles, skilldomain.PayloadFile{
			Path:       name,
			Content:    existing.Data,
			Executable: existing.Executable,
		})
	}
	digest, err := skilldomain.PayloadSHA256(payloadFiles)
	if err != nil {
		return nil, nil, err
	}
	if digest != lockEntry.ContentSHA256 {
		conflicts = append(conflicts, conflict(
			codeOwnershipMismatch, ownership.Path, messageOwnershipMismatch, fixOwnership,
		))
	}
	return files, conflicts, nil
}

func existingSnapshot(entry ExistingEntry) change.Snapshot {
	return change.Snapshot{
		Exists:  true,
		Regular: true,
		Mode:    entry.Mode,
		Data:    entry.Data,
	}
}
