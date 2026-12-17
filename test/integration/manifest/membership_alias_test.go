package manifest_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestMembershipEditorRefusesAffectedAliasesAndReferencedAnchors(t *testing.T) {
	sharedSequence := testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries: &shared\n      - path: " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries: *shared\n" + testManifestTail
	aliasedEntries := testManifestPrefix +
		"  agents:\n    folder: agents\n    entries: &shared\n      - path: " + testEntryA + "\n" +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries: *shared\n" + testManifestTail
	sharedRulesLocation := testManifestPrefix +
		"  rules: &shared_location\n    folder: " + testRulesFolder + "\n    entries: []\n" +
		"  agents: *shared_location\n" + testManifestTail
	sharedEntry := testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries:\n" +
		"      - &shared_entry\n        path: " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries:\n      - *shared_entry\n" + testManifestTail
	selectedAlias := testManifestPrefix +
		"  agents:\n    folder: agents\n    entries:\n" +
		"      - &shared_entry\n        path: " + testEntryA + "\n" +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries:\n      - *shared_entry\n" + testManifestTail
	sharedPathAnchor := testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries:\n" +
		"      - path: &shared_path " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries:\n      - path: *shared_path\n" + testManifestTail
	cases := []struct {
		name     string
		manifest string
		edit     source.MembershipEdit
	}{
		{name: "shared entries sequence add", manifest: sharedSequence, edit: source.MembershipEdit{Add: []harness.RelativePath{testEntryB}}},
		{name: "shared entries sequence remove", manifest: sharedSequence, edit: source.MembershipEdit{Remove: []harness.RelativePath{testEntryA}}},
		{name: "aliased entries value", manifest: aliasedEntries, edit: source.MembershipEdit{Add: []harness.RelativePath{testEntryB}}},
		{name: "shared navigation mapping", manifest: sharedRulesLocation, edit: source.MembershipEdit{Add: []harness.RelativePath{testEntryA}}},
		{name: "referenced entry anchor removed", manifest: sharedEntry, edit: source.MembershipEdit{Remove: []harness.RelativePath{testEntryA}}},
		{name: "aliased selected item removed", manifest: selectedAlias, edit: source.MembershipEdit{Remove: []harness.RelativePath{testEntryA}}},
		{name: "referenced path anchor removed", manifest: sharedPathAnchor, edit: source.MembershipEdit{Remove: []harness.RelativePath{testEntryA}}},
	}
	categories := []struct {
		name      string
		category  source.Category
		aliasCode string
	}{
		{name: testCategoryRulesName, category: source.CategoryRules, aliasCode: "rule.membership_alias"},
		{name: testCategoryAgentsName, category: source.CategoryAgents, aliasCode: "agent.membership_alias"},
	}
	for _, category := range categories {
		t.Run(category.name, func(t *testing.T) {
			editor := manifest.NewMembershipEditor(testValidator(t))
			for _, testCase := range cases {
				t.Run(testCase.name, func(t *testing.T) {
					result, err := editor.EditMembership([]byte(testCase.manifest), category.category, testCase.edit)
					require.NoError(t, err)
					assert.False(t, result.Changed)
					assert.Nil(t, result.Data)
					require.Len(t, result.Findings, 1)
					assert.Equal(t, category.aliasCode, result.Findings[0].Code)
				})
			}
		})
	}
}

func TestMembershipEditorAllowsUnrelatedLocalAliasRemoval(t *testing.T) {
	manifestText := testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries:\n" +
		"      - &shared_entry\n        path: " + testEntryA + "\n" +
		"      - path: " + testEntryB + "\n" +
		"  agents:\n    folder: agents\n    entries:\n      - *shared_entry\n" + testManifestTail
	validator := testValidator(t)
	editor := manifest.NewMembershipEditor(validator)
	result, err := editor.EditMembership([]byte(manifestText), source.CategoryRules, source.MembershipEdit{
		Remove: []harness.RelativePath{testEntryB},
	})
	require.NoError(t, err)
	require.True(t, result.Changed)
	assert.Empty(t, result.Findings)
	updated := string(result.Data)
	assert.Contains(t, updated, "&shared_entry")
	assert.Contains(t, updated, "*shared_entry")
	parsed, findings := validateManifest(t, validator, updated)
	assert.Empty(t, findings)
	assert.Equal(t, []string{testEntryA}, entryStrings(parsed.Locations.Rules.Entries))
	assert.Equal(t, []string{testEntryA}, entryStrings(parsed.Locations.Agents.Entries))
}
