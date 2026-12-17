package harness

import (
	"fmt"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	codeMarkdownOverLimit = "markdown.over_line_limit"
	messageOverLineLimit  = "Resource has %d physical lines, exceeding the %d-line limit."
	fixOverLineLimit      = "Reduce the file to %d or fewer physical lines, or adjust markdown.max_lines or its exact-path override."
)

// MarkdownBudgetFindings reports a proposed resource exceeding its effective physical-line ceiling.
func MarkdownBudgetFindings(policy MarkdownPolicy, path string, raw []byte) []diagnostic.Diagnostic {
	limit, enabled := policy.LimitFor(RelativePath(path))
	if !enabled {
		return nil
	}
	count := CountPhysicalLines(raw)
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
