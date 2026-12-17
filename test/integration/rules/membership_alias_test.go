package rules_test

import (
	"reflect"
	"strings"
	"testing"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testAliasCode      = "rule.membership_alias"
	testEntryA         = "a.md"
	testEntryB         = "b.md"
	testManifestHeader = "api_version: chameleon.soulcodex.link/v1alpha\n" +
		"locations:\n"
	testManifestTail = "mcp:\n  servers: []\n"
)

func TestMembershipEditorRefusesAffectedAliasesAndReferencedAnchors(t *testing.T) {
	sharedSequence := testManifestHeader +
		"  rules:\n    folder: " + testRules + "\n    entries: &shared\n      - path: " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries: *shared\n" + testManifestTail
	aliasedEntries := testManifestHeader +
		"  agents:\n    folder: agents\n    entries: &shared\n      - path: " + testEntryA + "\n" +
		"  rules:\n    folder: " + testRules + "\n    entries: *shared\n" + testManifestTail
	sharedRulesLocation := testManifestHeader +
		"  rules: &shared_location\n    folder: " + testRules + "\n    entries: []\n" +
		"  agents: *shared_location\n" + testManifestTail
	sharedEntry := testManifestHeader +
		"  rules:\n    folder: " + testRules + "\n    entries:\n" +
		"      - &shared_entry\n        path: " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries:\n      - *shared_entry\n" + testManifestTail
	selectedAlias := testManifestHeader +
		"  agents:\n    folder: agents\n    entries:\n" +
		"      - &shared_entry\n        path: " + testEntryA + "\n" +
		"  rules:\n    folder: " + testRules + "\n    entries:\n      - *shared_entry\n" + testManifestTail
	sharedPathAnchor := testManifestHeader +
		"  rules:\n    folder: " + testRules + "\n    entries:\n" +
		"      - path: &shared_path " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries:\n      - path: *shared_path\n" + testManifestTail
	testCases := []struct {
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
	editor := manifestadapter.NewMembershipEditor(testValidator(t))
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			result, err := editor.EditMembership([]byte(testCase.manifest), source.CategoryRules, testCase.edit)
			if err != nil {
				t.Fatalf("EditRulesMembership() error = %v", err)
			}
			if result.Changed || result.Data != nil {
				t.Fatalf("alias refusal returned edit: %#v", result)
			}
			if len(result.Findings) != 1 || result.Findings[0].Code != testAliasCode {
				t.Fatalf("findings = %#v, want one alias refusal", result.Findings)
			}
		})
	}
}

func TestMembershipEditorAllowsUnrelatedLocalAliasRemoval(t *testing.T) {
	manifest := testManifestHeader +
		"  rules:\n    folder: " + testRules + "\n    entries:\n" +
		"      - &shared_entry\n        path: " + testEntryA + "\n" +
		"      - path: " + testEntryB + "\n" +
		"  agents:\n    folder: agents\n    entries:\n      - *shared_entry\n" + testManifestTail
	validator := testValidator(t)
	editor := manifestadapter.NewMembershipEditor(validator)
	result, err := editor.EditMembership([]byte(manifest), source.CategoryRules, source.MembershipEdit{
		Remove: []harness.RelativePath{testEntryB},
	})
	if err != nil || !result.Changed || len(result.Findings) != 0 {
		t.Fatalf("unrelated alias removal = %#v err=%v", result, err)
	}
	updated := string(result.Data)
	if !strings.Contains(updated, "&shared_entry") || !strings.Contains(updated, "*shared_entry") {
		t.Fatalf("unrelated alias was detached:\n%s", updated)
	}
	parsed, findings := validateManifest(t, validator, updated)
	if len(findings) != 0 {
		t.Fatalf("updated manifest findings = %#v", findings)
	}
	if entries := entryStrings(parsed.Locations.Rules.Entries); !reflect.DeepEqual(entries, []string{testEntryA}) {
		t.Fatalf("rules entries = %#v", entries)
	}
	if entries := entryStrings(parsed.Locations.Agents.Entries); !reflect.DeepEqual(entries, []string{testEntryA}) {
		t.Fatalf("agents entries = %#v", entries)
	}
}
