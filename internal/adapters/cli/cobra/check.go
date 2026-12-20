package cobra

import (
	"errors"

	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
)

const (
	rootFlagName      = "root"
	formatFlagName    = "format"
	configDirFlagName = "config-dir"
	checkCommand      = "check"
	doctorCommand     = "doctor"
	checkShort        = "Validate the portable harness offline"
	doctorShort       = "Alias for check with the same offline validation engine"
	rootFlagUsage     = "Explicit harness directory"
	formatFlagUsage   = "Report format: text or json"
	configDirUsage    = "Explicit OpenCode configuration root"
	errConfigDirPath  = "--config-dir requires a path"
)

func (c *CLI) checkCommand(name, short string) *spf13cobra.Command {
	format := string(output.FormatText)
	configDir := ""
	command := &spf13cobra.Command{
		Use:   name,
		Short: short,
		Args:  spf13cobra.NoArgs,
		RunE: func(command *spf13cobra.Command, _ []string) error {
			changed := command.Flags().Changed(configDirFlagName) || command.Root().PersistentFlags().Changed(configDirFlagName)
			if changed && configDir == "" {
				return errors.New(errConfigDirPath)
			}
			return c.runCheck(command, format, configDir, changed)
		},
	}
	command.Flags().StringVar(&format, formatFlagName, string(output.FormatText), formatFlagUsage)
	command.Flags().StringVar(&configDir, configDirFlagName, "", configDirUsage)
	return command
}

func (c *CLI) runCheck(command *spf13cobra.Command, rawFormat, configDir string, configDirExplicit bool) error {
	format, err := output.ParseFormat(rawFormat)
	if err != nil {
		return err
	}
	rootPath, err := command.Flags().GetString(rootFlagName)
	if err != nil {
		return err
	}
	request := check.Request{
		Root: source.RootSelection{
			Explicit: command.Root().PersistentFlags().Changed(rootFlagName),
			Path:     rootPath,
		},
		Target: source.TargetSelection{
			Explicit: configDirExplicit,
			Path:     configDir,
		},
	}
	report, err := c.checker.Run(command.Context(), request)
	if err != nil {
		return err
	}
	if err := c.renderer.WriteReport(report, format); err != nil {
		return err
	}
	c.findings = report.HasErrors()
	return nil
}
