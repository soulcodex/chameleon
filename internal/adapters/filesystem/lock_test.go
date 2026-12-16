package filesystem_test

import (
	"strings"
	"testing"
)

const minimalManifest = "api_version: chameleon.soulcodex.link/v1alpha\n"

func TestPresenceAndStructureOfSkillsLock(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, minimalManifest)
	writeHarnessFile(t, root, testAgentsFile, "# Instructions\n")

	report := runReport(t, root, explicitRoot(root))
	if report.HasErrors() || len(report.Warnings) != 0 {
		t.Fatalf("missing lock should not fail Slice03 check: %#v", report)
	}

	writeHarnessFile(t, root, testLockFile, `{"schema_version":1,"entries":[]}`)
	report = runReport(t, root, explicitRoot(root))
	if report.HasErrors() {
		t.Fatalf("valid empty lock errors = %#v", report.Errors)
	}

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
			if len(report.Errors) == 0 || report.Errors[0].Code != testCase.wantCode ||
				report.Errors[0].Path != testLockFile {
				t.Fatalf("errors = %#v, want %s on lock path", report.Errors, testCase.wantCode)
			}
			for _, finding := range report.Errors {
				if strings.Contains(finding.Message, "LOCK_SECRET_MARKER") || strings.Contains(finding.Fix, "LOCK_SECRET_MARKER") {
					t.Fatalf("lock diagnostic leaked value: %#v", finding)
				}
			}
		})
	}
}

func TestMissingDeclaredRuleStillFailsUnderDisabledMarkdownPolicy(t *testing.T) {
	root := t.TempDir()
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
	if len(report.Errors) != 1 || report.Errors[0].Code != testCodeMissing ||
		report.Errors[0].Path != "rules/missing.md" {
		t.Fatalf("errors = %#v, want missing rule under null", report.Errors)
	}
}
