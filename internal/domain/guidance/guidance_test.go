package guidance_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
)

func TestDeprecatedRuleWarnsWithoutActiveRoutingRequirements(t *testing.T) {
	metadata := guidance.Metadata{
		Type:        "Guidance",
		TypePresent: true,
		TypePos:     diagnostic.Position{Line: 1, Column: 1},
		Status:      guidance.StatusDeprecated,
		StatusPos:   diagnostic.Position{Line: 2, Column: 1},
	}
	findings := guidance.CheckRule("rules/retired.md", metadata, nil)
	require.Len(t, findings, 1)
	assert.Equal(t, "rule.deprecated", findings[0].Code)
	assert.Equal(t, "rules/retired.md", findings[0].Path)
	assert.Equal(t, diagnostic.Warning, findings[0].Severity)
	assert.False(t, guidance.ActiveRule(metadata, nil))
}
