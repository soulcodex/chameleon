package cobra_test

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/initialize"
)

type noopInitializer struct{}

func (noopInitializer) Init(context.Context, initialize.Request) (initialize.Report, error) {
	return initialize.Report{}, nil
}
