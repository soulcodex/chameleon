package cobra_test

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/initialize"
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
