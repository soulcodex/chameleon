package mcp

import (
	"context"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// Add validates one harness-relative YAML server object and appends it disabled by ID.
func (s *Service) Add(ctx context.Context, request AddRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	id, err := mcpdomain.ParseID(request.ID)
	if err != nil {
		return change.Report{}, err
	}
	rel, err := harness.ParseRelativePath(strings.TrimPrefix(request.File, "./"))
	if err != nil {
		return change.Report{}, ErrImportPath
	}
	snapshot, err := s.store.LoadMCP(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	if mcpdomain.IndexOf(snapshot.Manifest.MCP, id) >= 0 {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeDuplicateID, manifestName, messageDuplicateID, fixDuplicateID),
		}), nil
	}
	imported, err := s.store.ReadImport(ctx, request.Selection, rel)
	if err != nil {
		return change.Report{}, err
	}
	if importConflicts := diagnostic.Errors(imported.Findings); len(importConflicts) > 0 {
		return conflictReport(request.DryRun, importConflicts), nil
	}
	importPath := string(rel)
	server, parseFindings, err := s.parser.ParseServer(imported.Data, importPath)
	if err != nil {
		return change.Report{}, err
	}
	if parseConflicts := diagnostic.Errors(parseFindings); len(parseConflicts) > 0 {
		return conflictReport(request.DryRun, parseConflicts), nil
	}
	if server.ID != "" && server.ID != id {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeIDMismatch, importPath, messageIDMismatch, fixIDMismatch),
		}), nil
	}
	server.ID = id
	server.Enabled = false
	states := copyDirectoryStates(snapshot.CwdStates)
	if server.Transport == harness.MCPTransportStdio && server.WorkingDirectory.Kind == harness.MCPWorkingDirectoryRelative {
		state, err := s.store.DirectoryState(ctx, request.Selection, server.WorkingDirectory.Path)
		if err != nil {
			return change.Report{}, err
		}
		states[server.ID] = state
	}
	edit, err := s.editor.AddServer(snapshot.ManifestSnapshot.Data, imported.Data, importPath, server)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	if proposed := s.proposedConflicts(edit.Manifest, states); len(proposed) > 0 {
		return conflictReport(request.DryRun, proposed), nil
	}
	return s.finish(ctx, snapshot, request.DryRun, edit)
}
