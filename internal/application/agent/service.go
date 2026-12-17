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

func conflictReport(dryRun bool, conflicts []diagnostic.Diagnostic) Report {
	return Report{DryRun: dryRun, Conflicts: sortConflicts(conflicts)}
}

func (s *Service) finish(ctx context.Context, root string, dryRun bool, actions []change.Action) (Report, error) {
	sortActions(actions)
	plan := change.Plan{Actions: actions}
	report := Report{DryRun: dryRun, Proposed: plan.Summarize()}
	if dryRun || len(actions) == 0 {
		return report, nil
	}
	outcome, err := s.store.Commit(ctx, root, plan)
	applyOutcome(&report, outcome)
	return report, err
}
