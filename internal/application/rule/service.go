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

func conflictReport(dryRun bool, conflicts []diagnostic.Diagnostic) change.Report {
	return change.Report{DryRun: dryRun, Conflicts: change.SortConflicts(conflicts)}
}

func (s *Service) finish(ctx context.Context, root string, dryRun bool, actions []change.Action) (change.Report, error) {
	change.SortActions(actions)
	return change.Execute(ctx, s.store, root, dryRun, change.Plan{Actions: actions})
}
