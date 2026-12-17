package cobra

import (
	"context"
	"errors"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	scopeCommand      = "scope"
	scopeAddShort     = "Add one generic skill scope path"
	scopeDeleteShort  = "Delete one unreferenced skill scope definition"
	scopeListShort    = "List safe skill scope summaries"
	skillPathFlagName = "path"
	skillPathFlagUse  = "Relative scope root under the configured skills folder"
	scopePathRequired = "scope add requires --path with a relative scope root"
)

// Scopes is the narrow scope mutation and query use case consumed by the CLI.
type Scopes interface {
	AddScope(ctx context.Context, request skill.ScopeAddRequest) (change.Report, error)
	DeleteScope(ctx context.Context, request skill.ScopeDeleteRequest) (change.Report, error)
	ListScopes(ctx context.Context, request skill.ScopeListRequest) (skill.ScopeListReport, error)
}

func (c *CLI) scopeCommand() *spf13cobra.Command {
	command := &spf13cobra.Command{Use: scopeCommand, Short: "Manage generic skill scopes"}
	command.AddCommand(c.scopeAddCommand(), c.scopeDeleteCommand(), c.scopeListCommand())
	return command
}

func (c *CLI) scopeAddCommand() *spf13cobra.Command {
	pathValue := ""
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   "add <id>",
		Short: scopeAddShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			if pathValue == "" {
				return errors.New(scopePathRequired)
			}
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.scopes.AddScope(command.Context(), skill.ScopeAddRequest{
					Selection: selection,
					ID:        args[0],
					Path:      pathValue,
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().StringVar(&pathValue, skillPathFlagName, "", skillPathFlagUse)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) scopeDeleteCommand() *spf13cobra.Command {
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   "delete <id>",
		Short: scopeDeleteShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.scopes.DeleteScope(command.Context(), skill.ScopeDeleteRequest{
					Selection: selection,
					ID:        args[0],
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) scopeListCommand() *spf13cobra.Command {
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   "list",
		Short: scopeListShort,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			parsed, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, err := c.scopes.ListScopes(command.Context(), skill.ScopeListRequest{Selection: selection})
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
			return c.renderer.WriteScopeList(report.Scopes, parsed)
		},
	}
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
