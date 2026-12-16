package filesystem_test

import (
	"os"
	"path/filepath"
	"testing"
)

func TestManifestCoreScalarTypesAreNotCoerced(t *testing.T) {
	testCases := []struct {
		name     string
		value    string
		wantCode string
	}{
		{name: "quoted number stays string", value: `"300"`, wantCode: testCodeSchema},
		{name: "boolean stays boolean", value: "true", wantCode: testCodeSchema},
		{name: "float is not integer", value: "300.0", wantCode: "manifest.invalid_value"},
		{name: "non json infinity", value: ".inf", wantCode: "yaml.non_json_value"},
		{name: "zero minimum", value: "0", wantCode: testCodeSchema},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			manifest := "api_version: chameleon.soulcodex.link/v1alpha\nmarkdown:\n  max_lines: " + testCase.value + "\n"
			writeHarnessFile(t, root, testManifestFile, manifest)
			report := runReport(t, root, explicitRoot(root))
			if len(report.Errors) == 0 || report.Errors[0].Code != testCase.wantCode ||
				report.Errors[0].Path != testManifestFile {
				t.Fatalf("errors = %#v, want %s on manifest", report.Errors, testCase.wantCode)
			}
		})
	}
}

func TestMalformedManifestIsFindingAndDuplicateRulePathsFail(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, "api_version: [\n")
	report := runReport(t, root, explicitRoot(root))
	if len(report.Errors) != 1 || report.Errors[0].Code != "yaml.syntax_invalid" {
		t.Fatalf("malformed manifest errors = %#v", report.Errors)
	}

	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    entries:
      - path: a.md
      - path: a.md
`)
	writeHarnessFile(t, root, testRulesA, "---\ntype: Guidance\nstatus: stable\n---\nbody\n")
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	if len(snapshot.Findings) == 0 || snapshot.Findings[0].Code != "location.duplicate_entry" {
		t.Fatalf("duplicate rule path findings = %#v", snapshot.Findings)
	}
	if len(snapshot.Resources) != 0 {
		t.Fatalf("duplicate manifest entries should not be loaded: %#v", snapshot.Resources)
	}
}

func TestMarkdownOverridesValidateWhileDisabled(t *testing.T) {
	testCases := []struct {
		name     string
		override string
	}{
		{name: "non positive value", override: "    rules/a.md: 0\n"},
		{name: "non integer value", override: "    rules/a.md: \"10\"\n"},
		{name: "escaping path key", override: "    ../outside.md: 10\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			manifest := "api_version: chameleon.soulcodex.link/v1alpha\nmarkdown:\n  max_lines: null\n  overrides:\n" + testCase.override
			writeHarnessFile(t, root, testManifestFile, manifest)
			report := runReport(t, root, explicitRoot(root))
			if len(report.Errors) == 0 || report.Errors[0].Code != testCodeSchema ||
				report.Errors[0].Path != testManifestFile {
				t.Fatalf("errors = %#v, want schema refusal while ceilings disabled", report.Errors)
			}
		})
	}
}

func TestStateFolderSymlinkIsRejected(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, minimalManifest)
	if err := os.MkdirAll(filepath.Join(root, "real-state"), 0o755); err != nil {
		t.Fatalf("mkdir real state: %v", err)
	}
	if err := os.Symlink("real-state", filepath.Join(root, ".chameleon")); err != nil {
		t.Fatalf("create state symlink: %v", err)
	}
	report := runReport(t, root, explicitRoot(root))
	if len(report.Errors) != 1 || report.Errors[0].Code != testCodeSymlink ||
		report.Errors[0].Path != ".chameleon" {
		t.Fatalf("state symlink errors = %#v", report.Errors)
	}
}
