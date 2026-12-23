package agent_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
		require.NoError(t, err)
		assert.Equal(t, raw, string(id))
		target, err := agent.ParseAddTarget(raw)
		require.NoError(t, err)
		assert.Equal(t, id, target.ID)
		assert.Equal(t, harness.RelativePath(raw+".md"), target.RelativePath)
		assert.Equal(t, harness.ResourcePath("roles/"+raw+".md"), target.SourcePath(testCustomDir))
	}
	for _, raw := range []string{"", "Architect", "1role", "role.md", "role/x", "role--x", "role-", "-role", "role.x"} {
		_, err := agent.ParseID(raw)
		assert.True(t, errors.Is(err, agent.ErrAgentID), "ParseID(%q) error = %v, want ErrAgentID", raw, err)
		_, err = agent.ParseAddTarget(raw)
		assert.True(t, errors.Is(err, agent.ErrAgentID), "ParseAddTarget(%q) error = %v, want ErrAgentID", raw, err)
	}
	for _, raw := range []string{"index", "log"} {
		_, err := agent.ParseID(raw)
		assert.NoError(t, err, "ParseID(%q) want canonical id accepted", raw)
		_, err = agent.ParseAddTarget(raw)
		assert.True(t, errors.Is(err, agent.ErrAgentID), "ParseAddTarget(%q) error = %v, want reserved control refusal", raw, err)
	}
}

func TestCheckDeclarationsActiveProfilesAndInactiveStatuses(t *testing.T) {
	complete := agent.Declaration{Path: "agents/complete.md", Metadata: activeMetadata("complete"), Body: []byte(testBody)}
	assert.Empty(t, agent.CheckDeclarations([]agent.Declaration{complete}))
	whitespaceMeta := activeMetadata("incomplete")
	whitespaceMeta.Description = " \t "
	whitespace := agent.Declaration{Path: "agents/incomplete.md", Metadata: whitespaceMeta, Body: []byte(" \n\t")}
	findings := agent.CheckDeclarations([]agent.Declaration{whitespace})
	wantCodes := map[string]bool{"agent.description_required": false, "agent.body_required": false}
	for _, finding := range findings {
		assert.Equal(t, diagnostic.Error, finding.Severity)
		_, ok := wantCodes[finding.Code]
		assert.True(t, ok, "unexpected incomplete finding code %q", finding.Code)
		wantCodes[finding.Code] = true
	}
	for code, found := range wantCodes {
		assert.True(t, found, "missing incomplete finding %q in %#v", code, findings)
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
		require.Len(t, findings, 1, "inactive %s findings = %#v", testCase.status, findings)
		assert.Equal(t, diagnostic.Warning, findings[0].Severity)
		assert.Equal(t, testCase.draft, findings[0].Code)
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
	assert.True(t, duplicateFound, "duplicate findings = %#v, want duplicate on sorted second path", findings)
}
