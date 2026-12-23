package cobra

import (
	spf13cobra "github.com/spf13/cobra"

	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
)

func (c *CLI) runSkillMutation(command *spf13cobra.Command, rawFormat string, execute func(source.RootSelection) (change.Report, error)) error {
	format, err := output.ParseFormat(rawFormat)
	if err != nil {
		return err
	}
	selection, err := rootSelection(command)
	if err != nil {
		return err
	}
	report, runErr := execute(selection)
	return c.writeMutationReport(report, runErr, format)
}
