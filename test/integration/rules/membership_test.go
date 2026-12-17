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
	testSchemaHint        = "# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json"
	testTopComment        = "# top comment survives"
	testEntryComment      = "# entry comment survives"
	testKeepEntry         = "keep.md"
	testNestedEntry       = "ddd/go.md"
	testPreservedManifest = testSchemaHint + "\n" +
		testTopComment + "\n" +
		"api_version: \"chameleon.soulcodex.link/v1alpha\"\n" +
		"markdown:\n  max_lines: 300\n" +
		"router: {mode: file}\n" +
		"locations:\n" +
		"  rules:\n    folder: 'guidance'\n    entries:\n" +
		"      - path: " + testKeepEntry + " " + testEntryComment + "\n" +
		"  agents:\n    folder: 'roles'\n    entries: []\n" +
		"  skills:\n    folder: skills\n    default_profile: default\n" +
		"    scopes:\n      shared: {path: shared}\n    profiles:\n      default: {scopes: [shared]}\n    entries: []\n" +
		"  adapters:\n    folder: adapters\n    entries: []\n" +
		"  state:\n    folder: .chameleon\n" +
		"mcp:\n  servers:\n" +
		"    - id: one\n      transport: stdio\n      command: &shared_server [example-mcp]\n" +
		"    - id: two\n      transport: stdio\n      command: *shared_server\n"
)

func TestMembershipEditorPreservesManifestContextAndAliases(t *testing.T) {
	validator := testValidator(t)
	editor := manifestadapter.NewMembershipEditor(validator)
	added, err := editor.EditMembership([]byte(testPreservedManifest), source.CategoryRules, source.MembershipEdit{
		Add: []harness.RelativePath{harness.RelativePath(testNestedEntry)},
	})
	if err != nil || !added.Changed || len(added.Findings) != 0 {
		t.Fatalf("add edit = %#v err=%v", added, err)
	}
	updated := string(added.Data)
	for _, want := range []string{
		testSchemaHint, testTopComment, testEntryComment, "folder: 'guidance'",
		"&shared_server", "*shared_server", "router: {mode: file}",
	} {
		if !strings.Contains(updated, want) {
			t.Fatalf("edited manifest missing %q:\n%s", want, updated)
		}
	}
	manifest, findings := validateManifest(t, validator, updated)
	if len(findings) != 0 {
		t.Fatalf("edited manifest findings = %#v", findings)
	}
	if entries := entryStrings(manifest.Locations.Rules.Entries); !reflect.DeepEqual(entries, []string{testNestedEntry, testKeepEntry}) {
		t.Fatalf("edited entries = %#v", entries)
	}
	if manifest.Locations.Rules.Folder != testGuidance || manifest.Locations.Agents.Folder != "roles" ||
		manifest.Markdown.Limit.Value != harness.DefaultMarkdownMaxLines {
		t.Fatalf("preserved manifest semantics changed: %#v", manifest)
	}

	removed, err := editor.EditMembership(added.Data, source.CategoryRules, source.MembershipEdit{
		Remove: []harness.RelativePath{harness.RelativePath(testKeepEntry), harness.RelativePath(testNestedEntry)},
	})
	if err != nil || !removed.Changed || len(removed.Findings) != 0 {
		t.Fatalf("remove edit = %#v err=%v", removed, err)
	}
	emptyText := string(removed.Data)
	for _, want := range []string{testSchemaHint, testTopComment, "entries: []\n", "&shared_server", "*shared_server"} {
		if !strings.Contains(emptyText, want) {
			t.Fatalf("empty membership manifest missing %q:\n%s", want, emptyText)
		}
	}
	emptyManifest, emptyFindings := validateManifest(t, validator, emptyText)
	if len(emptyFindings) != 0 || len(emptyManifest.Locations.Rules.Entries) != 0 {
		t.Fatalf("empty membership manifest = %#v findings=%#v", emptyManifest, emptyFindings)
	}
}

func TestMembershipEditorPreservesAbsentSchemaHintAndNoOp(t *testing.T) {
	editor := manifestadapter.NewMembershipEditor(testValidator(t))
	original := strings.TrimPrefix(testPreservedManifest, testSchemaHint+"\n")
	noOp, err := editor.EditMembership([]byte(original), source.CategoryRules, source.MembershipEdit{})
	if err != nil || noOp.Changed || noOp.Data != nil || len(noOp.Findings) != 0 {
		t.Fatalf("no-op edit = %#v err=%v", noOp, err)
	}
	added, err := editor.EditMembership([]byte(original), source.CategoryRules, source.MembershipEdit{
		Add: []harness.RelativePath{harness.RelativePath(testNestedEntry)},
	})
	if err != nil || !added.Changed || len(added.Findings) != 0 {
		t.Fatalf("add without hint = %#v err=%v", added, err)
	}
	updated := string(added.Data)
	if strings.Contains(updated, "yaml-language-server") || !strings.HasPrefix(updated, testTopComment+"\n") {
		t.Fatalf("schema hint presence changed:\n%s", updated)
	}
}
