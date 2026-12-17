package rule

import (
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

func harnessPath(manifest harness.Manifest, rel harness.RelativePath) string {
	return source.HarnessPath(manifest.Locations.Rules.Folder, rel)
}

func validateSources(manifest harness.Manifest, sources []source.Document) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, document := range sources {
		path := harnessPath(manifest, document.Path)
		conflicts = append(conflicts, diagnostic.Errors(document.Findings)...)
		if document.Document.ParseOK {
			for _, finding := range guidance.CheckRule(path, document.Document.Metadata, document.Document.Body) {
				if finding.Severity == diagnostic.Error {
					conflicts = append(conflicts, finding)
				}
			}
		}
		conflicts = append(conflicts, harness.MarkdownBudgetFindings(manifest.Markdown, path, document.Raw)...)
	}
	return conflicts
}

func buildRoutingPlan(manifest harness.Manifest, sources []source.Document) routing.Plan {
	rules := make([]routing.Rule, 0, len(sources))
	for _, document := range sources {
		rules = append(rules, routing.Rule{
			Path:     harness.ResourcePath(harnessPath(manifest, document.Path)),
			Metadata: document.Document.Metadata,
			Body:     document.Document.Body,
		})
	}
	return routing.Build(rules)
}
