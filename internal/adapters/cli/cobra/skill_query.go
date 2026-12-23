package cobra

import (
	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	skillListCommand    = "list"
	skillInspectCommand = "inspect"
	skillEnableCommand  = "enable"
	skillDisableCommand = "disable"
	skillListShort      = "List safe skill declaration and lock status summaries"
	skillInspectShort   = "Inspect one declared skill's source, lock evidence and findings"
	skillEnableShort    = "Enable one declared skill while preserving payload and lock"
	skillDisableShort   = "Disable one declared skill while preserving payload and lock"
)

func (c *CLI) skillListCommand() *spf13cobra.Command {
	scopeValue := ""
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillListCommand + " [--scope <scope>]",
		Short: skillListShort,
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
			report, err := c.skills.ListEntries(command.Context(), skill.ListRequest{
				Selection: selection,
				Scope:     scopeValue,
			})
			if err != nil {
				return err
			}
			if err := c.renderer.WriteSkillList(report, parsed); err != nil {
				return err
			}
			c.findings = diagnostic.HasErrors(report.Findings)
			return nil
		},
	}
	command.Flags().StringVar(&scopeValue, skillScopeFlagName, "", skillScopeFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillInspectCommand() *spf13cobra.Command {
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillInspectCommand + " <scope/id>",
		Short: skillInspectShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			parsed, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			report, err := c.skills.InspectEntry(command.Context(), skill.InspectRequest{
				Selection: selection,
				Key:       args[0],
			})
			if err != nil {
				return err
			}
			if err := c.renderer.WriteSkillInspect(report, parsed); err != nil {
				return err
			}
			c.findings = diagnostic.HasErrors(report.Findings)
			return nil
		},
	}
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillToggleCommand(name, short string, enabled bool) *spf13cobra.Command {
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   name + " <scope/id>",
		Short: short,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.SetEnabled(command.Context(), skill.SetEnabledRequest{
					Selection: selection,
					Key:       args[0],
					Enabled:   enabled,
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}
