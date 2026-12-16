package cobra

import (
	"context"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/initialize"
)

const (
	initCommand             = "init"
	initShort               = "Initialize a harness with lazy routing"
	omitRouterFileFlagName  = "omit-router-file"
	omitRouterFileFlagUsage = "Embed lazy routing in AGENTS.md instead of writing ROUTER.md"
	dryRunFlagName          = "dry-run"
	dryRunFlagUsage         = "Validate and preview planned actions without locking or writing"
	initPathUsage           = "Target directory to initialize"
)

// Initializer is the narrow init and routing mutation use-case consumed by the CLI.
type Initializer interface {
	Init(ctx context.Context, request initialize.Request) (initialize.Report, error)
}

func (c *CLI) initCommand() *spf13cobra.Command {
	format := string(output.FormatText)
	omitRouterFile := false
	dryRun := false
	command := &spf13cobra.Command{
		Use:   initCommand + " [path]",
		Short: initShort,
		Args:  spf13cobra.MaximumNArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			return c.runInit(command, args, format, omitRouterFile, dryRun)
		},
	}
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	command.Flags().BoolVar(&omitRouterFile, omitRouterFileFlagName, false, omitRouterFileFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	return command
}

func (c *CLI) runInit(command *spf13cobra.Command, args []string, rawFormat string, omitRouterFile, dryRun bool) error {
	format, err := output.ParseFormat(rawFormat)
	if err != nil {
		return err
	}
	rootPath, err := command.Flags().GetString(rootFlagName)
	if err != nil {
		return err
	}
	selection := initialize.RootSelection{
		Explicit: command.Root().PersistentFlags().Changed(rootFlagName),
		Path:     rootPath,
	}
	if len(args) > 0 {
		selection.Positional = args[0]
	}
	request := initialize.Request{
		Selection:      selection,
		OmitRouterFile: omitRouterFile,
		DryRun:         dryRun,
	}
	report, runErr := c.initializer.Init(command.Context(), request)
	if runErr != nil {
		if report.Renderable() {
			if writeErr := c.renderer.WriteInitReport(report, format); writeErr != nil {
				return writeErr
			}
		}
		return runErr
	}
	if err := c.renderer.WriteInitReport(report, format); err != nil {
		return err
	}
	c.findings = report.HasConflicts()
	return nil
}
