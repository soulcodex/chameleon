package agent

import (
	"github.com/soulcodex/chameleon/internal/application/source"
	agentdomain "github.com/soulcodex/chameleon/internal/domain/agent"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func harnessPath(manifest harness.Manifest, rel harness.RelativePath) string {
	return source.HarnessPath(manifest.Locations.Agents.Folder, rel)
}

func validateSources(manifest harness.Manifest, sources []source.Document) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	declarations := make([]agentdomain.Declaration, 0, len(sources))
	for _, document := range sources {
		path := harnessPath(manifest, document.Path)
		conflicts = append(conflicts, diagnostic.Errors(document.Findings)...)
		if document.Document.ParseOK {
			declarations = append(declarations, agentdomain.Declaration{
				Path:     path,
				Metadata: document.Document.Metadata,
				Body:     document.Document.Body,
			})
		}
		conflicts = append(conflicts, harness.MarkdownBudgetFindings(manifest.Markdown, path, document.Raw)...)
	}
	for _, finding := range agentdomain.CheckDeclarations(declarations) {
		if finding.Severity == diagnostic.Error {
			conflicts = append(conflicts, finding)
		}
	}
	return conflicts
}

func matchingEntries(entries []source.EntrySnapshot, id harness.PortableID) []source.EntrySnapshot {
	matches := make([]source.EntrySnapshot, 0)
	for _, entry := range entries {
		metadata := entry.Document.Metadata
		if !entry.Document.ParseOK || !metadata.IDPresent || !metadata.IDIsString {
			continue
		}
		if metadata.ID == string(id) {
			matches = append(matches, entry)
		}
	}
	return matches
}

func discoveredIdentityConflicts(snapshot source.Snapshot, id harness.PortableID) []diagnostic.Diagnostic {
	registered := make(map[harness.RelativePath]bool, len(snapshot.Manifest.Locations.Agents.Entries))
	for _, entry := range snapshot.Manifest.Locations.Agents.Entries {
		registered[entry] = true
	}
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, scanned := range snapshot.Scan.Sources {
		if registered[scanned.Path] {
			continue
		}
		metadata := scanned.Document.Metadata
		if !scanned.Document.ParseOK || !metadata.IDPresent || !metadata.IDIsString || metadata.ID != string(id) {
			continue
		}
		conflicts = append(conflicts, diagnostic.NewError(
			codeDuplicateID, harnessPath(snapshot.Manifest, scanned.Path), metadata.IDPos,
			messageScannedDuplicateID, fixScannedDuplicateID,
		))
	}
	return conflicts
}
