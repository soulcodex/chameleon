package check_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type staticSource struct {
	snapshot check.Snapshot
	err      error
}

func (s staticSource) Load(context.Context, check.Request) (check.Snapshot, error) {
	return s.snapshot, s.err
}

const (
	testGuidanceType   = "Guidance"
	testDocumentBody   = "body\n"
	testDraftAgentPath = "agents/draft.md"
)

func routedMetadata(meta guidance.Metadata) guidance.Metadata {
	if meta.Type == "" {
		meta.Type = testGuidanceType
	}
	meta.TypePresent = true
	meta.TypePos = diagnostic.Position{Line: 1, Column: 1}
	meta.StatusPos = diagnostic.Position{Line: 2, Column: 1}
	if meta.Description == "" {
		meta.Description = "Fixture routing description."
	}
	if !meta.WhenPresent {
		meta.WhenPresent = true
		meta.When = []string{"fixture task"}
	}
	if !meta.UnlessPresent {
		meta.UnlessPresent = true
		meta.Unless = []string{}
	}
	return meta
}

func validRule(path string, meta guidance.Metadata) check.Resource {
	meta = routedMetadata(meta)
	return check.Resource{
		Kind: check.ResourceRule,
		Path: path,
		Raw:  []byte("---\ntype: Guidance\n---\nbody\n"),
		Document: &guidance.Document{
			Body:     []byte(testDocumentBody),
			ParseOK:  true,
			Metadata: meta,
		},
	}
}

func validAgent(path, id string, status guidance.Status) check.Resource {
	meta := guidance.Metadata{
		Type:           "Agent",
		TypePresent:    true,
		TypePos:        diagnostic.Position{Line: 1, Column: 1},
		ID:             id,
		IDPresent:      true,
		IDIsString:     true,
		IDPos:          diagnostic.Position{Line: 2, Column: 1},
		Status:         status,
		StatusPos:      diagnostic.Position{Line: 3, Column: 1},
		Description:    "Fixture agent description.",
		DescriptionPos: diagnostic.Position{Line: 4, Column: 1},
	}
	return check.Resource{
		Kind: check.ResourceAgent,
		Path: path,
		Raw:  []byte("---\ntype: Agent\nid: role\n---\nbody\n"),
		Document: &guidance.Document{
			Body:     []byte(testDocumentBody),
			ParseOK:  true,
			Metadata: meta,
		},
	}
}

func runSnapshot(t *testing.T, snapshot check.Snapshot) check.Report {
	t.Helper()
	report, err := check.New(staticSource{snapshot: snapshot}, testPresence{}, noopInspector{}).Run(context.Background(), check.Request{})
	require.NoError(t, err)
	return report
}

type noopInspector struct{}

func (noopInspector) Inspect(context.Context, check.Snapshot, source.TargetSelection) ([]diagnostic.Diagnostic, error) {
	return nil, nil
}

func readyLock() skilldomain.LockState {
	return skilldomain.LockState{
		Present: true,
		Valid:   true,
		Lock:    skilldomain.Lock{SchemaVersion: skilldomain.LockSchemaVersion, Entries: []skilldomain.LockEntry{}},
	}
}

type testPresence struct{}

func (testPresence) Has(string) bool {
	return false
}

func TestCheckProfilesDraftsAndDuplicateAgentIDs(t *testing.T) {
	secretStatus := "SUPER_SECRET_STATUS"
	secretID := "SUPER_SECRET_ID"
	snapshot := check.Snapshot{
		Manifest:      harness.DefaultManifest(),
		ManifestValid: true,
		Lock:          readyLock(),
		Resources: []check.Resource{
			validRule("rules/valid.md", guidance.Metadata{Status: guidance.StatusStable}),
			validRule("rules/draft.md", guidance.Metadata{Status: guidance.StatusDraft}),
			validRule("rules/deprecated.md", guidance.Metadata{Status: guidance.StatusDeprecated}),
			validRule("rules/unknown-status.md", guidance.Metadata{Status: guidance.StatusUnknown, StatusRaw: secretStatus}),
			validRule("rules/unknown-type.md", guidance.Metadata{Status: guidance.StatusStable, Type: "Reference"}),
			validAgent("agents/a.md", "shared-id", guidance.StatusStable),
			validAgent("agents/b.md", "shared-id", guidance.StatusStable),
			validAgent("agents/c.md", secretID, guidance.StatusStable),
			validAgent(testDraftAgentPath, "draft-agent", guidance.StatusDraft),
		},
	}
	report := runSnapshot(t, snapshot)
	require.True(t, report.HasErrors())
	wantErrors := []string{
		"agents/b.md:agent.duplicate_id",
		"agents/c.md:agent.id_invalid",
		"rules/unknown-type.md:rule.profile_type",
	}
	require.Len(t, report.Errors, len(wantErrors))
	for index, want := range wantErrors {
		assert.Equal(t, want, report.Errors[index].Path+":"+report.Errors[index].Code)
	}
	wantWarnings := []string{
		"agents/draft.md:agent.draft",
		"rules/deprecated.md:rule.deprecated",
		"rules/draft.md:rule.draft",
		"rules/unknown-status.md:okf.status_unknown",
	}
	require.Len(t, report.Warnings, len(wantWarnings))
	for index, want := range wantWarnings {
		assert.Equal(t, want, report.Warnings[index].Path+":"+report.Warnings[index].Code)
	}
	rendered := fmt.Sprintf("%#v", report)
	assert.NotContains(t, rendered, secretStatus)
	assert.NotContains(t, rendered, secretID)
}

