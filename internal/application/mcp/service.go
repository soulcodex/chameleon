package mcp

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// Service owns portable MCP declaration management use cases.
type Service struct {
	store    Store
	editor   ManifestEditor
	parser   DeclarationParser
	presence mcpdomain.EnvPresence
}

// NewService constructs the MCP use case from its narrow consumed ports.
func NewService(store Store, editor ManifestEditor, parser DeclarationParser, presence mcpdomain.EnvPresence) *Service {
	return &Service{store: store, editor: editor, parser: parser, presence: presence}
}

func conflictReport(dryRun bool, conflicts []diagnostic.Diagnostic) change.Report {
	return change.Report{DryRun: dryRun, Conflicts: change.SortConflicts(conflicts)}
}

func (s *Service) finish(ctx context.Context, snapshot Snapshot, dryRun bool, edit ManifestEdit) (change.Report, error) {
	plan := change.Plan{Actions: []change.Action{
		change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot),
	}}
	return change.Execute(ctx, s.store, snapshot.Root, dryRun, plan)
}

func (s *Service) proposedConflicts(manifest harness.Manifest, states map[harness.PortableID]mcpdomain.DirectoryState) []diagnostic.Diagnostic {
	return diagnostic.Errors(mcpdomain.Findings(manifest.MCP, s.presence, states))
}

func copyDirectoryStates(states map[harness.PortableID]mcpdomain.DirectoryState) map[harness.PortableID]mcpdomain.DirectoryState {
	copied := make(map[harness.PortableID]mcpdomain.DirectoryState, len(states)+1)
	for id, state := range states {
		copied[id] = state
	}
	return copied
}
