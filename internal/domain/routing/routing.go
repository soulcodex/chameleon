// Package routing owns the pure lazy-routing plan over active guidance.
package routing

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Rule is one declared rule source with its parsed frontmatter and body.
type Rule struct {
	Path     harness.ResourcePath
	Metadata guidance.Metadata
	Body     []byte
}

// Entry is one active complete rule rendered into lazy routing.
type Entry struct {
	Path        harness.ResourcePath
	Description string
	When        []string
	Unless      []string
}

// Plan is the deterministic lazy-routing table derived from declared rules.
type Plan struct {
	Entries []Entry
}

// Build selects only active complete guidance and sorts it by resolved path.
func Build(rules []Rule) Plan {
	entries := make([]Entry, 0)
	for _, rule := range rules {
		if !guidance.ActiveRule(rule.Metadata, rule.Body) {
			continue
		}
		entries = append(entries, Entry{
			Path:        rule.Path,
			Description: rule.Metadata.Description,
			When:        append([]string(nil), rule.Metadata.When...),
			Unless:      append([]string(nil), rule.Metadata.Unless...),
		})
	}
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Path < entries[j].Path
	})
	return Plan{Entries: entries}
}
