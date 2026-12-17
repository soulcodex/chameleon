package agent_test

import (
	"errors"
	"testing"

	"github.com/soulcodex/chameleon/internal/domain/agent"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testDescription = "Coordinate release readiness."
	testBody        = "Check the release checklist before tagging.\n"
	testCustomDir   = harness.Folder("roles")
)

func activeMetadata(id string) guidance.Metadata {
	return guidance.Metadata{
		Type:           "Agent",
		TypePresent:    true,
		TypePos:        diagnostic.Position{Line: 1, Column: 1},
		Status:         guidance.StatusStable,
		StatusPos:      diagnostic.Position{Line: 2, Column: 1},
		Description:    testDescription,
		DescriptionPos: diagnostic.Position{Line: 3, Column: 1},
		ID:             id,
		IDPresent:      true,
		IDIsString:     true,
		IDPos:          diagnostic.Position{Line: 4, Column: 1},
	}
}

func TestAgentIDAndAddTargetGrammar(t *testing.T) {
	for _, raw := range []string{"architect", "release-manager", "shift_lead", "a1"} {
		id, err := agent.ParseID(raw)
		if err != nil || string(id) != raw {
			t.Fatalf("ParseID(%q) = (%q, %v), want unchanged valid id", raw, id, err)
		}
		target, err := agent.ParseAddTarget(raw)
		if err != nil || target.ID != id || target.RelativePath != harness.RelativePath(raw+".md") {
			t.Fatalf("ParseAddTarget(%q) = %#v err=%v", raw, target, err)
		}
		if source := target.SourcePath(testCustomDir); source != harness.ResourcePath("roles/"+raw+".md") {
			t.Fatalf("SourcePath(%q) = %q", raw, source)
		}
	}
	for _, raw := range []string{"", "Architect", "1role", "role.md", "role/x", "role--x", "role-", "-role", "role.x"} {
		if _, err := agent.ParseID(raw); !errors.Is(err, agent.ErrAgentID) {
			t.Fatalf("ParseID(%q) error = %v, want ErrAgentID", raw, err)
		}
		if _, err := agent.ParseAddTarget(raw); !errors.Is(err, agent.ErrAgentID) {
			t.Fatalf("ParseAddTarget(%q) error = %v, want ErrAgentID", raw, err)
		}
	}
	for _, raw := range []string{"index", "log"} {
		if _, err := agent.ParseID(raw); err != nil {
			t.Fatalf("ParseID(%q) error = %v, want canonical id accepted", raw, err)
		}
		if _, err := agent.ParseAddTarget(raw); !errors.Is(err, agent.ErrAgentID) {
			t.Fatalf("ParseAddTarget(%q) error = %v, want reserved control refusal", raw, err)
		}
	}
}

func TestCheckDeclarationsActiveProfilesAndInactiveStatuses(t *testing.T) {
	complete := agent.Declaration{Path: "agents/complete.md", Metadata: activeMetadata("complete"), Body: []byte(testBody)}
	if findings := agent.CheckDeclarations([]agent.Declaration{complete}); len(findings) != 0 {
		t.Fatalf("complete active findings = %#v, want none", findings)
	}
	whitespaceMeta := activeMetadata("incomplete")
	whitespaceMeta.Description = " \t "
	whitespace := agent.Declaration{Path: "agents/incomplete.md", Metadata: whitespaceMeta, Body: []byte(" \n\t")}
	findings := agent.CheckDeclarations([]agent.Declaration{whitespace})
	wantCodes := map[string]bool{"agent.description_required": false, "agent.body_required": false}
	for _, finding := range findings {
		if finding.Severity != diagnostic.Error {
			t.Fatalf("incomplete finding = %#v, want error", finding)
		}
		if _, ok := wantCodes[finding.Code]; !ok {
			t.Fatalf("unexpected incomplete finding code %q", finding.Code)
		}
		wantCodes[finding.Code] = true
	}
	for code, found := range wantCodes {
		if !found {
			t.Fatalf("missing incomplete finding %q in %#v", code, findings)
		}
	}

	inactiveMetadata := activeMetadata("inactive")
	inactiveMetadata.Description = ""
	cases := []struct {
		status guidance.Status
		draft  string
	}{
		{status: guidance.StatusDraft, draft: "agent.draft"},
		{status: guidance.StatusDeprecated, draft: "agent.deprecated"},
		{status: guidance.StatusUnknown, draft: "okf.status_unknown"},
	}
	for _, testCase := range cases {
		metadata := inactiveMetadata
		metadata.Status = testCase.status
		inactive := agent.Declaration{Path: "agents/" + testCase.draft + ".md", Metadata: metadata}
		findings = agent.CheckDeclarations([]agent.Declaration{inactive})
		if len(findings) != 1 || findings[0].Severity != diagnostic.Warning || findings[0].Code != testCase.draft {
			t.Fatalf("inactive %s findings = %#v, want only warning", testCase.status, findings)
		}
	}

	duplicate := complete
	duplicate.Path = "agents/other.md"
	duplicate.Metadata = activeMetadata("complete")
	findings = agent.CheckDeclarations([]agent.Declaration{duplicate, complete})
	duplicateFound := false
	for _, finding := range findings {
		if finding.Code == "agent.duplicate_id" && finding.Path == duplicate.Path {
			duplicateFound = true
		}
	}
	if !duplicateFound {
		t.Fatalf("duplicate findings = %#v, want duplicate on sorted second path", findings)
	}
}
