package filesystem_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/check"
)

const customLocationsManifest = `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    folder: guidance
    entries:
      - path: a.md
  agents:
    folder: roles
    entries:
      - path: arch.md
  adapters:
    folder: adapter-config
    entries:
      - id: opencode
        path: opencode/settings.jsonc
  skills:
    folder: skill-store
    scopes:
      team: {path: team-root}
    entries:
      - id: local-skill
        scope: team
        source: {type: local, path: bundle}
`

func TestCustomLocationsResolveConfiguredSourcesOnce(t *testing.T) {
	root := t.TempDir()
	writeHarnessFile(t, root, testManifestFile, customLocationsManifest)
	writeHarnessFile(t, root, testGuidancePath, testRuleFront+"CUSTOM_RULE_MARKER\n")
	writeHarnessFile(t, root, testRolesPath, "---\ntype: Agent\nid: architect\nstatus: stable\ndescription: Custom fixture agent\n---\nCUSTOM_AGENT_MARKER\n")
	writeHarnessFile(t, root, testAdapterPath, "NOT_JSONC {{{ CUSTOM_ADAPTER_MARKER\n")
	writeHarnessFile(t, root, testSkillMainPath, "---\nname: local-skill\ndescription: custom\n---\n# CUSTOM_SKILL_MARKER\n")
	writeHarnessFile(t, root, testSkillRefPath, "# CUSTOM_SKILL_RESOURCE\n")
	writeHarnessFile(t, root, "skill-store/team-root/bundle/.hidden.md", "# HIDDEN_SKILL_MARKER\n")
	writeHarnessFile(t, root, testAgentsFile, "# CUSTOM_ROOT_AGENTS\n")
	writeHarnessFile(t, root, "ROUTER.md", "# CUSTOM_ROOT_ROUTER\r\n")
	writeHarnessFile(t, root, "README.md", strings.Repeat("unrelated line\n", 400))
	writeHarnessFile(t, root, testRulesA, "OLD_RULE_MARKER\n")
	writeHarnessFile(t, root, "agents/arch.md", "OLD_AGENT_MARKER\n")
	writeHarnessFile(t, root, "adapters/opencode/settings.jsonc", "OLD_ADAPTER_MARKER\n")
	writeHarnessFile(t, root, "skills/team-root/bundle/SKILL.md", "OLD_SKILL_MARKER\n")

	lockSkills(t, root)
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	require.True(t, snapshot.ManifestValid)
	assert.Empty(t, snapshot.Findings)
	resources := make(map[string]check.Resource, len(snapshot.Resources))
	for _, resource := range snapshot.Resources {
		resources[resource.Path] = resource
	}
	wantRaw := map[string]string{
		testGuidancePath:  "CUSTOM_RULE_MARKER",
		testRolesPath:     "CUSTOM_AGENT_MARKER",
		testAdapterPath:   "CUSTOM_ADAPTER_MARKER",
		testSkillMainPath: "CUSTOM_SKILL_MARKER",
		testSkillRefPath:  "CUSTOM_SKILL_RESOURCE",
		testAgentsFile:    "CUSTOM_ROOT_AGENTS",
		"ROUTER.md":       "CUSTOM_ROOT_ROUTER",
	}
	for path, marker := range wantRaw {
		resource, ok := resources[path]
		require.True(t, ok, "resource %q not loaded; resource paths = %#v", path, resources)
		assert.Contains(t, string(resource.Raw), marker, "resource %q content lacks marker", path)
	}
	_, hidden := resources["skill-store/team-root/bundle/.hidden.md"]
	assert.False(t, hidden, "hidden dot Markdown resource was traversed as a skill resource")
	_, readme := resources["README.md"]
	assert.False(t, readme, "unrelated harness Markdown entered the managed resource set")
	assert.Equal(t, check.ResourceAdapterSettings, resources[testAdapterPath].Kind)
	for path, resource := range resources {
		oldRoot := strings.HasPrefix(path, "rules/") || strings.HasPrefix(path, "agents/") ||
			strings.HasPrefix(path, "adapters/") || strings.HasPrefix(path, "skills/")
		assert.False(t, oldRoot, "resource resolved from old default root: %q", path)
		assert.NotContains(t, string(resource.Raw), "OLD_", "resource %q read old-root content", path)
	}
	report := runReport(t, root, explicitRoot(root))
	assert.False(t, report.HasErrors())
	assert.Empty(t, report.Warnings)
}

func TestUnreadableSourceReturnsFatalError(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires non-root permission denial for unreadable source")
	}
	testCases := []struct {
		name     string
		manifest string
		file     string
		content  string
	}{
		{
			name: "declared rule",
			manifest: `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    entries:
      - path: a.md
`,
			file:    testRulesA,
			content: testRuleFront + "body\n",
		},
		{
			name:     "optional root control",
			manifest: minimalManifest,
			file:     testAgentsFile,
			content:  "# Instructions\n",
		},
		{
			name: "skill payload resource",
			manifest: `api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skill-store
    scopes:
      team: {path: team-root}
    entries:
      - id: local-skill
        scope: team
        source: {type: local, path: bundle}
`,
			file:    "skill-store/team-root/bundle/docs/ref.md",
			content: "# ref\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			writeHarnessFile(t, root, testManifestFile, testCase.manifest)
			writeHarnessFile(t, root, testCase.file, testCase.content)
			path := filepath.Join(root, filepath.FromSlash(testCase.file))
			require.NoError(t, os.Chmod(path, 0o000))
			t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
			_, err := newSource(t, root).Load(context.Background(), check.Request{Root: explicitRoot(root)})
			assert.Error(t, err, "Load() succeeded for unreadable %s", testCase.file)
		})
	}
}

func TestFolderRelocationReportsMissingWithoutOldRootFallback(t *testing.T) {
	root := t.TempDir()
	relocated := strings.Replace(customLocationsManifest, "folder: guidance", "folder: missing-guidance", 1)
	writeHarnessFile(t, root, testManifestFile, relocated)
	writeHarnessFile(t, root, testGuidancePath, "---\ntype: Guidance\nstatus: stable\n---\nOLD_LOCATION_MARKER\n")
	writeHarnessFile(t, root, testRulesA, "OLD_DEFAULT_MARKER\n")
	writeHarnessFile(t, root, testRolesPath, "---\ntype: Agent\nid: architect\nstatus: stable\ndescription: Relocated fixture agent\n---\nbody\n")
	writeHarnessFile(t, root, testAdapterPath, "{}\n")
	writeHarnessFile(t, root, testSkillMainPath, "---\nname: local-skill\ndescription: custom\n---\n# CUSTOM_SKILL_MARKER\n")

	lockSkills(t, root)
	snapshot := loadSnapshot(t, root, explicitRoot(root))
	require.True(t, snapshot.ManifestValid, "manifest should be valid, findings = %#v", snapshot.Findings)
	for _, resource := range snapshot.Resources {
		unexpected := resource.Path == "missing-guidance/a.md" || strings.HasPrefix(resource.Path, "rules/")
		assert.False(t, unexpected, "unexpected relocated rule resource loaded: %q", resource.Path)
	}
	report := runReport(t, root, explicitRoot(root))
	require.Len(t, report.Errors, 1)
	assert.Equal(t, testCodeMissing, report.Errors[0].Code)
	assert.Equal(t, "missing-guidance/a.md", report.Errors[0].Path)
}
