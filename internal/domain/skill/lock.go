package skill

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// LockSchemaVersion is the single generated skills lock schema version.
const LockSchemaVersion = 1

const (
	commitSHA1HexLength   = 40
	commitSHA256HexLength = 64
	sha256DigestHexLength = 64

	codeLockDuplicateEntry = "lock.duplicate_entry"
	codeLockPinConflict    = "lock.pin_conflict"
	codeLockInvalid        = "lock.invalid"

	messageLockDuplicateEntry = "Skills lock contains a duplicate scope and id entry."
	messageLockPinConflict    = "Skills lock remote selector does not agree with the locked immutable revision."
	messageLockInvalid        = "Existing skills lock is invalid and cannot be overwritten."

	fixLockInspect     = "Repair or regenerate the lock explicitly from validated declarations."
	fixLockPinConflict = "Use a matching immutable commit or repair the conflicting remote lock pin explicitly."
)

// Source is one validated local or Git lock source record.
type Source struct {
	Type           harness.SkillSourceKind
	Path           harness.RelativePath
	Repository     string
	SkillPath      harness.RepositoryPath
	RequestedRef   string
	ResolvedCommit string
}

// LockEntry is one resolved scope/id record in the single skills lock.
type LockEntry struct {
	Scope             harness.PortableID
	ID                harness.PortableID
	DeclarationSHA256 string
	Source            Source
	Destination       harness.RelativePath
	ContentSHA256     string
}

// Lock is the versioned resolution lock model.
type Lock struct {
	SchemaVersion int
	Entries       []LockEntry
}

// LockState is the parsed usability state of a present or absent lock file.
type LockState struct {
	Present bool
	Valid   bool
	Lock    Lock
}

// LockKey returns the scoped identity of one lock entry.
func LockKey(entry LockEntry) Key {
	return Key{Scope: entry.Scope, ID: entry.ID}
}

// SortLock returns a copy with deterministic scope then id entry ordering.
func SortLock(lock Lock) Lock {
	entries := append([]LockEntry(nil), lock.Entries...)
	if entries == nil {
		entries = make([]LockEntry, 0)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Scope != entries[j].Scope {
			return entries[i].Scope < entries[j].Scope
		}
		return entries[i].ID < entries[j].ID
	})
	return Lock{SchemaVersion: lock.SchemaVersion, Entries: entries}
}

// LockEqual compares lock semantics independent of JSON formatting or entry order.
func LockEqual(left, right Lock) bool {
	return reflect.DeepEqual(SortLock(left), SortLock(right))
}

// CommitID reports whether raw is a full lowercase Git commit identifier.
func CommitID(raw string) bool {
	return validLowerHex(raw, commitSHA1HexLength) || validLowerHex(raw, commitSHA256HexLength)
}

func validSHA256Digest(raw string) bool {
	return validLowerHex(raw, sha256DigestHexLength)
}

func validLowerHex(raw string, length int) bool {
	if len(raw) != length {
		return false
	}
	for index := 0; index < len(raw); index++ {
		character := raw[index]
		if character >= '0' && character <= '9' || character >= 'a' && character <= 'f' {
			continue
		}
		return false
	}
	return true
}

// ExactCommitRef reports whether a requested selector is a full immutable commit identifier.
func ExactCommitRef(ref string) bool {
	return CommitID(ref)
}

// ValidateLock reports duplicate identities and conflicting remote pin semantics.
func ValidateLock(lock Lock, path string) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	seen := make(map[Key]bool, len(lock.Entries))
	for _, entry := range lock.Entries {
		key := LockKey(entry)
		if seen[key] {
			findings = append(findings, diagnostic.NewError(
				codeLockDuplicateEntry, path, diagnostic.Position{}, messageLockDuplicateEntry, fixLockInspect,
			))
		}
		seen[key] = true
		if entry.Source.Type != harness.SkillSourceGit {
			continue
		}
		if !CommitID(entry.Source.ResolvedCommit) ||
			ExactCommitRef(entry.Source.RequestedRef) && entry.Source.RequestedRef != entry.Source.ResolvedCommit {
			findings = append(findings, diagnostic.NewError(
				codeLockPinConflict, path, diagnostic.Position{}, messageLockPinConflict, fixLockPinConflict,
			))
		}
	}
	return findings
}

func appendUniqueDiagnostic(target []diagnostic.Diagnostic, finding diagnostic.Diagnostic) []diagnostic.Diagnostic {
	for _, existing := range target {
		if existing == finding {
			return target
		}
	}
	return append(target, finding)
}

func formatScopeID(scope, id harness.PortableID) string {
	return fmt.Sprintf("%s/%s", scope, id)
}
