// Package di wires the CLI composition root.
package di

import (
	"context"
	"io"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
)

// Run wires the CLI dependencies and returns its process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	service := application.New(buildversion.Get())
	renderer := output.New(stdout)
	cli := cobracli.New(service, renderer, stdout, stderr)
	return cli.Run(ctx, args)
}
