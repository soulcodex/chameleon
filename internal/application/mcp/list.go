package mcp

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// Lister returns safe ordered MCP summaries from a read-only snapshot capability.
type Lister struct {
	reader Reader
}

// NewLister constructs the read-only MCP list use case.
func NewLister(reader Reader) Lister {
	return Lister{reader: reader}
}

// List returns safe ordered MCP summaries without fetching, writing or probing servers.
func (l Lister) List(ctx context.Context, request ListRequest) (ListReport, error) {
	if err := ctx.Err(); err != nil {
		return ListReport{}, err
	}
	var filter mcpdomain.Summary
	hasFilter := request.ID != ""
	if hasFilter {
		id, err := mcpdomain.ParseID(request.ID)
		if err != nil {
			return ListReport{}, err
		}
		filter.ID = id
	}
	snapshot, err := l.reader.LoadMCP(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return ListReport{}, err
	}
	conflicts := diagnostic.Errors(snapshot.Findings)
	if !snapshot.ManifestValid && len(conflicts) == 0 {
		conflicts = append(conflicts, conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if len(conflicts) > 0 {
		return ListReport{Conflicts: change.SortConflicts(conflicts)}, nil
	}
	summaries := mcpdomain.Summaries(snapshot.Manifest.MCP)
	if !hasFilter {
		return ListReport{Summaries: summaries}, nil
	}
	for _, summary := range summaries {
		if summary.ID == filter.ID {
			return ListReport{Summaries: []mcpdomain.Summary{summary}}, nil
		}
	}
	return ListReport{Conflicts: []diagnostic.Diagnostic{
		conflict(codeNotFound, manifestName, messageNotFound, fixNotFound),
	}}, nil
}
