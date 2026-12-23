package check

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/agent"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

func domainFindings(snapshot Snapshot, presence mcpdomain.EnvPresence) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	findings = append(findings, lineBudgetFindings(snapshot)...)
	findings = append(findings, conceptProfileFindings(snapshot)...)
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Skills)
	findings = append(findings, evidence.IntegrityFindings()...)
	findings = append(findings, skilldomain.DefaultProfileFindings(snapshot.Manifest.Locations.Skills)...)
	if len(snapshot.Manifest.MCP.Servers) > 0 {
		findings = append(findings, mcpdomain.Findings(
			snapshot.Manifest.MCP, presence, snapshot.MCPDirectoryStates,
		)...)
	}
	return findings
}

func lineBudgetFindings(snapshot Snapshot) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	for _, resource := range snapshot.Resources {
		if !isMarkdownKind(resource.Kind) {
			continue
		}
		findings = append(findings, harness.MarkdownBudgetFindings(
			snapshot.Manifest.Markdown, resource.Path, resource.Raw,
		)...)
	}
	return findings
}

func isMarkdownKind(kind ResourceKind) bool {
	switch kind {
	case ResourceRule, ResourceAgent, ResourceRootMarkdown:
		return true
	case ResourceSkillMarkdown, ResourceAdapterSettings:
		return false
	default:
		return false
	}
}

func conceptProfileFindings(snapshot Snapshot) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	agents := make([]agent.Declaration, 0)
	for _, resource := range snapshot.Resources {
		if resource.Document == nil || !resource.Document.ParseOK {
			continue
		}
		switch resource.Kind {
		case ResourceRule:
			findings = append(findings, guidance.CheckRule(resource.Path, resource.Document.Metadata, resource.Document.Body)...)
		case ResourceAgent:
			agents = append(agents, agent.Declaration{
				Path:     resource.Path,
				Metadata: resource.Document.Metadata,
				Body:     resource.Document.Body,
			})
		case ResourceSkillMarkdown, ResourceRootMarkdown, ResourceAdapterSettings:
		}
	}
	findings = append(findings, agent.CheckDeclarations(agents)...)
	return findings
}

func buildReport(findings []diagnostic.Diagnostic) Report {
	report := Report{
		Errors:   make([]diagnostic.Diagnostic, 0),
		Warnings: make([]diagnostic.Diagnostic, 0),
	}
	for _, finding := range findings {
		if finding.Severity == diagnostic.Error {
			report.Errors = append(report.Errors, finding)
			continue
		}
		if finding.Severity == diagnostic.Warning {
			report.Warnings = append(report.Warnings, finding)
			continue
		}
		finding.Severity = diagnostic.Error
		report.Errors = append(report.Errors, finding)
	}
	sortDiagnostics(report.Errors)
	sortDiagnostics(report.Warnings)
	return report
}

func sortDiagnostics(findings []diagnostic.Diagnostic) {
	sort.Slice(findings, func(i, j int) bool {
		left, right := findings[i], findings[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Line != right.Line {
			return left.Line < right.Line
		}
		if left.Column != right.Column {
			return left.Column < right.Column
		}
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		if left.Message != right.Message {
			return left.Message < right.Message
		}
		return left.Fix < right.Fix
	})
}
