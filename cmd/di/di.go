// Package di wires the CLI composition root.
package di

import (
	"context"
	"io"
	"os"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
)

const currentDirectoryError = "Error: resolve current directory\n"
const schemaCompileError = "Error: prepare embedded schemas\n"

// Run wires the CLI dependencies and returns its process exit code.
func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	cwd, err := os.Getwd()
	if err != nil {
		_, _ = io.WriteString(stderr, currentDirectoryError)
		return cobracli.ExitInvocation
	}
	validator, err := schema.NewValidator()
	if err != nil {
		_, _ = io.WriteString(stderr, schemaCompileError)
		return cobracli.ExitInvocation
	}
	source := filesystem.New(cwd, validator)
	checker := check.New(source)
	service := application.New(buildversion.Get())
	renderer := output.New(stdout)
	cli := cobracli.New(service, checker, renderer, stdout, stderr)
	return cli.Run(ctx, args)
}