func TestCheckLineBudgetAndNullSemantics(t *testing.T) {
	long := strings.Repeat("line\n", 301)
	overPath := "rules/over.md"
	okPath := "rules/ok.md"
	resources := func(raw string) []check.Resource {
		overMeta := routedMetadata(guidance.Metadata{Status: guidance.StatusStable})
		return []check.Resource{
			validRule(okPath, guidance.Metadata{Status: guidance.StatusStable}),
			{
				Kind:     check.ResourceRule,
				Path:     overPath,
				Raw:      []byte(raw),
				Document: &guidance.Document{Body: []byte("body\n"), ParseOK: true, Metadata: overMeta},
			},
		}
	}

	t.Run("default omitted reports over limit", func(t *testing.T) {
		report := runSnapshot(t, check.Snapshot{
			Manifest: harness.DefaultManifest(), ManifestValid: true, Lock: readyLock(), Resources: resources(long),
		})
		require.Len(t, report.Errors, 1)
		assert.Equal(t, "markdown.over_line_limit", report.Errors[0].Code)
		assert.Equal(t, overPath, report.Errors[0].Path)
		assert.Contains(t, report.Errors[0].Message, "301")
		assert.Contains(t, report.Errors[0].Message, "300")
	})

	t.Run("exact override applies to path only", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Markdown.Overrides[harness.RelativePath(overPath)] = 301
		report := runSnapshot(t, check.Snapshot{Manifest: manifest, ManifestValid: true, Lock: readyLock(), Resources: resources(long)})
		assert.Empty(t, report.Errors)
	})

	t.Run("null disables ceilings but keeps other errors", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Markdown.Limit = harness.LineLimit{Present: true, Null: true}
		manifest.Markdown.Overrides[harness.RelativePath(overPath)] = 2
		items := resources(strings.Repeat("line\n", 600))
		items = append(items, validRule("rules/bad.md", guidance.Metadata{Status: guidance.StatusStable, Type: "Reference"}))
		report := runSnapshot(t, check.Snapshot{Manifest: manifest, ManifestValid: true, Lock: readyLock(), Resources: items})
		require.Len(t, report.Errors, 1)
		assert.Equal(t, "rule.profile_type", report.Errors[0].Code)
	})

	t.Run("positive global re-enables override", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Markdown.Limit = harness.LineLimit{Present: true, Value: 400}
		manifest.Markdown.Overrides[harness.RelativePath(overPath)] = 300
		report := runSnapshot(t, check.Snapshot{Manifest: manifest, ManifestValid: true, Lock: readyLock(), Resources: resources(long)})
		require.Len(t, report.Errors, 1)
		assert.Equal(t, "markdown.over_line_limit", report.Errors[0].Code)
		assert.Contains(t, report.Errors[0].Message, "300")
	})
}

func TestCheckRoutingProfileFindings(t *testing.T) {
	incompleteMeta := guidance.Metadata{
		Type: testGuidanceType, TypePresent: true, TypePos: diagnostic.Position{Line: 1, Column: 1},
		Status: guidance.StatusStable, StatusPos: diagnostic.Position{Line: 2, Column: 1},
	}
	snapshot := check.Snapshot{
		Manifest:      harness.DefaultManifest(),
		ManifestValid: true,
		Lock:          readyLock(),
		Resources: []check.Resource{
			{
				Kind: check.ResourceRule,
				Path: "rules/incomplete.md",
				Raw:  []byte("---\ntype: Guidance\n---\n   \n"),
				Document: &guidance.Document{
					Body:     []byte("   \n"),
					ParseOK:  true,
					Metadata: incompleteMeta,
				},
			},
			{
				Kind: check.ResourceRule,
				Path: "rules/draft-incomplete.md",
				Raw:  []byte("---\ntype: Guidance\nstatus: draft\n---\n"),
				Document: &guidance.Document{
					ParseOK: true,
					Metadata: guidance.Metadata{
						Type: testGuidanceType, TypePresent: true, TypePos: diagnostic.Position{Line: 1, Column: 1},
						Status: guidance.StatusDraft, StatusPos: diagnostic.Position{Line: 2, Column: 1},
					},
				},
			},
			validRule("rules/empty-unless.md", guidance.Metadata{Status: guidance.StatusStable}),
		},
	}
	report := runSnapshot(t, snapshot)
	wantErrors := []string{
		"rules/incomplete.md:rule.routing_body",
		"rules/incomplete.md:rule.routing_description",
		"rules/incomplete.md:rule.routing_unless",
		"rules/incomplete.md:rule.routing_when",
	}
	require.Len(t, report.Errors, len(wantErrors))
	for index, want := range wantErrors {
		assert.Equal(t, want, report.Errors[index].Path+":"+report.Errors[index].Code)
	}
	require.Len(t, report.Warnings, 1)
	assert.Equal(t, "rules/draft-incomplete.md", report.Warnings[0].Path)
	assert.Equal(t, "rule.draft", report.Warnings[0].Code)
}

func TestCheckWarningOnlyReportIsSuccessful(t *testing.T) {
	snapshot := check.Snapshot{
		Manifest:      harness.DefaultManifest(),
		ManifestValid: true,
		Lock:          readyLock(),
		Resources:     []check.Resource{validRule("rules/draft.md", guidance.Metadata{Status: guidance.StatusDraft})},
	}
	report := runSnapshot(t, snapshot)
	assert.False(t, report.HasErrors())
	require.Len(t, report.Warnings, 1)
	assert.Equal(t, "rule.draft", report.Warnings[0].Code)
}
