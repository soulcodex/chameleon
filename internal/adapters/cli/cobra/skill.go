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
	skillCommand                = "skill"
	skillDeclareCommand         = "declare"
	skillInstallCommand         = "install"
	skillInstallAlias           = "add"
	skillLockCommand            = "lock"
	skillScopeFlagName          = "scope"
	skillScopeFlagUsage         = "Declared scope identifier for the skill declaration"
	skillDestinationFlagName    = "destination"
	skillDestinationUsage       = "Optional scope-relative destination folder"
	skillSkillsFlagName         = "skill"
	skillSkillsFlagUsage        = "Repeatable exact discovered repository skill directory path"
	skillAllFlagName            = "all"
	skillAllFlagUsage           = "Select every discovered repository skill directory"
	skillRefFlagName            = "ref"
	skillRefFlagUsage           = "Branch, tag or commit selector for the remote source"
	skillIDFlagName             = "id"
	skillIDFlagUsage            = "Explicit portable skill id for one selected skill"
	skillTokenEnvFlagName       = "token-env"
	skillTokenEnvFlagUsage      = "Declared environment variable name for optional GitHub API authentication"
	skillLockedFlagName         = "locked"
	skillLockedFlagUsage        = "Restore declared remote payloads from exact immutable lock evidence"
	skillShort                  = "Manage declared local and remote skills and the resolution lock"
	skillDeclareShort           = "Declare one existing contained local skill tree"
	skillInstallShort           = "Install selected GitHub skill trees or restore locked remote payloads"
	skillLockShort              = "Refresh validated local lock resolutions while preserving remote pins"
	skillScopeRequired          = "skill declare requires --scope with a declared scope id"
	skillSourceRequired         = "skill declare requires --path with a relative local skill source tree"
	skillInstallSourceRequired  = "skill install requires <source> with a GitHub owner/repo shorthand or HTTPS URL"
	skillInstallScopeRequired   = "skill install requires --scope with a declared scope id"
	skillLockedFlagsUnsupported = "skill install --locked does not accept source, ref, selection, id, destination or token-env flags"
)

// Skills is the narrow skill declaration, acquisition and lock use case consumed by the CLI.
type Skills interface {
	Install(ctx context.Context, request skill.InstallRequest) (change.Report, error)
	Restore(ctx context.Context, request skill.RestoreRequest) (change.Report, error)
	Declare(ctx context.Context, request skill.DeclareRequest) (change.Report, error)
	Lock(ctx context.Context, request skill.LockRequest) (change.Report, error)
	CheckUpdates(ctx context.Context, request skill.CheckUpdatesRequest) (skill.UpdateReport, error)
	Update(ctx context.Context, request skill.UpdateRequest) (skill.UpdateReport, error)
	Import(ctx context.Context, request skill.ImportRequest) (change.Report, error)
	Remove(ctx context.Context, request skill.RemoveRequest) (change.Report, error)
	RecoverMetadata(ctx context.Context, request skill.RecoverRequest) (change.Report, error)
	ListEntries(ctx context.Context, request skill.ListRequest) (skill.ListReport, error)
	InspectEntry(ctx context.Context, request skill.InspectRequest) (skill.InspectReport, error)
	SetEnabled(ctx context.Context, request skill.SetEnabledRequest) (change.Report, error)
	Move(ctx context.Context, request skill.MoveRequest) (change.Report, error)
	Sync(ctx context.Context, request skill.SyncRequest) (change.Report, error)
}

func (c *CLI) skillCommand() *spf13cobra.Command {
	command := &spf13cobra.Command{Use: skillCommand, Short: skillShort}
	command.AddCommand(
		c.skillListCommand(), c.skillInspectCommand(),
		c.skillToggleCommand(skillEnableCommand, skillEnableShort, true),
		c.skillToggleCommand(skillDisableCommand, skillDisableShort, false),
		c.skillMoveCommand(), c.skillSyncCommand(),
		c.skillDeclareCommand(), c.skillInstallCommand(), c.skillLockCommand(),
		c.skillCheckUpdatesCommand(), c.skillUpdateCommand(), c.skillImportCommand(),
		c.skillRemoveCommand(), c.skillRecoverMetadataCommand(),
	)
	return command
}

func (c *CLI) skillInstallCommand() *spf13cobra.Command {
	scopeValue := ""
	refValue := ""
	idValue := ""
	destination := ""
	tokenEnv := ""
	skills := make([]string, 0)
	all := false
	locked := false
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:     skillInstallCommand + " [source]",
		Aliases: []string{skillInstallAlias},
		Short:   skillInstallShort,
		Args:    spf13cobra.MaximumNArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			if locked {
				for _, flag := range []string{
					skillRefFlagName, skillSkillsFlagName, skillAllFlagName, skillIDFlagName,
					skillDestinationFlagName, skillTokenEnvFlagName,
				} {
					if command.Flags().Changed(flag) {
						return errors.New(skillLockedFlagsUnsupported)
					}
				}
				key := ""
				if len(args) == 1 {
					key = args[0]
				}
				return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
					return c.skills.Restore(command.Context(), skill.RestoreRequest{
						Selection: selection,
						Key:       key,
						Scope:     scopeValue,
						DryRun:    dryRun,
					})
				})
			}
			if len(args) != 1 {
				return errors.New(skillInstallSourceRequired)
			}
			if scopeValue == "" {
				return errors.New(skillInstallScopeRequired)
			}
			parsedFormat, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			var choose skill.CandidateChooser
			if parsedFormat == output.FormatText && !all && len(skills) == 0 && c.terminalInput() {
				choose = c.selectCandidates
			}
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.Install(command.Context(), skill.InstallRequest{
					Selection:   selection,
					Source:      args[0],
					Scope:       scopeValue,
					Skills:      append([]string(nil), skills...),
					All:         all,
					Ref:         refValue,
					ID:          idValue,
					Destination: destination,
					TokenEnv:    tokenEnv,
					DryRun:      dryRun,
					Choose:      choose,
				})
			})
		},
	}
	command.Flags().StringVar(&scopeValue, skillScopeFlagName, "", skillScopeFlagUsage)
	command.Flags().StringArrayVar(&skills, skillSkillsFlagName, nil, skillSkillsFlagUsage)
	command.Flags().BoolVar(&all, skillAllFlagName, false, skillAllFlagUsage)
	command.Flags().StringVar(&refValue, skillRefFlagName, "", skillRefFlagUsage)
	command.Flags().StringVar(&idValue, skillIDFlagName, "", skillIDFlagUsage)
	command.Flags().StringVar(&destination, skillDestinationFlagName, "", skillDestinationUsage)
	command.Flags().StringVar(&tokenEnv, skillTokenEnvFlagName, "", skillTokenEnvFlagUsage)
	command.Flags().BoolVar(&locked, skillLockedFlagName, false, skillLockedFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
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
