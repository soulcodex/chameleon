package filesystem_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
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
			require.NotEmpty(t, report.Errors)
			assert.Equal(t, testCase.wantCode, report.Errors[0].Code)
			assert.Equal(t, testManifestFile, report.Errors[0].Path)
		})
	}
}

func TestMalformedManifestIsFindingAndDuplicateRulePathsFail(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, "api_version: [\n")
	report := runReport(t, root, explicitRoot(root))
	require.Len(t, report.Errors, 1)
	assert.Equal(t, "yaml.syntax_invalid", report.Errors[0].Code)

	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    entries:
      - path: a.md
      - path: a.md
`)
	writeHarnessFile(t, root, testRulesA, "---\ntype: Guidance\nstatus: stable\n---\nbody\n")
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	require.NotEmpty(t, snapshot.Findings)
	assert.Equal(t, "location.duplicate_entry", snapshot.Findings[0].Code)
	assert.Equal(t, harness.Manifest{}, snapshot.Manifest, "semantic-invalid manifest should not be exposed")
	assert.Empty(t, snapshot.Resources, "duplicate manifest entries should not be loaded")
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
			require.NotEmpty(t, report.Errors)
			assert.Equal(t, testCodeSchema, report.Errors[0].Code)
			assert.Equal(t, testManifestFile, report.Errors[0].Path)
		})
	}
}

func TestStateFolderSymlinkIsRejected(t *testing.T) {
	root := t.TempDir()
	writeEmptyLock(t, root)
	writeHarnessFile(t, root, testManifestFile, minimalManifest)
	require.NoError(t, os.MkdirAll(filepath.Join(root, "real-state"), 0o755))
	require.NoError(t, os.Symlink("real-state", filepath.Join(root, ".chameleon")))
	report := runReport(t, root, explicitRoot(root))
	require.Len(t, report.Errors, 1)
	assert.Equal(t, testCodeSymlink, report.Errors[0].Code)
	assert.Equal(t, ".chameleon", report.Errors[0].Path)
}
