package cobra

import (
	"context"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
)

const (
	syncCommand      = "sync"
	adapterFlagName  = "adapter"
	adapterFlagUsage = "Native adapter to stage (default opencode)"
	profileFlagName  = "profile"
	profileFlagUsage = "Declared skill profile to render into the native view"
	syncShort        = "Validate and stage the selected native OpenCode view offline"
)

// Synchronizer is the narrow native sync use case consumed by the CLI.
type Synchronizer interface {
	Sync(ctx context.Context, request synchronize.Request) (change.Report, error)
}

func (c *CLI) syncCommand() *spf13cobra.Command {
	adapter := synchronize.AdapterOpenCode
	profile := ""
	omitRouterFile := false
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   syncCommand,
		Short: syncShort,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			parsedFormat, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, runErr := c.synchronizer.Sync(command.Context(), synchronize.Request{
				Selection:      selection,
				Adapter:        adapter,
				Profile:        profile,
				OmitRouterFile: omitRouterFile,
				DryRun:         dryRun,
			})
			return c.writeMutationReport(report, runErr, parsedFormat)
		},
	}
	command.Flags().StringVar(&adapter, adapterFlagName, synchronize.AdapterOpenCode, adapterFlagUsage)
	command.Flags().StringVar(&profile, profileFlagName, "", profileFlagUsage)
	command.Flags().BoolVar(&omitRouterFile, omitRouterFileFlagName, false, omitRouterFileFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
