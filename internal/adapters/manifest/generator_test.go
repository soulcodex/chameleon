package manifest_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testCommitRef = "0123456789abcdef0123456789abcdef01234567"
	testTagRef    = "v0.1.0"
	schemaHeader  = "# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/"
)

func newValidator(t *testing.T) *schema.Validator {
	t.Helper()
	validator, err := schema.NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
	return validator
}

func TestFreshManifestHasPinnedHeaderAndValidatedModes(t *testing.T) {
	validator := newValidator(t)
	for _, ref := range []string{testCommitRef, testTagRef} {
		generator := manifest.NewGenerator(ref, validator)
		for _, mode := range []harness.RouterMode{harness.RouterFile, harness.RouterInline} {
			data, err := generator.FreshManifest(mode)
			if err != nil {
				t.Fatalf("FreshManifest(%q, %q) error = %v", ref, mode, err)
			}
			wantHeader := schemaHeader + ref + "/schemas/chameleon.schema.json"
			if !strings.HasPrefix(string(data), wantHeader+"\n") {
				t.Fatalf("manifest header = %q, want prefix %q", strings.SplitN(string(data), "\n", 2)[0], wantHeader)
			}
			node, parseFindings := yaml.Parse(data, harness.ManifestFileName)
			if len(parseFindings) > 0 {
				t.Fatalf("generated manifest parse findings = %#v", parseFindings)
			}
			projection, projectionFindings := yaml.ProjectJSON(node, harness.ManifestFileName)
			if len(projectionFindings) > 0 {
				t.Fatalf("generated manifest projection findings = %#v", projectionFindings)
			}
			parsed, findings, err := manifest.Parse(projection, harness.ManifestFileName, validator)
			if err != nil || len(findings) > 0 {
				t.Fatalf("generated manifest findings = %#v err = %v", findings, err)
			}
			if parsed.Router != mode || parsed.Markdown.Limit.Value != harness.DefaultMarkdownMaxLines ||
				parsed.Locations.State != harness.DefaultStateFolder || parsed.Locations.Skills.DefaultProfile == nil ||
				string(*parsed.Locations.Skills.DefaultProfile) != "default" {
				t.Fatalf("parsed generated manifest = %#v", parsed)
			}
			if !strings.Contains(string(data), "mcp:\n  servers: []\n") || len(parsed.MCP.Servers) != 0 {
				t.Fatalf("generated manifest did not keep empty ordered MCP shape:\n%s", data)
			}
		}
	}
}

func TestFreshManifestRejectsUnconfiguredOrInvalidSchemaSource(t *testing.T) {
	validator := newValidator(t)
	for _, ref := range []string{"", "main", "latest", "0123456", strings.ToUpper(testCommitRef), "https://example.invalid/schema.json"} {
		generator := manifest.NewGenerator(ref, validator)
		if _, err := generator.FreshManifest(harness.RouterFile); !errors.Is(err, manifest.ErrSchemaIdentity) {
			t.Fatalf("FreshManifest(%q) error = %v, want schema identity refusal", ref, err)
		}
	}
}

func TestFreshLockMatchesEmbeddedLockSchema(t *testing.T) {
	generator := manifest.NewGenerator(testCommitRef, newValidator(t))
	data, err := generator.FreshLock()
	if err != nil {
		t.Fatalf("FreshLock() error = %v", err)
	}
	if string(data) != "{\"schema_version\":1,\"entries\":[]}\n" {
		t.Fatalf("FreshLock() = %q", data)
	}
}
