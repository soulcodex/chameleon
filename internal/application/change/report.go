package change

import (
	"context"
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// Report distinguishes proposed, committed, failed and remaining actions.
type Report struct {
	DryRun    bool
	Conflicts []diagnostic.Diagnostic
	Warnings  []diagnostic.Diagnostic
	Proposed  []Summary
	Committed []Summary
	Failed    []Summary
	Remaining []Summary
}

// HasConflicts reports whether a preflight or ownership conflict stopped mutation.
func (r Report) HasConflicts() bool {
	return len(r.Conflicts) > 0
}

// Renderable reports whether a report carries user-visible outcome state.
func (r Report) Renderable() bool {
	return r.DryRun || r.HasConflicts() || len(r.Warnings) > 0 || len(r.Proposed) > 0 ||
		len(r.Committed) > 0 || len(r.Failed) > 0 || len(r.Remaining) > 0
}

func (r *Report) applyOutcome(outcome Outcome) {
	r.Committed = outcome.Committed
	r.Failed = outcome.Failed
	r.Remaining = outcome.Remaining
}

// SortConflicts stably orders mutation conflicts without normalizing severity.
func SortConflicts(conflicts []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	ordered := append([]diagnostic.Diagnostic(nil), conflicts...)
	sort.SliceStable(ordered, func(i, j int) bool {
		left, right := ordered[i], ordered[j]
		if left.Path != right.Path {
			return left.Path < right.Path
		}
		if left.Code != right.Code {
			return left.Code < right.Code
		}
		if left.Line != right.Line {
			return left.Line < right.Line
		}
		if left.Column != right.Column {
			return left.Column < right.Column
		}
		return left.Message < right.Message
	})
	return ordered
}

// Committer commits one already-decided mutation plan at an owned root.
type Committer interface {
	Commit(ctx context.Context, root string, plan Plan) (Outcome, error)
}

// Execute runs dry-run or commit handling for an already-decided plan without sorting it.
func Execute(ctx context.Context, committer Committer, root string, dryRun bool, plan Plan) (Report, error) {
	report := Report{DryRun: dryRun, Proposed: plan.Summarize()}
	if dryRun || len(plan.Actions) == 0 {
		return report, nil
	}
	outcome, err := committer.Commit(ctx, root, plan)
	report.applyOutcome(outcome)
	return report, err
}
