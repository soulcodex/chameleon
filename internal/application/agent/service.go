package agent

import (
	"context"
	"errors"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

var errMembershipUnchanged = errors.New("agent membership editor produced no change for a requested edit")

// Service owns canonical agent source creation, deletion and category reconciliation planning.
type Service struct {
	store    source.Store
	editor   source.MembershipEditor
	markdown Markdown
}

// NewService constructs the agent use case from its narrow consumed ports.
func NewService(store source.Store, editor source.MembershipEditor, markdown Markdown) *Service {
	return &Service{store: store, editor: editor, markdown: markdown}
}

func conflictReport(dryRun bool, conflicts []diagnostic.Diagnostic) change.Report {
	return change.Report{DryRun: dryRun, Conflicts: change.SortConflicts(conflicts)}
}

func (s *Service) finish(ctx context.Context, root string, dryRun bool, actions []change.Action) (change.Report, error) {
	change.SortActions(actions)
	return change.Execute(ctx, s.store, root, dryRun, change.Plan{Actions: actions})
}
