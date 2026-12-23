// Package cobra maps CLI invocation to application use cases.
package cobra

import (
	"context"
	"fmt"
	"io"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application"
	"github.com/soulcodex/chameleon/internal/application/check"
)

const (
	// ExitSuccess reports a completed command.
	ExitSuccess = 0
	// ExitFindings reports a completed validation with findings or a domain conflict.
	ExitFindings = 1
	// ExitInvocation reports invalid invocation or incomplete output I/O.
	ExitInvocation = 2
)

const versionName = "version"

type trackingWriter struct {
	writer io.Writer
	err    error
}

func (w *trackingWriter) Write(data []byte) (int, error) {
	written, err := w.writer.Write(data)
	if err != nil && w.err == nil {
		w.err = err
	}
	return written, err
}

func (w *trackingWriter) Err() error {
	return w.err
}

// CLI owns Cobra invocation mapping and process exit policy.
type CLI struct {
	command       *spf13cobra.Command
	checker       check.UseCase
	initializer   Initializer
	rules         Rules
	agents        Agents
	mcps          MCP
	mcpList       MCPList
	scopes        Scopes
	skillProfiles SkillProfiles
	skills        Skills
	synchronizer  Synchronizer
	applier       Applier
	renderer      output.Renderer
	stdin         io.Reader
	stdout        *trackingWriter
	stderr        io.Writer
	findings      bool
}

// New constructs the Chameleon command tree from application and output adapters.
func New(identity application.Identity, checker check.UseCase, initializer Initializer, rules Rules, agents Agents, mcps MCP, mcpList MCPList, scopes Scopes, skillProfiles SkillProfiles, skills Skills, synchronizer Synchronizer, applier Applier, renderer output.Renderer, stdin io.Reader, stdout, stderr io.Writer) *CLI {
	tracked := &trackingWriter{writer: stdout}
	cli := &CLI{checker: checker, initializer: initializer, rules: rules, agents: agents, mcps: mcps, mcpList: mcpList, scopes: scopes, skillProfiles: skillProfiles, skills: skills, synchronizer: synchronizer, applier: applier, renderer: renderer, stdin: stdin, stdout: tracked, stderr: stderr}
	command := &spf13cobra.Command{
		Use:           identity.Product,
		Short:         "Portable agent harness manager",
		Long:          "Chameleon manages a portable personal agent harness from the command line.",
		Version:       output.VersionLine(identity),
		SilenceErrors: true,
		SilenceUsage:  true,
		CompletionOptions: spf13cobra.CompletionOptions{
			DisableDefaultCmd: true,
		},
	}
	command.SetOut(tracked)
	command.SetErr(stderr)
	command.SetVersionTemplate("{{.Version}}")
	command.InitDefaultVersionFlag()
	command.Flags().Lookup(versionName).Shorthand = ""
	command.PersistentFlags().String(rootFlagName, "", rootFlagUsage)
	command.AddCommand(&spf13cobra.Command{
		Use:   versionName,
		Short: "Print version information",
		Args:  spf13cobra.NoArgs,
		RunE: func(_ *spf13cobra.Command, _ []string) error {
			return cli.renderer.WriteVersion(identity)
		},
	})
	command.AddCommand(cli.initCommand())
	command.AddCommand(cli.checkCommand(checkCommand, checkShort))
	command.AddCommand(cli.checkCommand(doctorCommand, doctorShort))
	command.AddCommand(cli.rulesCommand())
	command.AddCommand(cli.agentCommand())
	command.AddCommand(cli.mcpCommand())
	command.AddCommand(cli.scopeCommand())
	command.AddCommand(cli.skillProfileCommand())
	command.AddCommand(cli.skillCommand())
	command.AddCommand(cli.syncCommand())
	cli.command = command
	return cli
}

// Run executes the command tree and returns the process exit code.
func (c *CLI) Run(ctx context.Context, args []string) int {
	c.findings = false
	c.command.SetArgs(args)
	if err := c.command.ExecuteContext(ctx); err != nil {
		_, _ = fmt.Fprintf(c.stderr, "Error: %s\n", err)
		return ExitInvocation
	}
	if err := c.stdout.Err(); err != nil {
		_, _ = fmt.Fprintf(c.stderr, "Error: %s\n", err)
		return ExitInvocation
	}
	if c.findings {
		return ExitFindings
	}
	return ExitSuccess
}
