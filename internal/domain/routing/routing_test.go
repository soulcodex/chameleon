package routing_test

import (
	"testing"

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
	if len(plan.Entries) != 2 {
		t.Fatalf("entries = %#v, want two active complete rules", plan.Entries)
	}
	if plan.Entries[0].Path != "guidance/active.md" || plan.Entries[0].Description != "Useful description" {
		t.Fatalf("first entry = %#v", plan.Entries[0])
	}
	if len(plan.Entries[0].When) != 1 || plan.Entries[0].When[0] != "Writing prose" ||
		len(plan.Entries[0].Unless) != 1 || plan.Entries[0].Unless[0] != "Deploying" {
		t.Fatalf("first applicability = %#v", plan.Entries[0])
	}
	if plan.Entries[1].Path != "guidance/nested/other.md" || plan.Entries[1].Description != "Nested other" ||
		len(plan.Entries[1].Unless) != 0 {
		t.Fatalf("second entry = %#v", plan.Entries[1])
	}
	if !guidance.ActiveRule(second.Metadata, second.Body) {
		t.Fatal("explicit empty unless rule should be active")
	}
}
