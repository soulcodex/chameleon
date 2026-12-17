package agent_test

import (
	"context"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	appagent "github.com/soulcodex/chameleon/internal/application/agent"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testSchemaHint    = "# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json"
	testAliasCode     = "agent.membership_alias"
	testEntryA        = "a.md"
	testEntryB        = "b.md"
	testAgentManifest = testSchemaHint + "\n" +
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
	testManifestPrefix = "api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n"
	testManifestTail   = "mcp:\n  servers: []\n"
)

func TestAgentMembershipEditorPreservesManifestContextAndNoOp(t *testing.T) {
	validator := testValidator(t)
	editor := manifestadapter.NewMembershipEditor(validator)
	added, err := editor.EditMembership([]byte(testAgentManifest), source.CategoryAgents, source.MembershipEdit{
		Add: []harness.RelativePath{"team/new.md"},
	})
	if err != nil || !added.Changed || len(added.Findings) != 0 {
		t.Fatalf("add edit = %#v err=%v", added, err)
	}
	updated := string(added.Data)
	for _, want := range []string{
		testSchemaHint, "# top comment survives", "rule entry comment survives",
		"folder: 'guidance'", "folder: 'roles'", "&shared_server", "*shared_server",
		"router: {mode: file}",
	} {
		if !strings.Contains(updated, want) {
			t.Fatalf("edited manifest missing %q:\n%s", want, updated)
		}
	}
	manifest, findings := validateManifest(t, validator, updated)
	if len(findings) != 0 {
		t.Fatalf("edited manifest findings = %#v", findings)
	}
	if got := entryStrings(manifest.Locations.Rules.Entries); !reflect.DeepEqual(got, []string{"keep.md"}) {
		t.Fatalf("rules entries changed: %#v", got)
	}
	if got := entryStrings(manifest.Locations.Agents.Entries); !reflect.DeepEqual(got, []string{"team/new.md"}) {
		t.Fatalf("agent entries = %#v", got)
	}
	if manifest.Locations.Rules.Folder != "guidance" || manifest.Locations.Agents.Folder != testRolesFolder {
		t.Fatalf("preserved folders changed: %#v", manifest.Locations)
	}
	noOp, err := editor.EditMembership(added.Data, source.CategoryAgents, source.MembershipEdit{})
	if err != nil || noOp.Changed || noOp.Data != nil || len(noOp.Findings) != 0 {
		t.Fatalf("no-op edit = %#v err=%v", noOp, err)
	}
}

func TestAgentMembershipEditorRefusesAffectedAliases(t *testing.T) {
	sharedSequence := testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries: &shared\n      - path: " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries: *shared\n" + testManifestTail
	aliasedEntries := testManifestPrefix +
		"  agents:\n    folder: agents\n    entries: &shared\n      - path: " + testEntryA + "\n" +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries: *shared\n" + testManifestTail
	sharedLocation := testManifestPrefix +
		"  rules: &shared_location\n    folder: " + testRulesFolder + "\n    entries: []\n" +
		"  agents: *shared_location\n" + testManifestTail
	referencedAnchor := testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries:\n" +
		"      - &shared_entry\n        path: " + testEntryA + "\n" +
		"  agents:\n    folder: agents\n    entries:\n      - *shared_entry\n" + testManifestTail
	cases := []struct {
		name     string
		manifest string
		edit     source.MembershipEdit
	}{
		{name: "shared entries sequence add", manifest: sharedSequence, edit: source.MembershipEdit{Add: []harness.RelativePath{testEntryB}}},
		{name: "aliased entries value", manifest: aliasedEntries, edit: source.MembershipEdit{Add: []harness.RelativePath{testEntryB}}},
		{name: "shared navigation mapping", manifest: sharedLocation, edit: source.MembershipEdit{Add: []harness.RelativePath{testEntryA}}},
		{name: "referenced entry anchor removal", manifest: referencedAnchor, edit: source.MembershipEdit{Remove: []harness.RelativePath{testEntryA}}},
	}
	editor := manifestadapter.NewMembershipEditor(testValidator(t))
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			result, err := editor.EditMembership([]byte(testCase.manifest), source.CategoryAgents, testCase.edit)
			if err != nil {
				t.Fatalf("EditMembership() error = %v", err)
			}
			if result.Changed || result.Data != nil {
				t.Fatalf("alias refusal returned edit: %#v", result)
			}
			if len(result.Findings) != 1 || result.Findings[0].Code != testAliasCode {
				t.Fatalf("findings = %#v, want one agent alias refusal", result.Findings)
			}
		})
	}
}

func TestAgentAddRefusesAffectedAliasMembershipBeforeSourceWrite(t *testing.T) {
	const aliasedManifest = testManifestPrefix +
		"  rules:\n    folder: " + testRulesFolder + "\n    entries: &shared []\n" +
		"  agents:\n    folder: " + testRolesFolder + "\n    entries: *shared\n" + testManifestTail
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	initTestHarness(t, base, root)
	writeTestFile(t, root, testManifest, aliasedManifest)
	before := treeSnapshot(t, root)
	service := testAgentService(t, base)
	report, err := service.Add(context.Background(), appagent.AddRequest{
		Selection: check.RootSelection{Explicit: true, Path: root},
		ID:        testRoleID,
	})
	if err != nil || !report.HasConflicts() || !hasConflictCode(report.Conflicts, testAliasCode) {
		t.Fatalf(testAddReport, report, err)
	}
	if after := treeSnapshot(t, root); !reflect.DeepEqual(before, after) {
		t.Fatal("alias membership refusal changed tree or created source")
	}
}
