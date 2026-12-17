package filesystem_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const minimalManifest = "api_version: chameleon.soulcodex.link/v1alpha\n"

func TestPresenceAndStructureOfSkillsLock(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, minimalManifest)
	writeHarnessFile(t, root, testAgentsFile, "# Instructions\n")

	report := runReport(t, root, explicitRoot(root))
	require.True(t, report.HasErrors(), "missing lock must be an offline finding: %#v", report)
	require.Len(t, report.Errors, 1)
	assert.Equal(t, "lock.missing", report.Errors[0].Code)
	assert.Equal(t, testLockFile, report.Errors[0].Path)

	writeHarnessFile(t, root, testLockFile, `{"schema_version":1,"entries":[]}`)
	report = runReport(t, root, explicitRoot(root))
	assert.False(t, report.HasErrors(), "valid empty lock errors = %#v", report.Errors)

	cases := []struct {
		name     string
		content  string
		wantCode string
	}{
		{name: "invalid json", content: `{"schema_version":`, wantCode: "lock.invalid_json"},
		{name: "duplicate object key", content: `{"schema_version":1,"schema_version":1,"entries":[]}`, wantCode: "lock.duplicate_key"},
		{
			name:     "schema invalidity with sensitive extra value",
			content:  `{"schema_version":1,"entries":[],"extra":"LOCK_SECRET_MARKER"}`,
			wantCode: "lock.schema_invalid",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			writeHarnessFile(t, root, testLockFile, testCase.content)
			report := runReport(t, root, explicitRoot(root))
			require.NotEmpty(t, report.Errors)
			assert.Equal(t, testCase.wantCode, report.Errors[0].Code)
			assert.Equal(t, testLockFile, report.Errors[0].Path)
			for _, finding := range report.Errors {
				assert.NotContains(t, finding.Message, "LOCK_SECRET_MARKER")
				assert.NotContains(t, finding.Fix, "LOCK_SECRET_MARKER")
			}
		})
	}
}

func TestMissingDeclaredRuleStillFailsUnderDisabledMarkdownPolicy(t *testing.T) {
	root := t.TempDir()
	writeEmptyLock(t, root)
	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
markdown:
  max_lines: null
  overrides:
    rules/ok.md: 300
locations:
  rules:
    entries:
      - path: missing.md
`)
	report := runReport(t, root, explicitRoot(root))
	require.Len(t, report.Errors, 1)
	assert.Equal(t, testCodeMissing, report.Errors[0].Code)
	assert.Equal(t, "rules/missing.md", report.Errors[0].Path)
}
