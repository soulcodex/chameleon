package skill

import (
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// OwnershipSchemaVersion is the single generated skills ownership receipt version.
const OwnershipSchemaVersion = 1

// OwnershipFileName is the derived downloaded-payload ownership receipt filename.
const OwnershipFileName = "skills-owned.json"

const (
	codeOwnershipInvalid     = "ownership.invalid"
	codeOwnershipDuplicate   = "ownership.duplicate_entry"
	codeOwnershipInvalidFile = "ownership.invalid_file_path"

	messageOwnershipInvalid     = "Skills ownership receipt is invalid and cannot be overwritten."
	messageOwnershipDuplicate   = "Skills ownership receipt contains duplicate scope and id or target ownership."
	messageOwnershipInvalidFile = "Skills ownership receipt contains an unsafe, duplicate or case-colliding owned file path."
	fixOwnershipInspect         = "Inspect or remove the derived ownership receipt explicitly before retrying."
)

// Ownership is the derived receipt of canonical downloaded-payload ownership.
type Ownership struct {
	SchemaVersion int
	Root          string
	Entries       []OwnershipEntry
}

// OwnershipEntry binds one declared skill identity to its canonical owned files.
type OwnershipEntry struct {
	Scope             harness.PortableID
	ID                harness.PortableID
	Target            harness.ResourcePath
	DeclarationSHA256 string
	ContentSHA256     string
	Files             []string
}

// SortOwnership returns a deterministic copy ordered by scope, id and file path.
func SortOwnership(receipt Ownership) Ownership {
	entries := append([]OwnershipEntry(nil), receipt.Entries...)
	for index := range entries {
		entries[index].Files = append([]string(nil), entries[index].Files...)
		sort.Strings(entries[index].Files)
	}
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Scope != entries[j].Scope {
			return entries[i].Scope < entries[j].Scope
		}
		return entries[i].ID < entries[j].ID
	})
	if entries == nil {
		entries = make([]OwnershipEntry, 0)
	}
	return Ownership{SchemaVersion: receipt.SchemaVersion, Root: receipt.Root, Entries: entries}
}

// ValidateOwnership reports version, identity, target and file path semantics.
func ValidateOwnership(receipt Ownership, path string) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	if receipt.SchemaVersion != OwnershipSchemaVersion || receipt.Root == "" {
		findings = append(findings, diagnostic.NewError(
			codeOwnershipInvalid, path, diagnostic.Position{}, messageOwnershipInvalid, fixOwnershipInspect,
		))
		return findings
	}
	keys := make(map[Key]bool, len(receipt.Entries))
	targets := make(map[string]string, len(receipt.Entries))
	for _, entry := range receipt.Entries {
		key := Key{Scope: entry.Scope, ID: entry.ID}
		targetKey := strings.ToLower(string(entry.Target))
		if keys[key] || entry.Target == "" {
			findings = append(findings, diagnostic.NewError(
				codeOwnershipDuplicate, path, diagnostic.Position{}, messageOwnershipDuplicate, fixOwnershipInspect,
			))
			continue
		}
		if _, exists := targets[targetKey]; exists {
			findings = append(findings, diagnostic.NewError(
				codeOwnershipDuplicate, path, diagnostic.Position{}, messageOwnershipDuplicate, fixOwnershipInspect,
			))
			continue
		}
		keys[key] = true
		targets[targetKey] = string(entry.Target)
		findings = append(findings, validateOwnedFiles(entry.Files, path)...)
	}
	return findings
}

func validateOwnedFiles(files []string, path string) []diagnostic.Diagnostic {
	if len(files) == 0 {
		return []diagnostic.Diagnostic{diagnostic.NewError(
			codeOwnershipInvalidFile, path, diagnostic.Position{}, messageOwnershipInvalidFile, fixOwnershipInspect,
		)}
	}
	findings := make([]diagnostic.Diagnostic, 0)
	seen := make(map[string]string, len(files))
	for _, file := range files {
		if !ValidResourcePath(file) {
			findings = append(findings, diagnostic.NewError(
				codeOwnershipInvalidFile, path, diagnostic.Position{}, messageOwnershipInvalidFile, fixOwnershipInspect,
			))
			continue
		}
		lower := strings.ToLower(file)
		if _, exists := seen[lower]; exists {
			findings = append(findings, diagnostic.NewError(
				codeOwnershipInvalidFile, path, diagnostic.Position{}, messageOwnershipInvalidFile, fixOwnershipInspect,
			))
			continue
		}
		seen[lower] = file
	}
	return findings
}
