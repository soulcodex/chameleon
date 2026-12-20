package synchronize

import (
	"context"
	"errors"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

var (
	// ErrUnsupportedAdapter reports an adapter identifier outside the M1 OpenCode support.
	ErrUnsupportedAdapter = errors.New("sync adapter must be opencode")
	// ErrProfileID reports an invalid portable profile identifier.
	ErrProfileID = errors.New("sync profile id must be a lower-case portable identifier")

	errRouterModeUnchanged = errors.New("manifest router mode edit produced no change")
	errMissingRuleSource   = errors.New("rendered routing entry lacks a declared rule source")
)

// Service owns validated offline adapter staging and one ordered commit plan.
type Service struct {
	store    Store
	planner  initialize.RoutingPlanner
	editor   ManifestEditor
	renderer Renderer
	presence mcpdomain.EnvPresence
}

// NewService constructs the sync use case from narrow consumed ports.
func NewService(
	store Store,
	planner initialize.RoutingPlanner,
	editor ManifestEditor,
	renderer Renderer,
	presence mcpdomain.EnvPresence,
) *Service {
	return &Service{
		store:    store,
		planner:  planner,
		editor:   editor,
		renderer: renderer,
		presence: presence,
	}
}

// Sync validates one complete sync input before committing routing and staging actions.
func (s *Service) Sync(ctx context.Context, request Request) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	if err := validateAdapter(request.Adapter); err != nil {
		return change.Report{}, err
	}
	requestedProfile, err := ParseRequestedProfile(request.Profile)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSync(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	if conflicts := baseConflicts(snapshot); len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	prepared, conflicts, err := Prepare(snapshot, PreparationOptions{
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
	prepared.RenderInput.OutputRoot = StageRootPath(snapshot)
	rendered, err := s.renderer.Render(prepared.RenderInput)
	if err != nil {
		return change.Report{}, err
	}
	if renderConflicts := diagnostic.Errors(rendered.Findings); len(renderConflicts) > 0 {
		return conflictReport(request.DryRun, renderConflicts), nil
	}
	stageActions, stageConflicts, err := planStage(snapshot, rendered.Files, prepared.SelectedProfile)
	if err != nil {
		return change.Report{}, err
	}
	if len(stageConflicts) > 0 {
		return conflictReport(request.DryRun, stageConflicts), nil
	}
	actions := make([]change.Action, 0, len(prepared.RoutingActions)+len(stageActions)+1)
	if prepared.ManifestAction != nil {
		actions = append(actions, *prepared.ManifestAction)
	}
	actions = append(actions, prepared.RoutingActions...)
	actions = append(actions, stageActions...)
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: actions})
}

func validateAdapter(adapter string) error {
	if adapter == "" || adapter == AdapterOpenCode {
		return nil
	}
	return ErrUnsupportedAdapter
}

func conflictReport(dryRun bool, conflicts []diagnostic.Diagnostic) change.Report {
	return change.Report{DryRun: dryRun, Conflicts: change.SortConflicts(conflicts)}
}
