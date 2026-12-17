package cobra_test

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/application/rule"
)

type noopInitializer struct{}

func (noopInitializer) Init(context.Context, initialize.Request) (initialize.Report, error) {
	return initialize.Report{}, nil
}

type noopRules struct{}

func (noopRules) Add(context.Context, rule.AddRequest) (rule.Report, error) {
	return rule.Report{}, nil
}

func (noopRules) Delete(context.Context, rule.DeleteRequest) (rule.Report, error) {
	return rule.Report{}, nil
}

func (noopRules) Sync(context.Context, rule.SyncRequest) (rule.Report, error) {
	return rule.Report{}, nil
}

type noopAgents struct{}

func (noopAgents) Add(context.Context, agent.AddRequest) (agent.Report, error) {
	return agent.Report{}, nil
}

func (noopAgents) Delete(context.Context, agent.DeleteRequest) (agent.Report, error) {
	return agent.Report{}, nil
}

func (noopAgents) Sync(context.Context, agent.SyncRequest) (agent.Report, error) {
	return agent.Report{}, nil
}

type noopMCP struct{}

func (noopMCP) Add(context.Context, mcp.AddRequest) (mcp.Report, error) {
	return mcp.Report{}, nil
}

func (noopMCP) Delete(context.Context, mcp.DeleteRequest) (mcp.Report, error) {
	return mcp.Report{}, nil
}

func (noopMCP) SetEnabled(context.Context, mcp.SetEnabledRequest) (mcp.Report, error) {
	return mcp.Report{}, nil
}

func (noopMCP) List(context.Context, mcp.ListRequest) (mcp.ListReport, error) {
	return mcp.ListReport{}, nil
}

type noEnvPresence struct{}

func (noEnvPresence) Has(string) bool {
	return false
}
