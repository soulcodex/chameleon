package manifest_test

import (
	"sort"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testManifestName       = "chameleon.yaml"
	testRulesFolder        = "rules"
	testEntryA             = "a.md"
	testEntryB             = "b.md"
	testManifestPrefix     = "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n"
	testManifestTail       = "mcp:\n  servers: []\n"
	testCategoryRulesName  = "rules"
	testCategoryAgentsName = "agents"
	testSharedMCPAnchor    = "&shared_server"
	testSharedMCPAlias     = "*shared_server"
	testTeamAgentEntry     = "team/new.md"
)

func testValidator(t *testing.T) *schema.Validator {
	t.Helper()
	validator, err := schema.NewValidator()
	require.NoError(t, err)
	return validator
}

func validateManifest(t *testing.T, validator *schema.Validator, data string) (harness.Manifest, []diagnostic.Diagnostic) {
	t.Helper()
	node, parseFindings := yaml.Parse([]byte(data), testManifestName)
	require.Empty(t, parseFindings)
	projection, projectionFindings := yaml.ProjectJSON(node, testManifestName)
	require.Empty(t, projectionFindings)
	parsed, findings, err := manifest.Parse(projection, testManifestName, validator)
	require.NoError(t, err)
	return parsed, findings
}

func entryStrings(entries []harness.RelativePath) []string {
	result := make([]string, 0, len(entries))
	for _, entry := range entries {
		result = append(result, string(entry))
	}
	sort.Strings(result)
	return result
}
