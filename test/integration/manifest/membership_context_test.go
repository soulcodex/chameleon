package manifest_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testSchemaHint = "# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json"
	testTopComment = "# top comment survives"
	testEntryNote  = "# entry comment survives"
	testKeepEntry  = "keep.md"
	testNestedRule = "ddd/go.md"
)

func TestMembershipEditorPreservesManifestContextAndNoOp(t *testing.T) {
	t.Run(testCategoryRulesName, func(t *testing.T) {
		preserved := testSchemaHint + "\n" +
			testTopComment + "\n" +
			"api_version: \"chameleon.soulcodex.link/v1alpha\"\n" +
			"markdown:\n  max_lines: 300\n" +
			"router: {mode: file}\n" +
			"locations:\n" +
			"  rules:\n    folder: 'guidance'\n    entries:\n" +
			"      - path: " + testKeepEntry + " " + testEntryNote + "\n" +
			"  agents:\n    folder: 'roles'\n    entries: []\n" +
			"  skills:\n    folder: skills\n    default_profile: default\n" +
			"    scopes:\n      shared: {path: shared}\n    profiles:\n      default: {scopes: [shared]}\n    entries: []\n" +
			"  adapters:\n    folder: adapters\n    entries: []\n" +
			"  state:\n    folder: .chameleon\n" +
			"mcp:\n  servers:\n" +
			"    - id: one\n      transport: stdio\n      command: &shared_server [example-mcp]\n" +
			"    - id: two\n      transport: stdio\n      command: *shared_server\n"
		validator := testValidator(t)
		editor := manifest.NewMembershipEditor(validator)
		added, err := editor.EditMembership([]byte(preserved), source.CategoryRules, source.MembershipEdit{
			Add: []harness.RelativePath{testNestedRule},
		})
		require.NoError(t, err)
		require.True(t, added.Changed)
		assert.Empty(t, added.Findings)
		updated := string(added.Data)
		for _, want := range []string{
			testSchemaHint, testTopComment, testEntryNote, "folder: 'guidance'",
			testSharedMCPAnchor, testSharedMCPAlias, "router: {mode: file}",
		} {
			assert.Contains(t, updated, want)
		}
		parsed, findings := validateManifest(t, validator, updated)
		assert.Empty(t, findings)
		assert.Equal(t, []string{testNestedRule, testKeepEntry}, entryStrings(parsed.Locations.Rules.Entries))
		assert.Equal(t, "guidance", string(parsed.Locations.Rules.Folder))
		assert.Equal(t, "roles", string(parsed.Locations.Agents.Folder))
		assert.Equal(t, harness.DefaultMarkdownMaxLines, parsed.Markdown.Limit.Value)

		removed, err := editor.EditMembership(added.Data, source.CategoryRules, source.MembershipEdit{
			Remove: []harness.RelativePath{testKeepEntry, testNestedRule},
		})
		require.NoError(t, err)
		require.True(t, removed.Changed)
		assert.Empty(t, removed.Findings)
		emptyText := string(removed.Data)
		for _, want := range []string{testSchemaHint, testTopComment, "entries: []\n", testSharedMCPAnchor, testSharedMCPAlias} {
			assert.Contains(t, emptyText, want)
		}
		emptyManifest, emptyFindings := validateManifest(t, validator, emptyText)
		assert.Empty(t, emptyFindings)
		assert.Empty(t, emptyManifest.Locations.Rules.Entries)
		noOp, err := editor.EditMembership(added.Data, source.CategoryRules, source.MembershipEdit{})
		require.NoError(t, err)
		assert.False(t, noOp.Changed)
		assert.Nil(t, noOp.Data)
		assert.Empty(t, noOp.Findings)
	})

	t.Run(testCategoryAgentsName, func(t *testing.T) {
		agentManifest := testSchemaHint + "\n" +
			"# top comment survives\n" +
			"api_version: \"chameleon.soulcodex.link/v1alpha\"\n" +
			"markdown:\n  max_lines: 300\n" +
			"router: {mode: file}\n" +
			"locations:\n" +
			"  rules:\n    folder: 'guidance'\n    entries:\n" +
			"      - path: keep.md # rule entry comment survives\n" +
			"  agents:\n    folder: 'roles'\n    entries: []\n" +
			"mcp:\n  servers:\n" +
			"    - id: one\n      transport: stdio\n      command: &shared_server [example-mcp]\n" +
			"    - id: two\n      transport: stdio\n      command: *shared_server\n"
		validator := testValidator(t)
		editor := manifest.NewMembershipEditor(validator)
		added, err := editor.EditMembership([]byte(agentManifest), source.CategoryAgents, source.MembershipEdit{
			Add: []harness.RelativePath{testTeamAgentEntry},
		})
		require.NoError(t, err)
		require.True(t, added.Changed)
		assert.Empty(t, added.Findings)
		updated := string(added.Data)
		for _, want := range []string{
			testSchemaHint, "# top comment survives", "rule entry comment survives",
			"folder: 'guidance'", "folder: 'roles'", testSharedMCPAnchor, testSharedMCPAlias,
			"router: {mode: file}",
		} {
			assert.Contains(t, updated, want)
		}
		parsed, findings := validateManifest(t, validator, updated)
		assert.Empty(t, findings)
		assert.Equal(t, []string{testKeepEntry}, entryStrings(parsed.Locations.Rules.Entries))
		assert.Equal(t, []string{testTeamAgentEntry}, entryStrings(parsed.Locations.Agents.Entries))
		assert.Equal(t, "guidance", string(parsed.Locations.Rules.Folder))
		assert.Equal(t, "roles", string(parsed.Locations.Agents.Folder))
		noOp, err := editor.EditMembership(added.Data, source.CategoryAgents, source.MembershipEdit{})
		require.NoError(t, err)
		assert.False(t, noOp.Changed)
		assert.Nil(t, noOp.Data)
		assert.Empty(t, noOp.Findings)
	})
}

