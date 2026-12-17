package cobra

import (
	"context"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"

	"github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/change"
)

const (
	agentCommand       = "agent"
	agentAddCommand    = "add"
	agentDeleteCommand = "delete"
	agentSyncCommand   = "sync"
	agentShort         = "Manage canonical agent sources and path membership"
	agentAddShort      = "Add a minimal Agent draft source"
	agentDeleteShort   = "Delete one registered agent source by canonical id"
	agentSyncShort     = "Reconcile canonical agent sources and membership"
)

// Agents is the narrow agent mutation use-case consumed by the CLI.
type Agents interface {
	Add(ctx context.Context, request agent.AddRequest) (change.Report, error)
	Delete(ctx context.Context, request agent.DeleteRequest) (change.Report, error)
	Sync(ctx context.Context, request agent.SyncRequest) (change.Report, error)
}

func (c *CLI) agentCommand() *spf13cobra.Command {
	command := &spf13cobra.Command{
		Use:   agentCommand,
		Short: agentShort,
	}
	command.AddCommand(c.agentAddCommand(), c.agentDeleteCommand(), c.agentSyncCommand())
	return command
}

func (c *CLI) agentAddCommand() *spf13cobra.Command {
	dryRun := false
	command := &spf13cobra.Command{
		Use:   agentAddCommand + " <id>",
		Short: agentAddShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.agents.Add(command.Context(), agent.AddRequest{
				Selection: selection,
				ID:        args[0],
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr, output.FormatText)
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func (c *CLI) agentDeleteCommand() *spf13cobra.Command {
	dryRun := false
	command := &spf13cobra.Command{
		Use:   agentDeleteCommand + " <id>",
		Short: agentDeleteShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.agents.Delete(command.Context(), agent.DeleteRequest{
				Selection: selection,
				ID:        args[0],
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr, output.FormatText)
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func (c *CLI) agentSyncCommand() *spf13cobra.Command {
	dryRun := false
	command := &spf13cobra.Command{
		Use:   agentSyncCommand,
		Short: agentSyncShort,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.agents.Sync(command.Context(), agent.SyncRequest{
				Selection: selection,
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr, output.FormatText)
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}
