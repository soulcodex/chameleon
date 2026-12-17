package cobra

import (
	"context"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	rulesCommand       = "rules"
	rulesAddCommand    = "add"
	rulesDeleteCommand = "delete"
	rulesSyncCommand   = "sync"
	rulePathFlagName   = "path"
	rulesShort         = "Manage rule sources and derived routing"
	rulesAddShort      = "Add a minimal Guidance rule source draft"
	rulesDeleteShort   = "Delete one registered rule source"
	rulesSyncShort     = "Reconcile selected rule sources and membership"
	rulePathFlagUsage  = "Dotted lower-case directory nesting inside the configured rule container"
	ruleFormatUsage    = "Rule source format: markdown"
)

// Rules is the narrow rule mutation use-case consumed by the CLI.
type Rules interface {
	Add(ctx context.Context, request rule.AddRequest) (rule.Report, error)
	Delete(ctx context.Context, request rule.DeleteRequest) (rule.Report, error)
	Sync(ctx context.Context, request rule.SyncRequest) (rule.Report, error)
}

func (c *CLI) rulesCommand() *spf13cobra.Command {
	command := &spf13cobra.Command{
		Use:   rulesCommand,
		Short: rulesShort,
	}
	command.AddCommand(c.rulesAddCommand(), c.rulesDeleteCommand(), c.rulesSyncCommand())
	return command
}

func (c *CLI) rulesAddCommand() *spf13cobra.Command {
	pathValue := ""
	formatValue := rule.SourceFormatMarkdown
	dryRun := false
	command := &spf13cobra.Command{
		Use:   rulesAddCommand + " <name>",
		Short: rulesAddShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.rules.Add(command.Context(), rule.AddRequest{
				Selection: selection,
				Name:      args[0],
				Path:      pathValue,
				Format:    formatValue,
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr)
		},
	}
	command.Flags().StringVar(&pathValue, rulePathFlagName, "", rulePathFlagUsage)
	command.Flags().StringVar(&formatValue, formatFlagName, rule.SourceFormatMarkdown, ruleFormatUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func (c *CLI) rulesDeleteCommand() *spf13cobra.Command {
	pathValue := ""
	dryRun := false
	command := &spf13cobra.Command{
		Use:   rulesDeleteCommand + " <name>",
		Short: rulesDeleteShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.rules.Delete(command.Context(), rule.DeleteRequest{
				Selection: selection,
				Name:      args[0],
				Path:      pathValue,
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr)
		},
	}
	command.Flags().StringVar(&pathValue, rulePathFlagName, "", rulePathFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func (c *CLI) rulesSyncCommand() *spf13cobra.Command {
	pathValue := ""
	dryRun := false
	command := &spf13cobra.Command{
		Use:   rulesSyncCommand,
		Short: rulesSyncShort,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.rules.Sync(command.Context(), rule.SyncRequest{
				Selection: selection,
				Path:      pathValue,
				DryRun:    dryRun,
			})
			return c.writeMutationReport(report, runErr)
		},
	}
	command.Flags().StringVar(&pathValue, rulePathFlagName, "", rulePathFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func rootSelection(command *spf13cobra.Command) (source.RootSelection, error) {
	rootPath, err := command.Flags().GetString(rootFlagName)
	if err != nil {
		return source.RootSelection{}, err
	}
	return source.RootSelection{
		Explicit: command.Root().PersistentFlags().Changed(rootFlagName),
		Path:     rootPath,
	}, nil
}

func (c *CLI) writeMutationReport(report initialize.Report, runErr error) error {
	if runErr != nil {
		if report.Renderable() {
			if err := c.renderer.WriteInitReport(report, output.FormatText); err != nil {
				return err
			}
		}
		return runErr
	}
	if err := c.renderer.WriteInitReport(report, output.FormatText); err != nil {
		return err
	}
	c.findings = report.HasConflicts()
	return nil
}
