package synchronize

import (
	"context"
	"errors"
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

var (
	// ErrUnsupportedAdapter reports an adapter identifier outside the M1 OpenCode support.
	ErrUnsupportedAdapter = errors.New("sync adapter must be opencode")
	// ErrProfileID reports an invalid portable profile identifier.
	ErrProfileID = errors.New("sync profile id must be a lower-case portable identifier")

	errRouterModeUnchanged = errors.New("manifest router mode edit produced no change")
)

// Service owns validated offline native-view planning and one ordered commit plan.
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
	requestedProfile, err := parseRequestedProfile(request.Profile)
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
	sourceConflicts, sources := validateSourceConflicts(snapshot, s.presence)
	if len(sourceConflicts) > 0 {
		return conflictReport(request.DryRun, sourceConflicts), nil
	}
	manifestAction, mode, manifestConflicts, err := s.routingMode(snapshot, request.OmitRouterFile)
	if err != nil {
		return change.Report{}, err
	}
	if len(manifestConflicts) > 0 {
		return conflictReport(request.DryRun, manifestConflicts), nil
	}
	plan := routing.Build(sources.rules)
	routingConflicts, routingActions := s.planner.Plan(initialize.RoutingInput{
		Agents: snapshot.AgentsSnapshot,
		Router: snapshot.RouterSnapshot,
		Mode:   mode,
		Plan:   plan,
		Policy: snapshot.Manifest.Markdown,
	})
	if len(routingConflicts) > 0 {
		return conflictReport(request.DryRun, routingConflicts), nil
	}
	skillConflicts, skillViews, selectedProfile := validateSelectedSkills(snapshot, requestedProfile)
	if len(skillConflicts) > 0 {
		return conflictReport(request.DryRun, skillConflicts), nil
	}
	agentsDocument, routerDocument := resultingRoutingDocuments(snapshot, mode, routingActions)
	renderInput, err := buildRenderInput(snapshot, sources, plan, skillViews, mode, agentsDocument, routerDocument)
	if err != nil {
		return change.Report{}, err
	}
	rendered, err := s.renderer.Render(renderInput)
	if err != nil {
		return change.Report{}, err
	}
	renderConflicts := diagnostic.Errors(rendered.Findings)
	if len(renderConflicts) > 0 {
		return conflictReport(request.DryRun, renderConflicts), nil
	}
	stageActions, stageConflicts, err := planStage(snapshot, rendered.Files, selectedProfile)
	if err != nil {
		return change.Report{}, err
	}
	if len(stageConflicts) > 0 {
		return conflictReport(request.DryRun, stageConflicts), nil
	}
	actions := make([]change.Action, 0, len(routingActions)+len(stageActions)+1)
	if manifestAction != nil {
		actions = append(actions, *manifestAction)
	}
	actions = append(actions, routingActions...)
	actions = append(actions, stageActions...)
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: actions})
}

func validateAdapter(adapter string) error {
	if adapter == "" || adapter == AdapterOpenCode {
		return nil
	}
	return ErrUnsupportedAdapter
}

func parseRequestedProfile(raw string) (*harness.PortableID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := harness.ParsePortableID(raw)
	if err != nil {
		return nil, ErrProfileID
	}
	return &id, nil
}

func conflictReport(dryRun bool, conflicts []diagnostic.Diagnostic) change.Report {
	return change.Report{DryRun: dryRun, Conflicts: change.SortConflicts(conflicts)}
}

func (s *Service) routingMode(
	snapshot Snapshot,
	omitRouterFile bool,
) (*change.Action, harness.RouterMode, []diagnostic.Diagnostic, error) {
	if !omitRouterFile {
		return nil, snapshot.Manifest.Router, nil, nil
	}
	if snapshot.Manifest.Router == harness.RouterInline {
		return nil, harness.RouterInline, nil, nil
	}
	edit, err := s.editor.SetRouterMode(snapshot.ManifestSnapshot.Data, harness.RouterInline)
	if err != nil {
		return nil, "", nil, err
	}
	if conflicts := diagnostic.Errors(edit.Findings); len(conflicts) > 0 {
		return nil, "", conflicts, nil
	}
	if !edit.Changed {
		return nil, "", nil, errRouterModeUnchanged
	}
	action := change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot)
	return &action, harness.RouterInline, nil, nil
}

func resultingRoutingDocuments(
	snapshot Snapshot,
	mode harness.RouterMode,
	actions []change.Action,
) ([]byte, []byte) {
	agents := append([]byte(nil), snapshot.AgentsSnapshot.Data...)
	router := append([]byte(nil), snapshot.RouterSnapshot.Data...)
	for _, action := range actions {
		switch action.Path {
		case string(harness.AgentsFileName):
			agents = append([]byte(nil), action.Data...)
		case string(harness.RouterFileName):
			if action.Kind == change.Remove {
				router = nil
				continue
			}
			router = append([]byte(nil), action.Data...)
		}
	}
	if mode == harness.RouterInline {
		router = nil
	}
	return agents, router
}

func buildRenderInput(
	snapshot Snapshot,
	sources declaredSources,
	plan routing.Plan,
	skills []SkillView,
	mode harness.RouterMode,
	agentsDocument, routerDocument []byte,
) (RenderInput, error) {
	stageRoot := filepath.Join(snapshot.Root, filepath.FromSlash(string(snapshot.Stage.Path)))
	settingsPath, settingsRaw, hasSettings := openCodeSettings(snapshot.Manifest, snapshot.Resources)
	rules := make([]RuleSource, 0, len(plan.Entries))
	for _, entry := range plan.Entries {
		raw, ok := sources.ruleRaw[entry.Path]
		if !ok {
			return RenderInput{}, errors.New("rendered routing entry lacks a declared rule source")
		}
		rules = append(rules, RuleSource{Path: entry.Path, Raw: raw})
	}
	return RenderInput{
		StageRoot:      stageRoot,
		HarnessRoot:    snapshot.Root,
		Manifest:       snapshot.Manifest,
		DeclaredAgents: sources.declaredAgents,
		Agents:         sources.agents,
		Rules:          rules,
		Skills:         skills,
		SettingsPath:   settingsPath,
		Settings:       settingsRaw,
		HasSettings:    hasSettings,
		AgentsDocument: agentsDocument,
		RouterDocument: routerDocument,
		RouterMode:     mode,
		MCP:            snapshot.Manifest.MCP,
	}, nil
}
