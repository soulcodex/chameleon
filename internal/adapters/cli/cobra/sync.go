package cobra

import (
	"context"
	"errors"
	"io"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	applyapp "github.com/soulcodex/chameleon/internal/application/apply"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
)

const (
	syncCommand       = "sync"
	adapterFlagName   = "adapter"
	adapterFlagUsage  = "Adapter to stage (default opencode)"
	profileFlagName   = "profile"
	profileFlagUsage  = "Declared skill profile to render into the adapter view"
	applyFlagName     = "apply"
	applyFlagUsage    = "Apply the verified OpenCode configuration view"
	syncShort         = "Validate and stage the selected OpenCode view offline"
	applyNotice       = "Warning: OpenCode may reload changed settings and start or connect enabled MCP servers.\n"
	errConfigDirApply = "--config-dir requires --apply"
)

// Synchronizer is the narrow offline staging sync use case consumed by the CLI.
type Synchronizer interface {
	Sync(ctx context.Context, request synchronize.Request) (change.Report, error)
}

// Applier is the narrow explicit apply use case consumed by the CLI.
type Applier interface {
	Apply(ctx context.Context, request applyapp.Request) (change.Report, error)
}

func (c *CLI) syncCommand() *spf13cobra.Command {
	adapter := synchronize.AdapterOpenCode
	profile := ""
	omitRouterFile := false
	dryRun := false
	apply := false
	configDir := ""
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
			configDirChanged := command.Flags().Changed(configDirFlagName) || command.Root().PersistentFlags().Changed(configDirFlagName)
			if configDirChanged && !apply {
				return errors.New(errConfigDirApply)
			}
			if configDirChanged && configDir == "" {
				return errors.New(errConfigDirPath)
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			if apply {
				if !dryRun {
					if _, err := io.WriteString(c.stderr, applyNotice); err != nil {
						return err
					}
				}
				report, runErr := c.applier.Apply(command.Context(), applyapp.Request{
					Selection:      selection,
					Target:         source.TargetSelection{Explicit: configDirChanged, Path: configDir},
					Adapter:        adapter,
					Profile:        profile,
					OmitRouterFile: omitRouterFile,
					DryRun:         dryRun,
				})
				return c.writeMutationReport(report, runErr, parsedFormat)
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
	command.Flags().BoolVar(&apply, applyFlagName, false, applyFlagUsage)
	command.Flags().StringVar(&configDir, configDirFlagName, "", configDirUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
