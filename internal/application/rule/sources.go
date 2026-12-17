package rule

import (
	"fmt"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

type sourceDocument struct {
	Path     harness.RelativePath
	Raw      []byte
	Document check.Document
	Findings []diagnostic.Diagnostic
}

func sourceFromEntry(entry EntrySnapshot) sourceDocument {
	return sourceDocument{
		Path:     entry.Path,
		Raw:      entry.Raw,
		Document: entry.Document,
		Findings: entry.Findings,
	}
}

func sourceFromScanned(source ScannedSource) sourceDocument {
	return sourceDocument{
		Path:     source.Path,
		Raw:      source.Raw,
		Document: source.Document,
		Findings: source.Findings,
	}
}

func harnessPath(manifest harness.Manifest, rel harness.RelativePath) string {
	return string(harness.ResolveResource(manifest.Locations.Rules.Folder, rel))
}

func validateSources(manifest harness.Manifest, sources []sourceDocument) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, source := range sources {
		path := harnessPath(manifest, source.Path)
		conflicts = append(conflicts, errorFindings(source.Findings)...)
		if source.Document.ParseOK {
			for _, finding := range guidance.CheckRule(path, source.Document.Metadata, source.Document.Body) {
				if finding.Severity == diagnostic.Error {
					conflicts = append(conflicts, finding)
				}
			}
		}
		conflicts = append(conflicts, sourceBudgetConflicts(manifest, path, source.Raw)...)
	}
	return conflicts
}

func sourceBudgetConflicts(manifest harness.Manifest, path string, raw []byte) []diagnostic.Diagnostic {
	limit, enabled := manifest.Markdown.LimitFor(harness.RelativePath(path))
	if !enabled {
		return nil
	}
	count := harness.CountPhysicalLines(raw)
	if count <= limit {
		return nil
	}
	return []diagnostic.Diagnostic{conflict(
		codeMarkdownOverLimit, path,
		fmt.Sprintf(messageOverLineLimit, count, limit),
		fmt.Sprintf(fixOverLineLimit, limit),
	)}
}

func buildRoutingPlan(manifest harness.Manifest, sources []sourceDocument) routing.Plan {
	rules := make([]routing.Rule, 0, len(sources))
	for _, source := range sources {
		rules = append(rules, routing.Rule{
			Path:     harness.ResourcePath(harnessPath(manifest, source.Path)),
			Metadata: source.Document.Metadata,
			Body:     source.Document.Body,
		})
	}
	return routing.Build(rules)
}
