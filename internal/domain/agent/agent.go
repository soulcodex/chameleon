// Package agent owns declared agent role identity semantics.
package agent

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Declaration is one parsed declared agent source.
type Declaration struct {
	Path     string
	Metadata guidance.Metadata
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
				"agent.duplicate_id", declaration.Path, declaration.Metadata.IDPos,
				"Declared agent id is used by more than one agent source.",
				"Keep each declared agent id unique within the managed agent scope.",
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
			"agent.profile_type", declaration.Path, m.TypePos,
			"Chameleon agent profile requires frontmatter type Agent for declared agent sources.",
			"Add or update frontmatter with type Agent, or remove the entry from locations.agents.entries.",
		))
	}
	switch {
	case !m.IDPresent:
		findings = append(findings, diagnostic.NewError(
			"agent.id_required", declaration.Path, diagnostic.Position{},
			"Declared agent requires a literal id field in frontmatter.",
			"Add a portable lower-case id to the agent frontmatter.",
		))
	case !m.IDIsString || !harness.ValidPortableID(m.ID):
		findings = append(findings, diagnostic.NewError(
			"agent.id_invalid", declaration.Path, m.IDPos,
			"Declared agent id must be a portable lower-case identifier.",
			"Use a lower-case portable id beginning with a letter.",
		))
	}
	findings = append(findings, guidance.CheckStatus(declaration.Path, "agent.draft", "agent.deprecated", m)...)
	return findings
}
