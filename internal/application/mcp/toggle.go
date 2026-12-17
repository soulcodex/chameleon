package mcp

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// SetEnabled changes only the selected portable enabled intent when it differs.
func (s *Service) SetEnabled(ctx context.Context, request SetEnabledRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := mcpdomain.ParseID(request.ID)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadMCP(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	index := mcpdomain.IndexOf(snapshot.Manifest.MCP, id)
	if index < 0 {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeNotFound, manifestName, messageNotFound, fixNotFound),
		}), nil
	}
	if snapshot.Manifest.MCP.Servers[index].Enabled == request.Enabled {
		return change.Report{DryRun: request.DryRun}, nil
	}
	edit, err := s.editor.SetServerEnabled(snapshot.ManifestSnapshot.Data, id, request.Enabled)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	if proposed := s.proposedConflicts(edit.Manifest, snapshot.CwdStates); len(proposed) > 0 {
		return conflictReport(request.DryRun, proposed), nil
	}
	return s.finish(ctx, snapshot, request.DryRun, edit)
}
