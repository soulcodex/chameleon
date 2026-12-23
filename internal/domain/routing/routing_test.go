package routing_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

func completeRule(path string, status guidance.Status) routing.Rule {
	return routing.Rule{
		Path: harness.ResourcePath(path),
		Body: []byte("guidance body\n"),
		Metadata: guidance.Metadata{
			Type:          "Guidance",
			TypePresent:   true,
			Status:        status,
			Description:   "Useful description",
			WhenPresent:   true,
			When:          []string{"Writing prose"},
			UnlessPresent: true,
			Unless:        []string{},
		},
	}
}

func TestBuildSelectsActiveCompleteGuidanceOnly(t *testing.T) {
	active := completeRule("guidance/nested/other.md", guidance.StatusStable)
	active.Metadata.Description = "Nested other"
	second := completeRule("guidance/active.md", guidance.StatusStable)
	second.Metadata.Unless = []string{"Deploying"}
	draft := completeRule("guidance/draft.md", guidance.StatusDraft)
	deprecated := completeRule("guidance/deprecated.md", guidance.StatusDeprecated)
	unknown := completeRule("guidance/unknown.md", guidance.StatusUnknown)
	missingWhen := completeRule("guidance/missing-when.md", guidance.StatusStable)
	missingWhen.Metadata.WhenPresent = false
	missingWhen.Metadata.When = nil
	missingUnless := completeRule("guidance/missing-unless.md", guidance.StatusStable)
	missingUnless.Metadata.UnlessPresent = false
	blankDescription := completeRule("guidance/blank.md", guidance.StatusStable)
	blankDescription.Metadata.Description = "   "
	emptyBody := completeRule("guidance/empty.md", guidance.StatusStable)
	emptyBody.Body = []byte(" \n\t")

	plan := routing.Build([]routing.Rule{
		active, second, draft, deprecated, unknown, missingWhen, missingUnless, blankDescription, emptyBody,
	})
	require.Len(t, plan.Entries, 2)
	assert.Equal(t, harness.ResourcePath("guidance/active.md"), plan.Entries[0].Path)
	assert.Equal(t, "Useful description", plan.Entries[0].Description)
	assert.Equal(t, []string{"Writing prose"}, plan.Entries[0].When)
	assert.Equal(t, []string{"Deploying"}, plan.Entries[0].Unless)
	assert.Equal(t, harness.ResourcePath("guidance/nested/other.md"), plan.Entries[1].Path)
	assert.Equal(t, "Nested other", plan.Entries[1].Description)
	assert.Empty(t, plan.Entries[1].Unless)
	assert.True(t, guidance.ActiveRule(second.Metadata, second.Body), "explicit empty unless rule should be active")
}
