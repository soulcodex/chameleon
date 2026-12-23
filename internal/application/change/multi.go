package change

import (
	"context"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// RootPlan names one apply root and any exclusive directory creation chain required before it opens.
type RootPlan struct {
	Scope              Scope
	Path               string
	MissingDirectories []string
}

// MultiPlan carries one ordered cross-root mutation plan.
type MultiPlan struct {
	Roots   []RootPlan
	Actions []Action
}

// Empty reports whether the plan has no root creation work and no actions.
func (p MultiPlan) Empty() bool {
	if len(p.Actions) > 0 {
		return false
	}
	for _, root := range p.Roots {
		if len(root.MissingDirectories) > 0 {
			return false
		}
	}
	return true
}

// Summarize returns the content-free ordered proposal including missing root directories.
func (p MultiPlan) Summarize() []Summary {
	summaries := make([]Summary, 0, len(p.Actions))
	for _, root := range p.Roots {
		for _, path := range root.MissingDirectories {
			summaries = append(summaries, Summary{Kind: Directory, Scope: root.Scope, Path: path})
		}
	}
	summaries = append(summaries, Summarize(p.Actions)...)
	return summaries
}

// MultiCommitter commits one already-decided cross-root plan.
type MultiCommitter interface {
	CommitMulti(ctx context.Context, plan MultiPlan) (Outcome, error)
}

// ExecuteMulti runs dry-run or cross-root commit handling for an already-decided plan.
func ExecuteMulti(ctx context.Context, committer MultiCommitter, plan MultiPlan, dryRun bool) (Report, error) {
	report := Report{DryRun: dryRun, Proposed: plan.Summarize()}
	if dryRun || plan.Empty() {
		return report, nil
	}
	outcome, err := committer.CommitMulti(ctx, plan)
	report.applyOutcome(outcome)
	return report, err
}

// SortDiagnostics returns a deterministic copy of findings using existing mutation ordering.
func SortDiagnostics(findings []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	return SortConflicts(findings)
}
