package skill

import "github.com/soulcodex/chameleon/internal/domain/harness"

// EvidenceIndex holds per-invocation lock and scan lookups for one declared manifest snapshot, whose identities are unique.
type EvidenceIndex struct {
	manifest  harness.Manifest
	state     LockState
	scans     []EntryScan
	lockByKey map[Key]LockEntry
	scanByKey map[Key]EntryScan
}

// NewEvidenceIndex builds one lookup index over a loaded manifest, lock state and scan set.
func NewEvidenceIndex(manifest harness.Manifest, state LockState, scans []EntryScan) EvidenceIndex {
	index := EvidenceIndex{
		manifest:  manifest,
		state:     state,
		scans:     scans,
		lockByKey: make(map[Key]LockEntry, len(state.Lock.Entries)),
		scanByKey: make(map[Key]EntryScan, len(scans)),
	}
	for _, scan := range scans {
		index.scanByKey[EntryKey(scan.Entry)] = scan
	}
	for _, entry := range state.Lock.Entries {
		index.lockByKey[LockKey(entry)] = entry
	}
	return index
}

// LockEntry returns indexed lock evidence without deciding lock presence or validity.
func (index EvidenceIndex) LockEntry(key Key) (LockEntry, bool) {
	entry, ok := index.lockByKey[key]
	return entry, ok
}

// Scan returns the indexed payload scan for key.
func (index EvidenceIndex) Scan(key Key) (EntryScan, bool) {
	scan, ok := index.scanByKey[key]
	return scan, ok
}
