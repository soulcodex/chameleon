package cobra

import (
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application/change"
)

func (c *CLI) writeMutationReport(report change.Report, runErr error, format output.Format) error {
	if runErr != nil {
		if report.Renderable() {
			if err := c.renderer.WriteInitReport(report, format); err != nil {
				return err
			}
		}
		return runErr
	}
	if err := c.renderer.WriteInitReport(report, format); err != nil {
		return err
	}
	c.findings = report.HasConflicts()
	return nil
}
