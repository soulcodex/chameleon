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
	skillProfileCommand     = "skill-profile"
	skillProfilesFlagName   = "scopes"
	skillProfilesFlagUsage  = "Comma-separated declared scope identifiers"
	skillProfilesRequired   = "skill-profile add requires --scopes with at least one scope id"
	skillProfileShort       = "Manage explicit skill profile compositions"
	skillProfileAddShort    = "Add one explicit skill profile composition"
	skillProfileDeleteShort = "Delete one non-default skill profile definition"
	skillProfileListShort   = "List safe skill profile summaries"
)

// SkillProfiles is the narrow profile mutation and query use case consumed by the CLI.
type SkillProfiles interface {
	AddProfile(ctx context.Context, request skill.ProfileAddRequest) (change.Report, error)
	DeleteProfile(ctx context.Context, request skill.ProfileDeleteRequest) (change.Report, error)
	ListProfiles(ctx context.Context, request skill.ProfileListRequest) (skill.ProfileListReport, error)
}

func (c *CLI) skillProfileCommand() *spf13cobra.Command {
	command := &spf13cobra.Command{Use: skillProfileCommand, Short: skillProfileShort}
	command.AddCommand(c.skillProfileAddCommand(), c.skillProfileDeleteCommand(), c.skillProfileListCommand())
	return command
}

func (c *CLI) skillProfileAddCommand() *spf13cobra.Command {
	scopesValue := ""
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   "add <id>",
		Short: skillProfileAddShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			if scopesValue == "" {
				return errors.New(skillProfilesRequired)
			}
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skillProfiles.AddProfile(command.Context(), skill.ProfileAddRequest{
					Selection: selection,
					ID:        args[0],
					Scopes:    scopesValue,
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().StringVar(&scopesValue, skillProfilesFlagName, "", skillProfilesFlagUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillProfileDeleteCommand() *spf13cobra.Command {
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   "delete <id>",
		Short: skillProfileDeleteShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skillProfiles.DeleteProfile(command.Context(), skill.ProfileDeleteRequest{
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

func (c *CLI) skillProfileListCommand() *spf13cobra.Command {
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   "list",
		Short: skillProfileListShort,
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
			report, err := c.skillProfiles.ListProfiles(command.Context(), skill.ProfileListRequest{Selection: selection})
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
			return c.renderer.WriteProfileList(report.Profiles, parsed)
		},
	}
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
