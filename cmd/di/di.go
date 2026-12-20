// Package di wires the CLI composition root.
package di

import (
	"context"
	"io"
	"os"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	githubadapter "github.com/soulcodex/chameleon/internal/adapters/github"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	markdownadapter "github.com/soulcodex/chameleon/internal/adapters/markdown"
	opencodeadapter "github.com/soulcodex/chameleon/internal/adapters/opencode"
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/adapters/presence"
	routeradapter "github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application"
	"github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/apply"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
)

const currentDirectoryError = "Error: resolve current directory\n"
const schemaCompileError = "Error: prepare embedded schemas\n"

// Run wires the CLI dependencies and returns its process exit code.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	cwd, err := os.Getwd()
	if err != nil {
		_, _ = io.WriteString(stderr, currentDirectoryError)
		return cobracli.ExitInvocation
	}
	return run(ctx, args, stdin, stdout, stderr, cwd, buildversion.Get())
}

func run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, cwd string, info buildversion.Info) int {
	validator, err := schema.NewValidator()
	if err != nil {
		_, _ = io.WriteString(stderr, schemaCompileError)
		return cobracli.ExitInvocation
	}
	environment := presence.New()
	source := filesystem.New(cwd, validator)
	mutator := filesystem.NewMutator(cwd, validator)
	checker := check.New(source, environment, opencodeadapter.NewInspector(mutator, cwd))
	generator := manifestadapter.NewGenerator(info.SchemaSource, validator)
	renderer := output.New(stdout)
	routerRenderer := routeradapter.New()
	routerPlanner := initialize.NewRoutingPlanner(routerRenderer)
	initializer := initialize.NewService(mutator, generator, routerRenderer)
	editor := manifestadapter.NewMembershipEditor(validator)
	parser := markdownadapter.Parser{}
	rules := rule.NewService(
		mutator,
		editor,
		parser,
		routerPlanner,
	)
	agents := agent.NewService(mutator, editor, parser)
	mcpEditor := manifestadapter.NewMCPEditor(validator)
	mcpParser := manifestadapter.NewServerParser(validator)
	mcps := mcp.NewService(mutator, mcpEditor, mcpParser, environment)
	mcpList := mcp.NewLister(mutator)
	skillEditor := manifestadapter.NewSkillEditor(validator)
	lockCodec := manifestadapter.NewLockCodec(validator)
	acquisition := githubadapter.New(nil)
	skills := skill.NewService(mutator, mutator, skillEditor, lockCodec, acquisition)
	openCodeRenderer := opencodeadapter.NewRenderer()
	targetPlanner := opencodeadapter.NewPlanner(mutator, openCodeRenderer, cwd)
	syncService := synchronize.NewService(
		mutator,
		routerPlanner,
		editor,
		openCodeRenderer,
		environment,
	)
	applyService := apply.NewService(
		mutator,
		routerPlanner,
		editor,
		environment,
		targetPlanner,
	)
	identity := application.Identity{Product: application.ProductName, Version: info.Version, Source: info.Source}
	cli := cobracli.New(identity, checker, initializer, rules, agents, mcps, mcpList, skills, skills, skills, syncService, applyService, renderer, stdin, stdout, stderr)
	return cli.Run(ctx, args)
}
