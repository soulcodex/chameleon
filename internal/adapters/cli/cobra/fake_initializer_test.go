package cobra_test

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/apply"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

type noopInitializer struct{}

func (noopInitializer) Init(context.Context, initialize.Request) (change.Report, error) {
	return change.Report{}, nil
}

type noopRules struct{}

func (noopRules) Add(context.Context, rule.AddRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopRules) Delete(context.Context, rule.DeleteRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopRules) Sync(context.Context, rule.SyncRequest) (change.Report, error) {
	return change.Report{}, nil
}

type noopAgents struct{}

func (noopAgents) Add(context.Context, agent.AddRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopAgents) Delete(context.Context, agent.DeleteRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopAgents) Sync(context.Context, agent.SyncRequest) (change.Report, error) {
	return change.Report{}, nil
}

type noopMCP struct{}

func (noopMCP) Add(context.Context, mcp.AddRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopMCP) Delete(context.Context, mcp.DeleteRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopMCP) SetEnabled(context.Context, mcp.SetEnabledRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopMCP) List(context.Context, mcp.ListRequest) (mcp.ListReport, error) {
	return mcp.ListReport{}, nil
}

type noopScopes struct{}

func (noopScopes) AddScope(context.Context, skill.ScopeAddRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopScopes) DeleteScope(context.Context, skill.ScopeDeleteRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopScopes) ListScopes(context.Context, skill.ScopeListRequest) (skill.ScopeListReport, error) {
	return skill.ScopeListReport{}, nil
}

type noopSkillProfiles struct{}

func (noopSkillProfiles) AddProfile(context.Context, skill.ProfileAddRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkillProfiles) DeleteProfile(context.Context, skill.ProfileDeleteRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkillProfiles) ListProfiles(context.Context, skill.ProfileListRequest) (skill.ProfileListReport, error) {
	return skill.ProfileListReport{}, nil
}

type noopSync struct{}

func (noopSync) Sync(context.Context, synchronize.Request) (change.Report, error) {
	return change.Report{}, nil
}

type noopApply struct{}

func (noopApply) Apply(context.Context, apply.Request) (change.Report, error) {
	return change.Report{}, nil
}

type noopInspector struct{}

func (noopInspector) Inspect(context.Context, check.Snapshot, source.TargetSelection) ([]diagnostic.Diagnostic, error) {
	return nil, nil
}

type noopSkills struct{}

func (noopSkills) Install(context.Context, skill.InstallRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) Restore(context.Context, skill.RestoreRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) Declare(context.Context, skill.DeclareRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) Lock(context.Context, skill.LockRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) CheckUpdates(context.Context, skill.CheckUpdatesRequest) (skill.UpdateReport, error) {
	return skill.UpdateReport{}, nil
}

func (noopSkills) Update(context.Context, skill.UpdateRequest) (skill.UpdateReport, error) {
	return skill.UpdateReport{}, nil
}

func (noopSkills) Import(context.Context, skill.ImportRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) Remove(context.Context, skill.RemoveRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) RecoverMetadata(context.Context, skill.RecoverRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) ListEntries(context.Context, skill.ListRequest) (skill.ListReport, error) {
	return skill.ListReport{}, nil
}

func (noopSkills) InspectEntry(context.Context, skill.InspectRequest) (skill.InspectReport, error) {
	return skill.InspectReport{}, nil
}

func (noopSkills) SetEnabled(context.Context, skill.SetEnabledRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) Move(context.Context, skill.MoveRequest) (change.Report, error) {
	return change.Report{}, nil
}

func (noopSkills) Sync(context.Context, skill.SyncRequest) (change.Report, error) {
	return change.Report{}, nil
}

type noEnvPresence struct{}

func (noEnvPresence) Has(string) bool {
	return false
}
