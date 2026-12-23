package markdown

import (
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	guidanceDraftSource = "---\n" +
		"type: Guidance\n" +
		"status: draft\n" +
		"description: Describe the guidance this rule provides.\n" +
		"x-chameleon-when:\n" +
		"  - Describe when this rule applies.\n" +
		"x-chameleon-unless:\n" +
		"  - Describe when this rule does not apply.\n" +
		"---\n" +
		"Write the guidance body here.\n"

	agentDraftHeader = "---\ntype: Agent\nid: "
	agentDraftBody   = "\nstatus: draft\ndescription: Describe the role this agent provides.\n---\nWrite the agent instructions here.\n"
)

// Parser adapts Markdown source parsing and minimal draft creation for source authoring.
type Parser struct{}

// Parse frames source frontmatter and extracts selected OKF metadata.
func (Parser) Parse(data []byte, path string) (guidance.Document, []diagnostic.Diagnostic) {
	return Parse(data, path)
}

// GuidanceDraft returns the minimal inactive OKF Guidance draft source template.
func (Parser) GuidanceDraft() []byte {
	return []byte(guidanceDraftSource)
}

// AgentDraft returns the minimal inactive OKF Agent draft source template for one canonical id.
func (Parser) AgentDraft(id harness.PortableID) []byte {
	return []byte(agentDraftHeader + string(id) + agentDraftBody)
}
