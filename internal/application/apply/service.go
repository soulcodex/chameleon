// Package apply owns explicit selected-target reconciliation planning and commit orchestration.
package apply

import (
	"context"
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// Request is one explicit apply invocation.
type Request struct {
	Selection      source.RootSelection
	Target         source.TargetSelection
	Adapter        string
	Profile        string
	OmitRouterFile bool
	DryRun         bool
}

// Store is the source loading and ordered cross-root commit capability used by explicit apply.
type Store interface {
	LoadApply(ctx context.Context, selection source.RootSelection) (synchronize.Snapshot, error)
	CommitMulti(ctx context.Context, plan change.MultiPlan) (change.Outcome, error)
}

// TargetPlanInput carries the portable rendering view consumed by one target planner.
type TargetPlanInput struct {
	Target          source.TargetSelection
	Render          synchronize.RenderInput
	SelectedProfile string
}

// TargetPlan is the read-only target planning result combined with source actions by apply.
type TargetPlan struct {
	Root          change.RootPlan
	SourceActions []change.Action
	TargetActions []change.Action
	FinalActions  []change.Action
	Findings      []diagnostic.Diagnostic
}

// TargetPlanner resolves a selected target and plans it read-only from portable desired state.
type TargetPlanner interface {
	PlanTarget(ctx context.Context, input TargetPlanInput) (TargetPlan, error)
}

// Service owns explicit apply planning and commit orchestration.
type Service struct {
	store    Store
	planner  initialize.RoutingPlanner
	editor   synchronize.ManifestEditor
	presence mcpdomain.EnvPresence
	targets  TargetPlanner
}

// NewService constructs the explicit apply use case from narrow consumed capabilities.
func NewService(
	store Store,
	planner initialize.RoutingPlanner,
	editor synchronize.ManifestEditor,
	presence mcpdomain.EnvPresence,
	targets TargetPlanner,
) *Service {
	return &Service{
		store:    store,
		planner:  planner,
		editor:   editor,
		presence: presence,
		targets:  targets,
	}
}

// Apply validates every source and selected-root target before one ordered cross-root commit.
func (s *Service) Apply(ctx context.Context, request Request) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	if request.Adapter != "" && request.Adapter != synchronize.AdapterOpenCode {
		return change.Report{}, synchronize.ErrUnsupportedAdapter
	}
	requestedProfile, err := synchronize.ParseRequestedProfile(request.Profile)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadApply(ctx, request.Selection)
	if err != nil {
		return change.Report{}, err
	}
	prepared, conflicts, err := synchronize.Prepare(snapshot, synchronize.PreparationOptions{
		Planner:          s.planner,
		Editor:           s.editor,
		Presence:         s.presence,
		RequestedProfile: requestedProfile,
		OmitRouterFile:   request.OmitRouterFile,
	})
	if err != nil {
		return change.Report{}, err
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	targetPlan, err := s.targets.PlanTarget(ctx, TargetPlanInput{
		Target:          request.Target,
		Render:          prepared.RenderInput,
		SelectedProfile: prepared.SelectedProfile,
	})
	if err != nil {
		return change.Report{}, err
	}
	errorsList, warnings := splitFindings(targetPlan.Findings)
	if len(errorsList) > 0 {
		return conflictReport(request.DryRun, targetPlan.Findings), nil
	}
	plan := combinePlan(snapshot, prepared, targetPlan)
	report, err := change.ExecuteMulti(ctx, s.store, plan, request.DryRun)
	report.Warnings = change.SortDiagnostics(warnings)
	return report, err
}

func combinePlan(
	snapshot synchronize.Snapshot,
	prepared synchronize.Prepared,
	targetPlan TargetPlan,
) change.MultiPlan {
	sourceRoot := filepath.Clean(snapshot.Root)
	actions := make([]change.Action, 0,
		len(prepared.RoutingActions)+len(targetPlan.SourceActions)+len(targetPlan.TargetActions)+len(targetPlan.FinalActions)+1)
	if prepared.ManifestAction != nil {
		action := *prepared.ManifestAction
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	for _, action := range prepared.RoutingActions {
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	for _, action := range targetPlan.SourceActions {
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	for _, action := range targetPlan.TargetActions {
		action.Scope = change.ScopeTarget
		actions = append(actions, action)
	}
	for _, action := range targetPlan.FinalActions {
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	return change.MultiPlan{
		Roots: []change.RootPlan{
			{Scope: change.ScopeSource, Path: sourceRoot},
			{
				Scope:              change.ScopeTarget,
				Path:               targetPlan.Root.Path,
				MissingDirectories: append([]string(nil), targetPlan.Root.MissingDirectories...),
			},
		},
		Actions: actions,
	}
}

func conflictReport(dryRun bool, findings []diagnostic.Diagnostic) change.Report {
	errorsList, warnings := splitFindings(findings)
	return change.Report{
		DryRun:    dryRun,
		Conflicts: change.SortDiagnostics(errorsList),
		Warnings:  change.SortDiagnostics(warnings),
	}
}

func splitFindings(findings []diagnostic.Diagnostic) ([]diagnostic.Diagnostic, []diagnostic.Diagnostic) {
	errorsList := make([]diagnostic.Diagnostic, 0)
	warnings := make([]diagnostic.Diagnostic, 0)
	for _, finding := range findings {
		if finding.Severity == diagnostic.Error {
			errorsList = append(errorsList, finding)
			continue
		}
		warnings = append(warnings, finding)
	}
	return errorsList, warnings
}
