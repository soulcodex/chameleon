package mcp

import (
	"context"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// Delete removes exactly one MCP declaration selected by portable id.
func (s *Service) Delete(ctx context.Context, request DeleteRequest) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	id, err := mcpdomain.ParseID(request.ID)
	if err != nil {
		return Report{}, err
	}
	snapshot, err := s.store.LoadMCP(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	if mcpdomain.IndexOf(snapshot.Manifest.MCP, id) < 0 {
		return Report{DryRun: request.DryRun}, nil
	}
	edit, err := s.editor.RemoveServer(snapshot.ManifestSnapshot.Data, id)
	if err != nil {
		return Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return Report{}, errManifestUnchanged
	}
	if proposed := s.proposedConflicts(edit.Manifest, snapshot.CwdStates); len(proposed) > 0 {
		return conflictReport(request.DryRun, proposed), nil
	}
	return s.finish(ctx, snapshot, request.DryRun, edit)
}
