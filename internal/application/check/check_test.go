package check_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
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
	testErrorFormat    = "error[%d] = %q, want %q"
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
		Document: &check.Document{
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
		Document: &check.Document{
			Body:     []byte(testDocumentBody),
			ParseOK:  true,
			Metadata: meta,
		},
	}
}

func runSnapshot(t *testing.T, snapshot check.Snapshot) check.Report {
	t.Helper()
	report, err := check.New(staticSource{snapshot: snapshot}, testPresence{}).Run(context.Background(), check.Request{})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return report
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
		Resources: []check.Resource{
			validRule("rules/valid.md", guidance.Metadata{Status: guidance.StatusStable}),
			validRule("rules/draft.md", guidance.Metadata{Status: guidance.StatusDraft}),
			validRule("rules/unknown-status.md", guidance.Metadata{Status: guidance.StatusUnknown, StatusRaw: secretStatus}),
			validRule("rules/unknown-type.md", guidance.Metadata{Status: guidance.StatusStable, Type: "Reference"}),
			validAgent("agents/a.md", "shared-id", guidance.StatusStable),
			validAgent("agents/b.md", "shared-id", guidance.StatusStable),
			validAgent("agents/c.md", secretID, guidance.StatusStable),
			validAgent(testDraftAgentPath, "draft-agent", guidance.StatusDraft),
		},
	}
	report := runSnapshot(t, snapshot)
	if !report.HasErrors() {
		t.Fatal("report with profile failures should have errors")
	}
	wantErrors := []string{
		"agents/b.md:agent.duplicate_id",
		"agents/c.md:agent.id_invalid",
		"rules/unknown-type.md:rule.profile_type",
	}
	if len(report.Errors) != len(wantErrors) {
		t.Fatalf("errors = %#v, want codes %v", report.Errors, wantErrors)
	}
	for index, want := range wantErrors {
		got := report.Errors[index].Path + ":" + report.Errors[index].Code
		if got != want {
			t.Fatalf(testErrorFormat, index, got, want)
		}
	}
	wantWarnings := []string{
		"agents/draft.md:agent.draft",
		"rules/draft.md:rule.draft",
		"rules/unknown-status.md:okf.status_unknown",
	}
	if len(report.Warnings) != len(wantWarnings) {
		t.Fatalf("warnings = %#v, want codes %v", report.Warnings, wantWarnings)
	}
	for index, want := range wantWarnings {
		got := report.Warnings[index].Path + ":" + report.Warnings[index].Code
		if got != want {
			t.Fatalf("warning[%d] = %q, want %q", index, got, want)
		}
	}
	rendered := fmt.Sprintf("%#v", report)
	if strings.Contains(rendered, secretStatus) || strings.Contains(rendered, secretID) {
		t.Fatalf("report leaked unknown metadata value: %s", rendered)
	}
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
				Document: &check.Document{Body: []byte("body\n"), ParseOK: true, Metadata: overMeta},
			},
		}
	}

	t.Run("default omitted reports over limit", func(t *testing.T) {
		report := runSnapshot(t, check.Snapshot{
			Manifest: harness.DefaultManifest(), ManifestValid: true, Resources: resources(long),
		})
		if len(report.Errors) != 1 || report.Errors[0].Code != "markdown.over_line_limit" ||
			report.Errors[0].Path != overPath ||
			!strings.Contains(report.Errors[0].Message, "301") ||
			!strings.Contains(report.Errors[0].Message, "300") {
			t.Fatalf("errors = %#v", report.Errors)
		}
	})

	t.Run("exact override applies to path only", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Markdown.Overrides[harness.RelativePath(overPath)] = 301
		report := runSnapshot(t, check.Snapshot{Manifest: manifest, ManifestValid: true, Resources: resources(long)})
		if len(report.Errors) != 0 {
			t.Fatalf("errors = %#v, want none", report.Errors)
		}
	})

	t.Run("null disables ceilings but keeps other errors", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Markdown.Limit = harness.LineLimit{Present: true, Null: true}
		manifest.Markdown.Overrides[harness.RelativePath(overPath)] = 2
		items := resources(strings.Repeat("line\n", 600))
		items = append(items, validRule("rules/bad.md", guidance.Metadata{Status: guidance.StatusStable, Type: "Reference"}))
		report := runSnapshot(t, check.Snapshot{Manifest: manifest, ManifestValid: true, Resources: items})
		if len(report.Errors) != 1 || report.Errors[0].Code != "rule.profile_type" {
			t.Fatalf("errors = %#v, want only rule profile failure", report.Errors)
		}
	})

	t.Run("positive global re-enables override", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Markdown.Limit = harness.LineLimit{Present: true, Value: 400}
		manifest.Markdown.Overrides[harness.RelativePath(overPath)] = 300
		report := runSnapshot(t, check.Snapshot{Manifest: manifest, ManifestValid: true, Resources: resources(long)})
		if len(report.Errors) != 1 || report.Errors[0].Code != "markdown.over_line_limit" ||
			!strings.Contains(report.Errors[0].Message, "300") {
			t.Fatalf("errors = %#v", report.Errors)
		}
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
		Resources: []check.Resource{
			{
				Kind: check.ResourceRule,
				Path: "rules/incomplete.md",
				Raw:  []byte("---\ntype: Guidance\n---\n   \n"),
				Document: &check.Document{
					Body:     []byte("   \n"),
					ParseOK:  true,
					Metadata: incompleteMeta,
				},
			},
			{
				Kind: check.ResourceRule,
				Path: "rules/draft-incomplete.md",
				Raw:  []byte("---\ntype: Guidance\nstatus: draft\n---\n"),
				Document: &check.Document{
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
	if len(report.Errors) != len(wantErrors) {
		t.Fatalf("errors = %#v, want %v", report.Errors, wantErrors)
	}
	for index, want := range wantErrors {
		got := report.Errors[index].Path + ":" + report.Errors[index].Code
		if got != want {
			t.Fatalf(testErrorFormat, index, got, want)
		}
	}
	if len(report.Warnings) != 1 || report.Warnings[0].Path != "rules/draft-incomplete.md" ||
		report.Warnings[0].Code != "rule.draft" {
		t.Fatalf("warnings = %#v, want only draft warning", report.Warnings)
	}
}

func TestCheckWarningOnlyReportIsSuccessful(t *testing.T) {
	snapshot := check.Snapshot{
		Manifest:      harness.DefaultManifest(),
		ManifestValid: true,
		Resources:     []check.Resource{validRule("rules/draft.md", guidance.Metadata{Status: guidance.StatusDraft})},
	}
	report := runSnapshot(t, snapshot)
	if report.HasErrors() || len(report.Warnings) != 1 || report.Warnings[0].Code != "rule.draft" {
		t.Fatalf("report = %#v, want successful warning-only report", report)
	}
}