func TestMembershipEditorPreservesAbsentSchemaHintAndNoOp(t *testing.T) {
	preserved := testSchemaHint + "\n" +
		testTopComment + "\n" +
		"api_version: \"chameleon.soulcodex.link/v1alpha\"\n" +
		"markdown:\n  max_lines: 300\n" +
		"router: {mode: file}\n" +
		"locations:\n" +
		"  rules:\n    folder: 'guidance'\n    entries: []\n" +
		"  agents:\n    folder: 'roles'\n    entries: []\n" +
		"mcp:\n  servers:\n" +
		"    - id: one\n      transport: stdio\n      command: &shared_server [example-mcp]\n"
	original := strings.TrimPrefix(preserved, testSchemaHint+"\n")
	categories := []struct {
		name     string
		category source.Category
		added    harness.RelativePath
	}{
		{name: "rules", category: source.CategoryRules, added: testNestedRule},
		{name: "agents", category: source.CategoryAgents, added: testTeamAgentEntry},
	}
	for _, testCase := range categories {
		t.Run(testCase.name, func(t *testing.T) {
			editor := manifest.NewMembershipEditor(testValidator(t))
			noOp, err := editor.EditMembership([]byte(original), testCase.category, source.MembershipEdit{})
			require.NoError(t, err)
			assert.False(t, noOp.Changed)
			assert.Nil(t, noOp.Data)
			assert.Empty(t, noOp.Findings)
			added, err := editor.EditMembership([]byte(original), testCase.category, source.MembershipEdit{
				Add: []harness.RelativePath{testCase.added},
			})
			require.NoError(t, err)
			require.True(t, added.Changed)
			assert.Empty(t, added.Findings)
			updated := string(added.Data)
			assert.NotContains(t, updated, "yaml-language-server")
			assert.True(t, strings.HasPrefix(updated, testTopComment+"\n"))
		})
	}
}
