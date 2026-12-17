package check_test

import (
	"testing"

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
		Resources:     []check.Resource{active, incomplete, draft},
	}
	report := runSnapshot(t, snapshot)
	wantErrors := []string{
		"agents/incomplete.md:agent.body_required",
		"agents/incomplete.md:agent.description_required",
	}
	if len(report.Errors) != len(wantErrors) {
		t.Fatalf("errors = %#v, want %v", report.Errors, wantErrors)
	}
	for index, want := range wantErrors {
		if got := report.Errors[index].Path + ":" + report.Errors[index].Code; got != want {
			t.Fatalf(testErrorFormat, index, got, want)
		}
	}
	if len(report.Warnings) != 1 || report.Warnings[0].Path != testDraftAgentPath || report.Warnings[0].Code != "agent.draft" {
		t.Fatalf("warnings = %#v, want only draft warning", report.Warnings)
	}
}
