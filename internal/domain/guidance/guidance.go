// Package guidance owns selected OKF concept metadata and rule profile semantics.
package guidance

import "github.com/soulcodex/chameleon/internal/domain/diagnostic"

// Status is the selected OKF 0.3 lifecycle classification.
type Status string

const (
	// StatusStable is the default active status when status is absent.
	StatusStable Status = "stable"
	// StatusDraft is an inactive draft concept.
	StatusDraft Status = "draft"
	// StatusDeprecated is an inactive retired concept.
	StatusDeprecated Status = "deprecated"
	// StatusUnknown preserves an unrecognized or malformed status as non-active.
	StatusUnknown Status = "unknown"
)

// Document holds preserved frontmatter bytes, body bytes and parsed metadata.
type Document struct {
	HasFrontmatter bool
	RawFrontmatter []byte
	Body           []byte
	Metadata       Metadata
	ParseOK        bool
}

// Metadata holds parsed known frontmatter fields without reserialization.
type Metadata struct {
	Type           string
	TypePresent    bool
	TypeInvalid    bool
	TypePos        diagnostic.Position
	Status         Status
	StatusRaw      string
	StatusInvalid  bool
	StatusPos      diagnostic.Position
	Title          string
	Description    string
	DescriptionPos diagnostic.Position
	ID             string
	IDPresent      bool
	IDIsString     bool
	IDPos          diagnostic.Position
	When           []string
	WhenInvalid    bool
	WhenPresent    bool
	WhenPos        diagnostic.Position
	Unless         []string
	UnlessInvalid  bool
	UnlessPresent  bool
	UnlessPos      diagnostic.Position
}

// StatusFor classifies a present string status or the missing/empty default.
func StatusFor(raw string, present bool) Status {
	if !present || raw == "" {
		return StatusStable
	}
	switch raw {
	case string(StatusStable):
		return StatusStable
	case string(StatusDraft):
		return StatusDraft
	case string(StatusDeprecated):
		return StatusDeprecated
	default:
		return StatusUnknown
	}
}

// CheckStatus returns the non-active lifecycle warnings for a concept.
func CheckStatus(path, draftCode, deprecatedCode string, m Metadata) []diagnostic.Diagnostic {
	if m.StatusInvalid {
		return nil
	}
	switch m.Status {
	case StatusDraft:
		return []diagnostic.Diagnostic{diagnostic.NewWarning(
			draftCode, path, m.StatusPos,
			"Concept is a draft and is not active content.",
			"Complete review and set status to stable when the concept is ready.",
		)}
	case StatusDeprecated:
		return []diagnostic.Diagnostic{diagnostic.NewWarning(
			deprecatedCode, path, m.StatusPos,
			"Concept is deprecated and is not active content.",
			"Use a current concept or restore active status when it is maintained again.",
		)}
	case StatusUnknown:
		return []diagnostic.Diagnostic{diagnostic.NewWarning(
			"okf.status_unknown", path, m.StatusPos,
			"Concept uses an unknown OKF 0.3 status and is not active content.",
			"Use draft, stable, or deprecated as the OKF lifecycle status.",
		)}
	case StatusStable:
		return nil
	}
	return nil
}

// CheckRule applies Chameleon's declared Guidance and routing profile separately from OKF.
func CheckRule(path string, m Metadata, body []byte) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	if !m.TypeInvalid && (m.Type != "Guidance" || !m.TypePresent) {
		findings = append(findings, diagnostic.NewError(
			"rule.profile_type", path, m.TypePos,
			"Chameleon rule profile requires frontmatter type Guidance for declared rule sources.",
			"Add or update frontmatter with type Guidance, or remove the entry from locations.rules.entries.",
		))
	}
	findings = append(findings, CheckStatus(path, "rule.draft", "rule.deprecated", m)...)
	if isActiveRuleProfile(m) {
		findings = append(findings, routingProfileFindings(path, m, body)...)
	}
	return findings
}
