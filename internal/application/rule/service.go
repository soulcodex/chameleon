package rule

import (
	"context"
	"errors"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// ErrUnsupportedFormat rejects any add source format other than Markdown.
var ErrUnsupportedFormat = errors.New("rules add --format supports only markdown")

var errMembershipUnchanged = errors.New("rule membership editor produced no change for a requested edit")

// Service owns rule source creation, deletion and selected reconciliation planning.
type Service struct {
	store    Store
	editor   source.MembershipEditor
	markdown Markdown
	planner  initialize.RoutingPlanner
}

// NewService constructs the rule use case from its narrow consumed ports.
func NewService(store Store, editor source.MembershipEditor, markdown Markdown, planner initialize.RoutingPlanner) *Service {
	return &Service{store: store, editor: editor, markdown: markdown, planner: planner}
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
