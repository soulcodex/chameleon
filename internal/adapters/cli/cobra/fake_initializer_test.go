package cobra_test

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/application/rule"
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

type noEnvPresence struct{}

func (noEnvPresence) Has(string) bool {
	return false
}
