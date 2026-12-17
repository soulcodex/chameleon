package initialize

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

// Service owns safe init and reusable lazy-routing updates.
type Service struct {
	store     Store
	generator Generator
	renderer  Renderer
	planner   RoutingPlanner
}

// NewService constructs the use case from small injected ports.
func NewService(store Store, generator Generator, renderer Renderer) *Service {
	return &Service{store: store, generator: generator, renderer: renderer, planner: NewRoutingPlanner(renderer)}
}

// Init validates the complete proposed harness before creating directories or files.
func (s *Service) Init(ctx context.Context, request Request) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if request.Selection.Positional != "" && request.Selection.Explicit {
		return Report{}, ErrAmbiguousRoot
	}
	mode := harness.RouterFile
	if request.OmitRouterFile {
		mode = harness.RouterInline
	}
	manifestData, err := s.generator.FreshManifest(mode)
	if err != nil {
		return Report{}, err
	}
	lockData, err := s.generator.FreshLock()
	if err != nil {
		return Report{}, err
	}
	snapshot, err := s.store.Inspect(ctx, request.Selection)
	if err != nil {
		return Report{}, err
	}
	conflicts := initConflicts(snapshot)
	if len(conflicts) > 0 {
		return Report{DryRun: request.DryRun, Conflicts: sortConflicts(conflicts)}, nil
	}
	routingConflicts, routingActions := s.planner.Plan(RoutingInput{
		Agents: snapshot.Agents,
		Router: snapshot.Router,
		Mode:   mode,
		Plan:   routing.Plan{},
		Policy: harness.DefaultManifest().Markdown,
	})
	if len(routingConflicts) > 0 {
		return Report{DryRun: request.DryRun, Conflicts: sortConflicts(routingConflicts)}, nil
	}
	actions := make([]change.Action, 0)
	actions = append(actions, createAction(manifestName, manifestData), createAction(lockName, lockData))
	gitignoreEOL := "\n"
	if snapshot.Gitignore.Exists {
		gitignoreEOL = s.renderer.LineEnding(snapshot.Gitignore.Data)
	}
	if action, changed := ensureStateIgnore(snapshot.Gitignore, harness.DefaultStateFolder, gitignoreEOL); changed {
		actions = append(actions, action)
	}
	actions = append(actions, routingActions...)
	sortActions(actions)
	plan := change.Plan{Actions: actions}
	if !snapshot.RootExists {
		plan.RootCreate = true
		plan.Actions = append([]change.Action{{Kind: change.Directory, Path: change.RootPath}}, actions...)
	}
	proposed := plan.Summarize()
	report := Report{DryRun: request.DryRun, Proposed: proposed}
	if request.DryRun {
		return report, nil
	}
	outcome, err := s.store.Commit(ctx, snapshot.Root, plan)
	applyOutcome(&report, outcome)
	return report, err
}

// RefreshRouting recomputes lazy routing for the current manifest and commits owned changes.
func (s *Service) RefreshRouting(ctx context.Context, request RefreshRequest) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	if request.Selection.Positional != "" && request.Selection.Explicit {
		return Report{}, ErrAmbiguousRoot
	}
	snapshot, err := s.store.LoadRouting(ctx, request.Selection)
	if err != nil {
		return Report{}, err
	}
	conflicts := errorFindings(snapshot.Findings)
	if !snapshot.ManifestValid && len(conflicts) == 0 {
		conflicts = append(conflicts, conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if len(conflicts) > 0 {
		return Report{Conflicts: sortConflicts(conflicts)}, nil
	}
	for _, document := range snapshot.Rules {
		for _, finding := range guidance.CheckRule(string(document.Path), document.Metadata, document.Body) {
			if finding.Severity == diagnostic.Error {
				conflicts = append(conflicts, finding)
			}
		}
	}
	conflicts = append(conflicts, targetConflicts(snapshot.Agents, snapshot.Router)...)
	if len(conflicts) > 0 {
		return Report{Conflicts: sortConflicts(conflicts)}, nil
	}
	routingRules := make([]routing.Rule, 0, len(snapshot.Rules))
	for _, document := range snapshot.Rules {
		routingRules = append(routingRules, routing.Rule{
			Path:     document.Path,
			Metadata: document.Metadata,
			Body:     document.Body,
		})
	}
	routingConflicts, actions := s.planner.Plan(RoutingInput{
		Agents: snapshot.Agents,
		Router: snapshot.Router,
		Mode:   snapshot.Manifest.Router,
		Plan:   routing.Build(routingRules),
		Policy: snapshot.Manifest.Markdown,
	})
	if len(routingConflicts) > 0 {
		return Report{Conflicts: sortConflicts(routingConflicts)}, nil
	}
	report := Report{Proposed: change.Summarize(actions)}
	if len(actions) == 0 {
		return report, nil
	}
	outcome, err := s.store.Commit(ctx, snapshot.Root, change.Plan{Actions: actions})
	applyOutcome(&report, outcome)
	return report, err
}

func applyOutcome(report *Report, outcome change.Outcome) {
	report.Committed = outcome.Committed
	report.Failed = outcome.Failed
	report.Remaining = outcome.Remaining
}
