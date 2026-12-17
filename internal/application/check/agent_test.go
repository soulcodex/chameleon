package check_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestCheckActiveAgentRequiresDescriptionAndBody(t *testing.T) {
	active := validAgent("agents/active.md", "active-role", guidance.StatusStable)
	active.Document.Metadata.Description = "Active fixture agent."
	active.Document.Body = []byte("Act along fixture instructions.\n")
	incomplete := validAgent("agents/incomplete.md", "incomplete-role", guidance.StatusStable)
	incomplete.Document.Metadata.Description = " \t "
	incomplete.Document.Body = []byte(" \n")
	draft := validAgent("agents/draft.md", "draft-role", guidance.StatusDraft)
	draft.Document.Metadata.Description = ""
	draft.Document.Body = nil
	snapshot := check.Snapshot{
		Manifest:      harness.DefaultManifest(),
		ManifestValid: true,
		Lock:          readyLock(),
		Resources:     []check.Resource{active, incomplete, draft},
	}
	report := runSnapshot(t, snapshot)
	wantErrors := []string{
		"agents/incomplete.md:agent.body_required",
		"agents/incomplete.md:agent.description_required",
	}
	require.Len(t, report.Errors, len(wantErrors))
	for index, want := range wantErrors {
		assert.Equal(t, want, report.Errors[index].Path+":"+report.Errors[index].Code)
	}
	require.Len(t, report.Warnings, 1)
	assert.Equal(t, testDraftAgentPath, report.Warnings[0].Path)
	assert.Equal(t, "agent.draft", report.Warnings[0].Code)
}
