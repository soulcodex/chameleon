// Package agent owns declared agent role identity semantics.
package agent

import (
	"bytes"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeProfileType         = "agent.profile_type"
	codeIDRequired          = "agent.id_required"
	codeIDInvalid           = "agent.id_invalid"
	codeDuplicateID         = "agent.duplicate_id"
	codeDescriptionRequired = "agent.description_required"
	codeBodyRequired        = "agent.body_required"

	messageProfileType         = "Chameleon agent profile requires frontmatter type Agent for declared agent sources."
	messageIDRequired          = "Declared agent requires a literal id field in frontmatter."
	messageIDInvalid           = "Declared agent id must be a portable lower-case identifier."
	messageDuplicateID         = "Declared agent id is used by more than one agent source."
	messageDescriptionRequired = "Active declared agent requires a non-whitespace description."
	messageBodyRequired        = "Active declared agent requires a non-whitespace body."

	fixProfileType         = "Add or update frontmatter with type Agent, or remove the entry from locations.agents.entries."
	fixIDRequired          = "Add a portable lower-case id to the agent frontmatter."
	fixIDInvalid           = "Use a lower-case portable id beginning with a letter."
	fixDuplicateID         = "Keep each declared agent id unique within the managed agent scope."
	fixDescriptionRequired = "Add a meaningful description in frontmatter, or set status to draft until the active agent is complete."
	fixBodyRequired        = "Add agent body content, or set status to draft until the active agent is complete."
)

// Declaration is one parsed declared agent source.
type Declaration struct {
	Path     string
	Metadata guidance.Metadata
	Body     []byte
}

// CheckDeclarations validates declared agent profiles and duplicate role IDs.
func CheckDeclarations(declarations []Declaration) []diagnostic.Diagnostic {
	ordered := append([]Declaration(nil), declarations...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	findings := make([]diagnostic.Diagnostic, 0)
	owners := make(map[string]string, len(ordered))
	for _, declaration := range ordered {
		findings = append(findings, checkOne(declaration)...)
		id := declaration.Metadata.ID
		if !declaration.Metadata.IDPresent || !declaration.Metadata.IDIsString || id == "" {
			continue
		}
		if _, exists := owners[id]; exists {
			findings = append(findings, diagnostic.NewError(
				codeDuplicateID, declaration.Path, declaration.Metadata.IDPos,
				messageDuplicateID, fixDuplicateID,
			))
			continue
		}
		owners[id] = declaration.Path
	}
	return findings
}

func checkOne(declaration Declaration) []diagnostic.Diagnostic {
	m := declaration.Metadata
	findings := make([]diagnostic.Diagnostic, 0)
	if !m.TypeInvalid && (m.Type != "Agent" || !m.TypePresent) {
		findings = append(findings, diagnostic.NewError(
			codeProfileType, declaration.Path, m.TypePos,
			messageProfileType, fixProfileType,
		))
	}
	switch {
	case !m.IDPresent:
		findings = append(findings, diagnostic.NewError(
			codeIDRequired, declaration.Path, diagnostic.Position{},
			messageIDRequired, fixIDRequired,
		))
	case !m.IDIsString || !harness.ValidPortableID(m.ID):
		findings = append(findings, diagnostic.NewError(
			codeIDInvalid, declaration.Path, m.IDPos,
			messageIDInvalid, fixIDInvalid,
		))
	}
	findings = append(findings, guidance.CheckStatus(declaration.Path, "agent.draft", "agent.deprecated", m)...)
	if IsActiveAgentProfile(m) {
		findings = append(findings, activeProfileFindings(declaration)...)
	}
	return findings
}

// IsActiveAgentProfile reports whether declared frontmatter is a present valid Agent profile with stable status.
func IsActiveAgentProfile(m guidance.Metadata) bool {
	if m.TypeInvalid || !m.TypePresent || m.Type != "Agent" {
		return false
	}
	return !m.StatusInvalid && m.Status == guidance.StatusStable
}

func activeProfileFindings(declaration Declaration) []diagnostic.Diagnostic {
	m := declaration.Metadata
	findings := make([]diagnostic.Diagnostic, 0)
	if strings.TrimSpace(m.Description) == "" {
		findings = append(findings, diagnostic.NewError(
			codeDescriptionRequired, declaration.Path, m.DescriptionPos,
			messageDescriptionRequired, fixDescriptionRequired,
		))
	}
	if len(bytes.TrimSpace(declaration.Body)) == 0 {
		findings = append(findings, diagnostic.NewError(
			codeBodyRequired, declaration.Path, diagnostic.Position{},
			messageBodyRequired, fixBodyRequired,
		))
	}
	return findings
}
