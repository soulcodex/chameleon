package cobra

import (
	"errors"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	skillCheckUpdatesCommand  = "check-updates"
	skillUpdateCommand        = "update"
	skillImportCommand        = "import"
	skillRemoveCommand        = "remove"
	skillDeleteAlias          = "delete"
	skillRecoverCommand       = "recover-metadata"
	skillSourceFlagName       = "source"
	skillImportPathUsage      = "Explicit existing directory to import as a read-only source"
	skillLifecycleAllUsage    = "Select every declared skill entry"
	skillSourceFlagUsage      = "Explicit candidate repository for metadata recovery"
	skillRecoverRefUsage      = "Optional candidate ref that proves the declared repository revision"
	skillCheckUpdatesShort    = "Inspect declared remote selector candidates without writes"
	skillUpdateShort          = "Apply tracked branch revisions for selected skill entries"
	skillImportShort          = "Copy one external directory into a declared local scope"
	skillRemoveShort          = "Unregister one selected skill and unchanged owned remote payload"
	skillRecoverMetadataShort = "Verify installed payload and repair selected derived lock evidence"
	skillImportPathRequired   = "skill import requires --path with an existing directory"
	skillImportScopeRequired  = "skill import requires --scope with a declared scope id"
	skillRecoverSourceMissing = "skill recover-metadata requires --source <repo>"
)

func (c *CLI) skillCheckUpdatesCommand() *spf13cobra.Command {
	scopeValue := ""
	all := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillCheckUpdatesCommand + " [<scope/id>]",
		Short: skillCheckUpdatesShort,
		Args:  spf13cobra.MaximumNArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			parsed, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			key := ""
			if len(args) == 1 {
				key = args[0]
			}
			report, runErr := c.skills.CheckUpdates(command.Context(), skill.CheckUpdatesRequest{
				Selection: selection,
				Key:       key,
				Scope:     scopeValue,
				All:       all,
			})
			return c.writeUpdateReport(report, runErr, parsed)
		},
	}
	command.Flags().StringVar(&scopeValue, skillScopeFlagName, "", skillScopeFlagUsage)
	command.Flags().BoolVar(&all, skillAllFlagName, false, skillLifecycleAllUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillUpdateCommand() *spf13cobra.Command {
	scopeValue := ""
	all := false
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillUpdateCommand + " [<scope/id>]",
		Short: skillUpdateShort,
		Args:  spf13cobra.MaximumNArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			parsed, err := output.ParseFormat(format)
			if err != nil {
				return err
			}
			selection, err := rootSelection(command)
			if err != nil {
				return err
			}
			key := ""
			if len(args) == 1 {
				key = args[0]
			}
			report, runErr := c.skills.Update(command.Context(), skill.UpdateRequest{
				Selection: selection,
				Key:       key,
				Scope:     scopeValue,
				All:       all,
				DryRun:    dryRun,
			})
			return c.writeUpdateReport(report, runErr, parsed)
		},
	}
	command.Flags().StringVar(&scopeValue, skillScopeFlagName, "", skillScopeFlagUsage)
	command.Flags().BoolVar(&all, skillAllFlagName, false, skillLifecycleAllUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillImportCommand() *spf13cobra.Command {
	pathValue := ""
	scopeValue := ""
	idValue := ""
	destination := ""
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillImportCommand,
		Short: skillImportShort,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			if pathValue == "" {
				return errors.New(skillImportPathRequired)
			}
			if scopeValue == "" {
				return errors.New(skillImportScopeRequired)
			}
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.Import(command.Context(), skill.ImportRequest{
					Selection:   selection,
					Path:        pathValue,
					Scope:       scopeValue,
					ID:          idValue,
					Destination: destination,
					DryRun:      dryRun,
				})
			})
		},
	}
	command.Flags().StringVar(&pathValue, skillPathFlagName, "", skillImportPathUsage)
	command.Flags().StringVar(&scopeValue, skillScopeFlagName, "", skillScopeFlagUsage)
	command.Flags().StringVar(&idValue, skillIDFlagName, "", skillIDFlagUsage)
	command.Flags().StringVar(&destination, skillDestinationFlagName, "", skillDestinationUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillRemoveCommand() *spf13cobra.Command {
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:     skillRemoveCommand + " <scope/id>",
		Aliases: []string{skillDeleteAlias},
		Short:   skillRemoveShort,
		Args:    spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.Remove(command.Context(), skill.RemoveRequest{
					Selection: selection,
					Key:       args[0],
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) skillRecoverMetadataCommand() *spf13cobra.Command {
	sourceValue := ""
	refValue := ""
	dryRun := false
	format := string(output.FormatText)
	command := &spf13cobra.Command{
		Use:   skillRecoverCommand + " <scope/id>",
		Short: skillRecoverMetadataShort,
		Args:  spf13cobra.ExactArgs(1),
		RunE: func(command *spf13cobra.Command, args []string) error {
			if sourceValue == "" {
				return errors.New(skillRecoverSourceMissing)
			}
			return c.runSkillMutation(command, format, func(selection source.RootSelection) (change.Report, error) {
				return c.skills.RecoverMetadata(command.Context(), skill.RecoverRequest{
					Selection: selection,
					Key:       args[0],
					Source:    sourceValue,
					Ref:       refValue,
					DryRun:    dryRun,
				})
			})
		},
	}
	command.Flags().StringVar(&sourceValue, skillSourceFlagName, "", skillSourceFlagUsage)
	command.Flags().StringVar(&refValue, skillRefFlagName, "", skillRecoverRefUsage)
	command.Flags().BoolVar(&dryRun, dryRunFlagName, false, dryRunFlagUsage)
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	return command
}

func (c *CLI) writeUpdateReport(report skill.UpdateReport, runErr error, format output.Format) error {
	if runErr != nil {
		if report.Renderable() {
			if err := c.renderer.WriteUpdateReport(report, format); err != nil {
				return err
			}
		}
		return runErr
	}
	if err := c.renderer.WriteUpdateReport(report, format); err != nil {
		return err
	}
	c.findings = len(report.Conflicts) > 0
	return nil
}
