package cobra

import (
	"context"
	"errors"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	skillCommand             = "skill"
	skillDeclareCommand      = "declare"
	skillLockCommand         = "lock"
	skillScopeFlagName       = "scope"
	skillScopeFlagUsage      = "Declared scope identifier for the local skill source"
	skillDestinationFlagName = "destination"
	skillDestinationUsage    = "Optional scope-relative destination folder"
	skillShort               = "Manage declared local skills and the resolution lock"
	skillDeclareShort        = "Declare one existing contained local skill tree"
	skillLockShort           = "Refresh validated local lock resolutions while preserving remote pins"
	skillScopeRequired       = "skill declare requires --scope with a declared scope id"
	skillSourceRequired      = "skill declare requires --path with a relative local skill source tree"
)

// Skills is the narrow skill declaration and lock use case consumed by the CLI.
type Skills interface {
	Declare(ctx context.Context, request skill.DeclareRequest) (change.Report, error)
	Lock(ctx context.Context, request skill.LockRequest) (change.Report, error)
}

func (c *CLI) skillCommand() *spf13cobra.Command {
	command := &spf13cobra.Command{Use: skillCommand, Short: skillShort}
	command.AddCommand(c.skillDeclareCommand(), c.skillLockCommand())
	return command
}

func (c *CLI) skillDeclareCommand() *spf13cobra.Command {
	scopeValue := ""
	pathValue := ""
	destination := ""
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillDeclareCommand + " <id>",
		Short: skillDeclareShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			if scopeValue == "" {
				return errors.New(skillScopeRequired)
			}
			if pathValue == "" {
				return errors.New(skillSourceRequired)
			}
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.Declare(command.Context(), skill.DeclareRequest{
					Selection:   selection,
					ID:          args[0],
					Scope:       scopeValue,
					Path:        pathValue,
					Destination: destination,
					DryRun:      dryRun,
				})
			})
		},
	}
	command.Flags().StringVar(&scopeValue, skillScopeFlagName, "", skillScopeFlagUsage)
	command.Flags().StringVar(&pathValue, skillPathFlagName, "", "Relative local skill source tree under the selected scope")
	command.Flags().StringVar(&destination, skillDestinationFlagName, "", skillDestinationUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillLockCommand() *spf13cobra.Command {
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillLockCommand,
		Short: skillLockShort,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.Lock(command.Context(), skill.LockRequest{
					Selection: selection,
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
