package synchronize

import (
	"path/filepath"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

// PreparationOptions carries the consumed portable planning collaborators.
type PreparationOptions struct {
	Planner          initialize.RoutingPlanner
	Editor           ManifestEditor
	Presence         mcpdomain.EnvPresence
	RequestedProfile *harness.PortableID
	OmitRouterFile   bool
}

// ParseRequestedProfile validates an optional explicit profile identifier.
func ParseRequestedProfile(raw string) (*harness.PortableID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := harness.ParsePortableID(raw)
	if err != nil {
		return nil, ErrProfileID
	}
	return &id, nil
}

// Prepare runs the shared pure portable planning pipeline without invoking an adapter renderer or committing.
func Prepare(
	snapshot Snapshot,
	options PreparationOptions,
) (Prepared, []diagnostic.Diagnostic, error) {
	if conflicts := sourceBaseConflicts(snapshot); len(conflicts) > 0 {
		return Prepared{}, conflicts, nil
	}
	sourceConflicts, sources := validateSourceConflicts(snapshot, options.Presence)
	if len(sourceConflicts) > 0 {
		return Prepared{}, sourceConflicts, nil
	}
	manifestAction, mode, manifestConflicts, err := routingMode(snapshot, options.Editor, options.OmitRouterFile)
	if err != nil {
		return Prepared{}, nil, err
	}
	if len(manifestConflicts) > 0 {
		return Prepared{}, manifestConflicts, nil
	}
	plan := routing.Build(sources.rules)
	routingConflicts, routingActions := options.Planner.Plan(initialize.RoutingInput{
		Agents: snapshot.AgentsSnapshot,
		Router: snapshot.RouterSnapshot,
		Mode:   mode,
		Plan:   plan,
		Policy: snapshot.Manifest.Markdown,
	})
	if len(routingConflicts) > 0 {
		return Prepared{}, routingConflicts, nil
	}
	skillConflicts, skillViews, selectedProfile := validateSelectedSkills(snapshot, options.RequestedProfile)
	if len(skillConflicts) > 0 {
		return Prepared{}, skillConflicts, nil
	}
	agentsDocument, routerDocument := resultingRoutingDocuments(snapshot, mode, routingActions)
	renderInput, err := buildRenderInput(
		snapshot, sources, plan, skillViews, mode, agentsDocument, routerDocument,
	)
	if err != nil {
		return Prepared{}, nil, err
	}
	return Prepared{
		ManifestAction:  manifestAction,
		RoutingActions:  append([]change.Action(nil), routingActions...),
		SelectedProfile: selectedProfile,
		RenderInput:     renderInput,
	}, nil, nil
}

func routingMode(
	snapshot Snapshot,
	editor ManifestEditor,
	omitRouterFile bool,
) (*change.Action, harness.RouterMode, []diagnostic.Diagnostic, error) {
	if !omitRouterFile {
		return nil, snapshot.Manifest.Router, nil, nil
	}
	if snapshot.Manifest.Router == harness.RouterInline {
		return nil, harness.RouterInline, nil, nil
	}
	edit, err := editor.SetRouterMode(snapshot.ManifestSnapshot.Data, harness.RouterInline)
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
	settingsPath, settingsRaw, hasSettings := openCodeSettings(snapshot.Manifest, snapshot.Resources)
	rules := make([]RuleSource, 0, len(plan.Entries))
	for _, entry := range plan.Entries {
		raw, ok := sources.ruleRaw[entry.Path]
		if !ok {
			return RenderInput{}, errMissingRuleSource
		}
		rules = append(rules, RuleSource{Path: entry.Path, Raw: raw})
	}
	return RenderInput{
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

// StageRootPath resolves the ordinary staging output root for one harness snapshot.
func StageRootPath(snapshot Snapshot) string {
	return filepath.Join(snapshot.Root, filepath.FromSlash(string(StagePath(snapshot.Manifest.Locations.State))))
}
