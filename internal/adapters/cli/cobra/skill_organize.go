package cobra

import (
	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	skillMoveCommand        = "move"
	skillSyncCommand        = "sync"
	skillProfileFlagName    = "profile"
	skillMoveShort          = "Relocate one declared skill tree, declaration and lock identity"
	skillSyncShort          = "Stage the selected declared skill profile offline"
	skillMoveScopeUsage     = "Declared target scope identifier for the skill relocation"
	skillMovePathUsage      = "Optional relative local source folder under the target scope"
	skillMoveDestinationUse = "Optional scope-relative destination folder"
	skillProfileFlagUsage   = "Declared skill profile identifier; defaults to the authored default profile"
)

func (c *CLI) skillMoveCommand() *spf13cobra.Command {
	scopeValue := ""
	pathValue := ""
	destination := ""
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillMoveCommand + " <scope/id>",
		Short: skillMoveShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.Move(command.Context(), skill.MoveRequest{
					Selection:   selection,
					Key:         args[0],
					Scope:       scopeValue,
					Path:        pathValue,
					Destination: destination,
					DryRun:      dryRun,
				})
			})
		},
	}
	command.Flags().StringVar(&scopeValue, skillScopeFlagName, "", skillMoveScopeUsage)
	command.Flags().StringVar(&pathValue, skillPathFlagName, "", skillMovePathUsage)
	command.Flags().StringVar(&destination, skillDestinationFlagName, "", skillMoveDestinationUse)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillSyncCommand() *spf13cobra.Command {
	profileValue := ""
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillSyncCommand,
		Short: skillSyncShort,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.Sync(command.Context(), skill.SyncRequest{
					Selection: selection,
					Profile:   profileValue,
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().StringVar(&profileValue, skillProfileFlagName, "", skillProfileFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
