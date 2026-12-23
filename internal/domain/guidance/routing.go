package guidance

import (
	"bytes"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	codeRoutingBody        = "rule.routing_body"
	codeRoutingDescription = "rule.routing_description"
	codeRoutingWhen        = "rule.routing_when"
	codeRoutingUnless      = "rule.routing_unless"
	messageRoutingBody     = "Active rule has no meaningful body content."
	messageRoutingDesc     = "Active rule has no meaningful description metadata."
	messageRoutingWhen     = "Active rule requires meaningful x-chameleon-when applicability metadata."
	messageRoutingUnless   = "Active rule requires x-chameleon-unless metadata with meaningful entries or an explicit empty list."
	fixRoutingBody         = "Add guidance body content, or set status to draft until the active rule is complete."
	fixRoutingDescription  = "Add a meaningful description in frontmatter, or set status to draft until the active rule is complete."
	fixRoutingWhen         = "List the tasks or contexts where this rule applies under x-chameleon-when."
	fixRoutingUnless       = "List exclusion contexts under x-chameleon-unless, or use an explicit empty list for no exclusions."
)

// ActiveRule reports whether a declared rule is complete active lazy-routing guidance.
func ActiveRule(m Metadata, body []byte) bool {
	if !isActiveRuleProfile(m) || m.WhenInvalid || m.UnlessInvalid {
		return false
	}
	if !meaningfulText(m.Description) || !meaningfulBody(body) {
		return false
	}
	return meaningfulWhen(m.WhenPresent, m.When) && meaningfulUnless(m.UnlessPresent, m.Unless)
}

func isActiveRuleProfile(m Metadata) bool {
	if m.TypeInvalid || !m.TypePresent || m.Type != "Guidance" {
		return false
	}
	return !m.StatusInvalid && m.Status == StatusStable
}

func routingProfileFindings(path string, m Metadata, body []byte) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	if !meaningfulBody(body) {
		findings = append(findings, diagnostic.NewError(
			codeRoutingBody, path, diagnostic.Position{}, messageRoutingBody, fixRoutingBody,
		))
	}
	if !meaningfulText(m.Description) {
		findings = append(findings, diagnostic.NewError(
			codeRoutingDescription, path, m.DescriptionPos, messageRoutingDesc, fixRoutingDescription,
		))
	}
	if !m.WhenInvalid && !meaningfulWhen(m.WhenPresent, m.When) {
		findings = append(findings, diagnostic.NewError(
			codeRoutingWhen, path, m.WhenPos, messageRoutingWhen, fixRoutingWhen,
		))
	}
	if !m.UnlessInvalid && !meaningfulUnless(m.UnlessPresent, m.Unless) {
		findings = append(findings, diagnostic.NewError(
			codeRoutingUnless, path, m.UnlessPos, messageRoutingUnless, fixRoutingUnless,
		))
	}
	return findings
}

func meaningfulText(value string) bool {
	return strings.TrimSpace(value) != ""
}

func meaningfulBody(body []byte) bool {
	return len(bytes.TrimSpace(body)) > 0
}

func meaningfulWhen(present bool, values []string) bool {
	if !present || len(values) == 0 {
		return false
	}
	return meaningfulEntries(values)
}

func meaningfulUnless(present bool, values []string) bool {
	if !present {
		return false
	}
	return meaningfulEntries(values)
}

func meaningfulEntries(values []string) bool {
	for _, value := range values {
		if !meaningfulText(value) {
			return false
		}
	}
	return true
}
