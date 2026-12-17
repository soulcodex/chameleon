package filesystem_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCategoryConfinementReadsContainedLinksAndRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, "outside.md", "---\ntype: Guidance\n---\nOUTSIDE_SECRET_MARKER\n")
	writeHarnessFile(t, root, "real-rules/inside.md", testRuleFront+"CONTAINED_MARKER\n")
	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    folder: real-rules
    entries:
      - path: link.md
      - path: escape.md
`)
	if err := os.Symlink("inside.md", filepath.Join(root, testRealRules, "link.md")); err != nil {
		t.Fatalf("create contained symlink: %v", err)
	}
	if err := os.Symlink("../outside.md", filepath.Join(root, testRealRules, "escape.md")); err != nil {
		t.Fatalf("create escaping symlink: %v", err)
	}

	snapshot := loadSnapshot(t, root, explicitRoot(root))
	if !snapshot.ManifestValid {
		t.Fatalf("manifest should be valid, findings = %#v", snapshot.Findings)
	}
	loaded := make(map[string]string)
	for _, resource := range snapshot.Resources {
		loaded[resource.Path] = string(resource.Raw)
	}
	if !strings.Contains(loaded["real-rules/link.md"], "CONTAINED_MARKER") {
		t.Fatalf("contained relative link was not read: %#v", loaded)
	}
	if _, ok := loaded["real-rules/escape.md"]; ok {
		t.Fatal("escaping link resource was loaded")
	}
	for _, raw := range loaded {
		if strings.Contains(raw, "OUTSIDE_SECRET_MARKER") {
			t.Fatal("outside sibling content leaked into snapshot")
		}
	}
	report := runReport(t, root, explicitRoot(root))
	if len(report.Errors) != 1 || report.Errors[0].Code != "path.escape" ||
		report.Errors[0].Path != "real-rules/escape.md" {
		t.Fatalf("errors = %#v, want one path.escape finding", report.Errors)
	}
	if strings.Contains(report.Errors[0].Message, "OUTSIDE_SECRET_MARKER") {
		t.Fatal("diagnostic leaked outside source value")
	}
}

func TestCategoryRootSymlinkIsRejectedBeforeNarrowingRoot(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, "real-rules/inside.md", testRuleFront+"SYMLINK_ROOT_MARKER\n")
	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    folder: linked-rules
    entries:
      - path: inside.md
`)
	if err := os.Symlink(testRealRules, filepath.Join(root, "linked-rules")); err != nil {
		t.Fatalf("create category root symlink: %v", err)
	}
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	for _, resource := range snapshot.Resources {
		if strings.Contains(string(resource.Raw), "SYMLINK_ROOT_MARKER") {
			t.Fatal("symlinked category root was read")
		}
	}
	report := runReport(t, root, explicitRoot(root))
	if len(report.Errors) != 1 || report.Errors[0].Code != testCodeSymlink || report.Errors[0].Path != "linked-rules" {
		t.Fatalf("errors = %#v, want location.symlink on category folder", report.Errors)
	}
}

func TestSkillScopeRootSymlinkIsRejectedBeforeReadingSource(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, "skill-store/real-scope/bundle/SKILL.md", "# SCOPE_SYMLINK_MARKER\n")
	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skill-store
    scopes:
      team: {path: linked-scope}
    entries:
      - id: local-skill
        scope: team
        source: {type: local, path: bundle}
`)
	if err := os.Symlink("real-scope", filepath.Join(root, "skill-store", "linked-scope")); err != nil {
		t.Fatalf("create scope root symlink: %v", err)
	}
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	for _, resource := range snapshot.Resources {
		if strings.Contains(string(resource.Raw), "SCOPE_SYMLINK_MARKER") {
			t.Fatal("symlinked skill scope root was read")
		}
	}
	report := runReport(t, root, explicitRoot(root))
	if len(report.Errors) != 1 || report.Errors[0].Code != testCodeSymlink ||
		report.Errors[0].Path != "skill-store/linked-scope" {
		t.Fatalf("errors = %#v, want location.symlink on scope root", report.Errors)
	}
}

func TestSkillScopesKeepIndependentRootsAndMissingStates(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skill-store
    scopes:
      alpha: {path: alpha-root}
      beta: {path: beta-root}
      gamma: {path: gamma-root}
    entries:
      - id: alpha-skill
        scope: alpha
        source: {type: local, path: bundle}
      - id: beta-skill
        scope: beta
        source: {type: local, path: bundle}
      - id: gamma-skill
        scope: gamma
        source: {type: local, path: bundle}
`)
	writeHarnessFile(t, root, "skill-store/alpha-root/bundle/SKILL.md", "# ALPHA_SCOPE_MARKER\n")
	writeHarnessFile(t, root, "skill-store/beta-root/bundle/SKILL.md", "# BETA_SCOPE_MARKER\n")

	snapshot := loadSnapshot(t, root, explicitRoot(root))
	loaded := make(map[string]string, len(snapshot.Resources))
	for _, resource := range snapshot.Resources {
		loaded[resource.Path] = string(resource.Raw)
	}
	alphaPath := "skill-store/alpha-root/bundle/SKILL.md"
	betaPath := "skill-store/beta-root/bundle/SKILL.md"
	if !strings.Contains(loaded[alphaPath], "ALPHA_SCOPE_MARKER") || strings.Contains(loaded[alphaPath], "BETA_SCOPE_MARKER") {
		t.Fatalf("alpha scope resource = %q", loaded[alphaPath])
	}
	if !strings.Contains(loaded[betaPath], "BETA_SCOPE_MARKER") || strings.Contains(loaded[betaPath], "ALPHA_SCOPE_MARKER") {
		t.Fatalf("beta scope resource = %q", loaded[betaPath])
	}
	if len(snapshot.Resources) != 2 {
		t.Fatalf("resources = %#v, want only present scopes", snapshot.Resources)
	}
	if len(snapshot.Findings) != 1 || snapshot.Findings[0].Code != testCodeMissing ||
		snapshot.Findings[0].Path != "skill-store/gamma-root/bundle" {
		t.Fatalf("findings = %#v, want missing gamma scope source", snapshot.Findings)
	}
}

func TestMissingLocalSkillAndAdapterSettingsReportResolvedPaths(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  adapters:
    folder: adapter-config
    entries:
      - id: opencode
        path: missing/settings.jsonc
  skills:
    folder: skill-store
    scopes:
      team: {path: team-root}
    entries:
      - id: local-skill
        scope: team
        source: {type: local, path: missing-bundle}
`)
	report := runReport(t, root, explicitRoot(root))
	if len(report.Errors) != 2 {
		t.Fatalf("errors = %#v, want two missing resolved resources", report.Errors)
	}
	want := map[string]string{
		"adapter-config/missing/settings.jsonc": testCodeMissing,
		"skill-store/team-root/missing-bundle":  testCodeMissing,
	}
	for _, finding := range report.Errors {
		if want[finding.Path] != finding.Code {
			t.Fatalf("unexpected missing finding %#v", finding)
		}
	}
}
