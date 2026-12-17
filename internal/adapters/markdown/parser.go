package markdown

import (
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const guidanceDraftSource = "---\n" +
	"type: Guidance\n" +
	"status: draft\n" +
	"description: Describe the guidance this rule provides.\n" +
	"x-chameleon-when:\n" +
	"  - Describe when this rule applies.\n" +
	"x-chameleon-unless:\n" +
	"  - Describe when this rule does not apply.\n" +
	"---\n" +
	"Write the guidance body here.\n"

// Parser adapts Markdown source parsing and minimal Guidance draft creation for rule authoring.
type Parser struct{}

// Parse frames source frontmatter and extracts selected OKF metadata.
func (Parser) Parse(data []byte, path string) (check.Document, []diagnostic.Diagnostic) {
	return Parse(data, path)
}

// GuidanceDraft returns the minimal inactive OKF Guidance draft source template.
func (Parser) GuidanceDraft() []byte {
	return []byte(guidanceDraftSource)
}
