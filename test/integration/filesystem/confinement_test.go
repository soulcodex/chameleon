package filesystem_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCategoryConfinementReadsContainedLinksAndRejectsEscapes(t *testing.T) {
	root := t.TempDir()
	writeEmptyLock(t, root)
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
	require.NoError(t, os.Symlink("inside.md", filepath.Join(root, testRealRules, "link.md")))
	require.NoError(t, os.Symlink("../outside.md", filepath.Join(root, testRealRules, "escape.md")))

	snapshot := loadSnapshot(t, root, explicitRoot(root))
	require.True(t, snapshot.ManifestValid, "manifest should be valid, findings = %#v", snapshot.Findings)
	loaded := make(map[string]string)
	for _, resource := range snapshot.Resources {
		loaded[resource.Path] = string(resource.Raw)
	}
	assert.Contains(t, loaded["real-rules/link.md"], "CONTAINED_MARKER")
	_, escaped := loaded["real-rules/escape.md"]
	assert.False(t, escaped, "escaping link resource was loaded")
	for _, raw := range loaded {
		assert.NotContains(t, raw, "OUTSIDE_SECRET_MARKER", "outside sibling content leaked into snapshot")
	}
	report := runReport(t, root, explicitRoot(root))
	require.Len(t, report.Errors, 1)
	assert.Equal(t, "path.escape", report.Errors[0].Code)
	assert.Equal(t, "real-rules/escape.md", report.Errors[0].Path)
	assert.NotContains(t, report.Errors[0].Message, "OUTSIDE_SECRET_MARKER")
}

func TestCategoryRootSymlinkIsRejectedBeforeNarrowingRoot(t *testing.T) {
	root := t.TempDir()
	writeEmptyLock(t, root)
	writeHarnessFile(t, root, "real-rules/inside.md", testRuleFront+"SYMLINK_ROOT_MARKER\n")
	writeHarnessFile(t, root, testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    folder: linked-rules
    entries:
      - path: inside.md
`)
	require.NoError(t, os.Symlink(testRealRules, filepath.Join(root, "linked-rules")))
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	for _, resource := range snapshot.Resources {
		assert.NotContains(t, string(resource.Raw), "SYMLINK_ROOT_MARKER", "symlinked category root was read")
	}
	report := runReport(t, root, explicitRoot(root))
	require.Len(t, report.Errors, 1)
	assert.Equal(t, testCodeSymlink, report.Errors[0].Code)
	assert.Equal(t, "linked-rules", report.Errors[0].Path)
}

func TestSkillScopeRootSymlinkIsRejectedBeforeReadingSource(t *testing.T) {
	root := t.TempDir()
	writeEmptyLock(t, root)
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
	require.NoError(t, os.Symlink("real-scope", filepath.Join(root, "skill-store", "linked-scope")))
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	for _, resource := range snapshot.Resources {
		assert.NotContains(t, string(resource.Raw), "SCOPE_SYMLINK_MARKER", "symlinked skill scope root was read")
	}
	report := runReport(t, root, explicitRoot(root))
	require.Len(t, report.Errors, 2)
	got := map[string]string{}
	for _, finding := range report.Errors {
		got[finding.Path] = finding.Code
	}
	assert.Equal(t, map[string]string{
		testLockFile:               "lock.entry_missing",
		"skill-store/linked-scope": testCodeSymlink,
	}, got)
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
	writeHarnessFile(t, root, "skill-store/alpha-root/bundle/SKILL.md", "---\nname: alpha-skill\ndescription: Alpha fixture\n---\n# ALPHA_SCOPE_MARKER\n")
	writeHarnessFile(t, root, "skill-store/beta-root/bundle/SKILL.md", "---\nname: beta-skill\ndescription: Beta fixture\n---\n# BETA_SCOPE_MARKER\n")

	snapshot := loadSnapshot(t, root, explicitRoot(root))
	loaded := make(map[string]string, len(snapshot.Resources))
	for _, resource := range snapshot.Resources {
		loaded[resource.Path] = string(resource.Raw)
	}
	alphaPath := "skill-store/alpha-root/bundle/SKILL.md"
	betaPath := "skill-store/beta-root/bundle/SKILL.md"
	assert.Contains(t, loaded[alphaPath], "ALPHA_SCOPE_MARKER")
	assert.NotContains(t, loaded[alphaPath], "BETA_SCOPE_MARKER")
	assert.Contains(t, loaded[betaPath], "BETA_SCOPE_MARKER")
	assert.NotContains(t, loaded[betaPath], "ALPHA_SCOPE_MARKER")
	require.Len(t, snapshot.Resources, 2)
	require.Len(t, snapshot.Findings, 1)
	assert.Equal(t, testCodeMissing, snapshot.Findings[0].Code)
	assert.Equal(t, "skill-store/gamma-root/bundle", snapshot.Findings[0].Path)
}

func TestMissingLocalSkillAndAdapterSettingsReportResolvedPaths(t *testing.T) {
	root := t.TempDir()
	writeEmptyLock(t, root)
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
	require.Len(t, report.Errors, 3)
	want := map[string]string{
		"adapter-config/missing/settings.jsonc": testCodeMissing,
		testLockFile:                            "lock.entry_missing",
		"skill-store/team-root/missing-bundle":  testCodeMissing,
	}
	got := make(map[string]string, len(report.Errors))
	for _, finding := range report.Errors {
		got[finding.Path] = finding.Code
	}
	assert.Equal(t, want, got)
}
