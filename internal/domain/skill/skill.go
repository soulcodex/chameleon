// Package skill owns portable skill metadata, identity, lock and profile policy.
package skill

import (
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// SkillFileName is the required root metadata file of a skill payload tree.
const SkillFileName = "SKILL.md"

const (
	codeMetadataName        = "skill.metadata_name"
	codeMetadataDescription = "skill.metadata_description"
	messageMetadataName     = "Skill metadata requires a non-whitespace string name."
	messageMetadataDesc     = "Skill metadata requires a non-whitespace string description."
	fixMetadata             = "Add a meaningful string name and description to the SKILL.md frontmatter."
)

// Metadata holds portable skill name and description intent without OKF interpretation.
type Metadata struct {
	Name               string
	NamePresent        bool
	NameString         bool
	Description        string
	DescriptionPresent bool
	DescriptionString  bool
}

// CheckMetadata requires meaningful string name and description metadata.
func CheckMetadata(meta Metadata, path string) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	if !meta.NamePresent || !meta.NameString || strings.TrimSpace(meta.Name) == "" {
		findings = append(findings, diagnostic.NewError(
			codeMetadataName, path, diagnostic.Position{}, messageMetadataName, fixMetadata,
		))
	}
	if !meta.DescriptionPresent || !meta.DescriptionString || strings.TrimSpace(meta.Description) == "" {
		findings = append(findings, diagnostic.NewError(
			codeMetadataDescription, path, diagnostic.Position{}, messageMetadataDesc, fixMetadata,
		))
	}
	return findings
}

// Key identifies one declared skill by scope and explicit portable id.
type Key struct {
	Scope harness.PortableID
	ID    harness.PortableID
}

// EntryKey returns the scoped identity of a manifest declaration.
func EntryKey(entry harness.SkillEntry) Key {
	return Key{Scope: entry.Scope, ID: entry.ID}
}

// Destination returns the normalized scope-relative destination of a declaration.
func Destination(entry harness.SkillEntry) harness.RelativePath {
	if entry.Destination != nil {
		return *entry.Destination
	}
	return harness.RelativePath(entry.ID)
}
