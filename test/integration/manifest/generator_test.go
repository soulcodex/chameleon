package manifest_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testCommitRef = "0123456789abcdef0123456789abcdef01234567"
	testTagRef    = "v0.1.0"
	schemaHeader  = "# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/"
)

func TestFreshManifestHasPinnedHeaderAndValidatedModes(t *testing.T) {
	validator := testValidator(t)
	for _, ref := range []string{testCommitRef, testTagRef} {
		generator := manifest.NewGenerator(ref, validator)
		for _, mode := range []harness.RouterMode{harness.RouterFile, harness.RouterInline} {
			data, err := generator.FreshManifest(mode)
			require.NoError(t, err, "FreshManifest(%q, %q)", ref, mode)
			wantHeader := schemaHeader + ref + "/schemas/chameleon.schema.json"
			require.True(t, strings.HasPrefix(string(data), wantHeader+"\n"),
				"manifest header = %q, want prefix %q", strings.SplitN(string(data), "\n", 2)[0], wantHeader)
			node, parseFindings := yaml.Parse(data, harness.ManifestFileName)
			require.Empty(t, parseFindings)
			projection, projectionFindings := yaml.ProjectJSON(node, harness.ManifestFileName)
			require.Empty(t, projectionFindings)
			parsed, findings, err := manifest.Parse(projection, harness.ManifestFileName, validator)
			require.NoError(t, err)
			assert.Empty(t, findings)
			assert.Equal(t, mode, parsed.Router)
			assert.Equal(t, harness.DefaultMarkdownMaxLines, parsed.Markdown.Limit.Value)
			assert.Equal(t, harness.DefaultStateFolder, parsed.Locations.State)
			require.NotNil(t, parsed.Locations.Skills.DefaultProfile)
			assert.Equal(t, harness.PortableID("default"), *parsed.Locations.Skills.DefaultProfile)
			assert.Contains(t, string(data), "mcp:\n  servers: []\n")
			assert.Empty(t, parsed.MCP.Servers)
		}
	}
}

func TestFreshManifestRejectsUnconfiguredOrInvalidSchemaSource(t *testing.T) {
	validator := testValidator(t)
	for _, ref := range []string{"", "main", "latest", "0123456", strings.ToUpper(testCommitRef), "https://example.invalid/schema.json"} {
		generator := manifest.NewGenerator(ref, validator)
		_, err := generator.FreshManifest(harness.RouterFile)
		assert.True(t, errors.Is(err, manifest.ErrSchemaIdentity), "FreshManifest(%q) error = %v, want schema identity refusal", ref, err)
	}
}

func TestFreshLockSerializesCanonicalEmptyLockBytes(t *testing.T) {
	generator := manifest.NewGenerator(testCommitRef, testValidator(t))
	data, err := generator.FreshLock()
	require.NoError(t, err)
	assert.Equal(t, "{\"schema_version\":1,\"entries\":[]}\n", string(data))
}
