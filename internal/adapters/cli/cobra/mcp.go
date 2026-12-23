package cobra

import (
	"context"
	"errors"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/mcp"
)

const (
	mcpCommand           = "mcp"
	mcpAddCommand        = "add"
	mcpDeleteCommand     = "delete"
	mcpEnableCommand     = "enable"
	mcpDisableCommand    = "disable"
	mcpListCommand       = "list"
	mcpFileFlagName      = "file"
	mcpFileFlagUsage     = "Harness-relative YAML MCP server declaration"
	mcpShort             = "Manage portable MCP declarations"
	mcpAddShort          = "Add one disabled portable MCP declaration from a YAML file"
	mcpDeleteShort       = "Delete one portable MCP declaration by id"
	mcpEnableShort       = "Enable one portable MCP declaration by id"
	mcpDisableShort      = "Disable one portable MCP declaration by id"
	mcpListShort         = "List safe MCP declaration summaries"
	mcpFileRequiredError = "MCP add requires --file with a harness-relative YAML path"
)

// MCP is the narrow MCP mutation use-case consumed by the CLI.
type MCP interface {
	Add(ctx context.Context, request mcp.AddRequest) (change.Report, error)
	Delete(ctx context.Context, request mcp.DeleteRequest) (change.Report, error)
	SetEnabled(ctx context.Context, request mcp.SetEnabledRequest) (change.Report, error)
}

// MCPList is the read-only MCP list use-case consumed by the CLI.
type MCPList interface {
	List(ctx context.Context, request mcp.ListRequest) (mcp.ListReport, error)
}

func (c *CLI) mcpCommand() *spf13cobra.Command {
	command := &spf13cobra.Command{
		Use:   mcpCommand,
		Short: mcpShort,
	}
	command.AddCommand(
		c.mcpAddCommand(),
		c.mcpDeleteCommand(),
		c.mcpToggleCommand(mcpEnableCommand, mcpEnableShort, true),
		c.mcpToggleCommand(mcpDisableCommand, mcpDisableShort, false),
		c.mcpListCommand(),
	)
	return command
}

func (c *CLI) mcpAddCommand() *spf13cobra.Command {
	filePath := ""
	dryRun := false
	command := &spf13cobra.Command{
		Use:   mcpAddCommand + " <id>",
		Short: mcpAddShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			if filePath == "" {
				return errors.New(mcpFileRequiredError)
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.mcps.Add(command.Context(), mcp.AddRequest{
				Selection: selection,
				ID:        args[0],
				File:      filePath,
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr, output.FormatText)
		},
	}
	command.Flags().StringVar(&filePath, mcpFileFlagName, "", mcpFileFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func (c *CLI) mcpDeleteCommand() *spf13cobra.Command {
	dryRun := false
	command := &spf13cobra.Command{
		Use:   mcpDeleteCommand + " <id>",
		Short: mcpDeleteShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.mcps.Delete(command.Context(), mcp.DeleteRequest{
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

func (c *CLI) mcpToggleCommand(name, short string, enabled bool) *spf13cobra.Command {
	dryRun := false
	command := &spf13cobra.Command{
		Use:   name + " <id>",
		Short: short,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.mcps.SetEnabled(command.Context(), mcp.SetEnabledRequest{
				Selection: selection,
				ID:        args[0],
				Enabled:   enabled,
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr, output.FormatText)
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func (c *CLI) mcpListCommand() *spf13cobra.Command {
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   mcpListCommand + " [id]",
		Short: mcpListShort,
		Args:  spf13cobra.MaximumNArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			parsed, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			id := ""
			if len(args) == 1 {
				id = args[0]
			}
			report, err := c.mcpList.List(command.Context(), mcp.ListRequest{Selection: selection, ID: id})
			if err != nil {
				return err
			}
			if len(report.Conflicts) > 0 {
				if err := c.renderer.WriteReport(check.Report{Errors: report.Conflicts}, parsed); err != nil {
					return err
				}
				c.findings = true
				return nil
			}
			return c.renderer.WriteMCPList(report.Summaries, parsed)
		},
	}
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
