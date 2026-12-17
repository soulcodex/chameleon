package filesystem_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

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

	snapshot := loadSnapshot(t, root, explicitRoot(root))
	if !snapshot.ManifestValid || len(snapshot.Findings) != 0 {
		t.Fatalf("snapshot valid = %v findings = %#v, want clean valid manifest", snapshot.ManifestValid, snapshot.Findings)
	}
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
		if !ok {
			t.Fatalf("resource %q not loaded; resource paths = %#v", path, resources)
		}
		if !strings.Contains(string(resource.Raw), marker) {
			t.Fatalf("resource %q content lacks %q", path, marker)
		}
	}
	if _, ok := resources["skill-store/team-root/bundle/.hidden.md"]; ok {
		t.Fatal("hidden dot Markdown resource was traversed as a skill resource")
	}
	if _, ok := resources["README.md"]; ok {
		t.Fatal("unrelated harness Markdown entered the managed resource set")
	}
	if resources[testAdapterPath].Kind != check.ResourceAdapterSettings {
		t.Fatal("adapter settings resource kind not preserved")
	}
	for path, resource := range resources {
		if strings.HasPrefix(path, "rules/") || strings.HasPrefix(path, "agents/") ||
			strings.HasPrefix(path, "adapters/") || strings.HasPrefix(path, "skills/") {
			t.Fatalf("resource resolved from old default root: %q", path)
		}
		if strings.Contains(string(resource.Raw), "OLD_") {
			t.Fatalf("resource %q read old-root content", path)
		}
	}
	report := runReport(t, root, explicitRoot(root))
	if report.HasErrors() || len(report.Warnings) != 0 {
		t.Fatalf("report = %#v, want clean", report)
	}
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
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			root := t.TempDir()
			writeHarnessFile(t, root, testManifestFile, testCase.manifest)
			writeHarnessFile(t, root, testCase.file, testCase.content)
			path := filepath.Join(root, filepath.FromSlash(testCase.file))
			if err := os.Chmod(path, 0o000); err != nil {
				t.Fatalf("chmod %s: %v", testCase.file, err)
			}
			t.Cleanup(func() { _ = os.Chmod(path, 0o644) })
			if _, err := newSource(t, root).Load(context.Background(), check.Request{Root: explicitRoot(root)}); err == nil {
				t.Fatalf("Load() succeeded for unreadable %s", testCase.file)
			}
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
	writeHarnessFile(t, root, testSkillMainPath, "# skill\n")

	snapshot := loadSnapshot(t, root, explicitRoot(root))
	if !snapshot.ManifestValid {
		t.Fatalf("manifest should be valid, findings = %#v", snapshot.Findings)
	}
	for _, resource := range snapshot.Resources {
		if resource.Path == "missing-guidance/a.md" || strings.HasPrefix(resource.Path, "rules/") {
			t.Fatalf("unexpected relocated rule resource loaded: %q", resource.Path)
		}
	}
	report := runReport(t, root, explicitRoot(root))
	if len(report.Errors) != 1 || report.Errors[0].Code != testCodeMissing ||
		report.Errors[0].Path != "missing-guidance/a.md" {
		t.Fatalf("report errors = %#v, want missing relocated source once", report.Errors)
	}
}
