package source

import (
	"fmt"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeMarkdownOverLimit = "markdown.over_line_limit"
	messageOverLineLimit  = "Resource has %d physical lines, exceeding the %d-line limit."
	fixOverLineLimit      = "Reduce the file to %d or fewer physical lines, or adjust markdown.max_lines or its exact-path override."
)

// MarkdownBudgetFindings reports a proposed source exceeding its effective physical-line ceiling.
func MarkdownBudgetFindings(policy harness.MarkdownPolicy, path string, raw []byte) []diagnostic.Diagnostic {
	limit, enabled := policy.LimitFor(harness.RelativePath(path))
	if !enabled {
		return nil
	}
	count := harness.CountPhysicalLines(raw)
	if count <= limit {
		return nil
	}
	return []diagnostic.Diagnostic{diagnostic.NewError(
		codeMarkdownOverLimit,
		path,
		diagnostic.Position{},
		fmt.Sprintf(messageOverLineLimit, count, limit),
		fmt.Sprintf(fixOverLineLimit, limit),
	)}
}
