package di

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
)

func TestUnconfiguredDevInitRefusesBeforeWrites(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(base, testHarnessDir)
	unconfigured := buildversion.Info{Version: testVersionValue, Source: testDevSource}
	code, stdout, stderr := runIn(t, base, unconfigured, testInitCommand, target, testFormatFlag, testJSONName)
	if code != cobracli.ExitInvocation || stdout != "" || !strings.Contains(stderr, "schema identity") {
		t.Fatalf("unconfigured init = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if _, err := os.Lstat(target); !os.IsNotExist(err) {
		t.Fatalf("unconfigured init created root: %v", err)
	}
	dryTarget := filepath.Join(base, "dry")
	if err := os.Mkdir(dryTarget, 0o755); err != nil {
		t.Fatalf("mkdir dry: %v", err)
	}
	code, stdout, stderr = runIn(t, base, unconfigured, testInitCommand, dryTarget, testDryRunFlag)
	if code != cobracli.ExitInvocation || stdout != "" || !strings.Contains(stderr, "schema identity") {
		t.Fatalf("unconfigured dry-run = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if entries := treePaths(dryTarget); len(entries) != 0 {
		t.Fatalf("unconfigured dry-run wrote files: %v", entries)
	}
	code, stdout, stderr = runIn(t, base, unconfigured, "--help")
	if code != cobracli.ExitSuccess || stderr != "" || !strings.Contains(stdout, testInitCommand) {
		t.Fatalf("unconfigured help = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runIn(t, base, unconfigured, "version")
	if code != cobracli.ExitSuccess || stderr != "" || stdout != "chameleon 0.1.0 (dev)\n" {
		t.Fatalf("unconfigured version = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	checkRoot := filepath.Join(base, testExistingDir)
	writeTestFile(t, filepath.Join(checkRoot, testManifestName), testManifestAPI)
	code, stdout, stderr = runIn(t, base, unconfigured, testCheckCommand, testRootFlag, checkRoot, testFormatFlag, testJSONName)
	if code != cobracli.ExitSuccess || stderr != "" || !strings.Contains(stdout, testErrorsEmpty) {
		t.Fatalf("unconfigured check = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestConfiguredInitCreatesMinimalFileModeAndChecks(t *testing.T) {
	base := t.TempDir()
	info := configuredInfo(testSchemaRef)
	code, stdout, stderr := runIn(t, base, info, testInitCommand, testHarnessDir, testFormatFlag, testJSONName)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("configured init = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	var report map[string]any
	if err := json.Unmarshal([]byte(stdout), &report); err != nil {
		t.Fatalf("init report json invalid: %v output=%q", err, stdout)
	}
	if report["dry_run"] != false {
		t.Fatalf("report = %#v", report)
	}
	var committed []string
	for _, item := range report["committed"].([]any) {
		action := item.(map[string]any)
		committed = append(committed, action["kind"].(string)+" "+action["path"].(string))
	}
	wantCommitted := []string{
		"directory .", "create .gitignore", "create AGENTS.md", "create ROUTER.md",
		"create chameleon.skills.lock.json", "create chameleon.yaml",
	}
	if !reflect.DeepEqual(committed, wantCommitted) {
		t.Fatalf("committed = %#v, want %#v", committed, wantCommitted)
	}
	root := filepath.Join(base, testHarnessDir)
	wantNames := []string{testIgnoreName, testAgentsName, testRouterName, testLockName, testManifestName}
	sort.Strings(wantNames)
	if names := treePaths(root); !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("root entries = %v, want only %v", names, wantNames)
	}
	manifest := readTestFile(t, filepath.Join(root, testManifestName))
	wantHeader := "# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/" + testSchemaRef + "/schemas/chameleon.schema.json\n"
	if !strings.HasPrefix(manifest, wantHeader) {
		t.Fatalf("manifest header = %q, want %q", strings.SplitN(manifest, "\n", 2)[0], strings.TrimSpace(wantHeader))
	}
	for _, want := range []string{
		testManifestAPI,
		"markdown:\n  max_lines: 300\n",
		"router:\n  mode: file\n",
		"locations:\n",
		"skills:\n",
		"default_profile: default\n",
		"entries: []\n",
		"state:\n    folder: .chameleon\n",
		"mcp:\n  servers: {}\n",
	} {
		if !strings.Contains(manifest, want) {
			t.Fatalf("manifest missing %q:\n%s", want, manifest)
		}
	}
	if got := readTestFile(t, filepath.Join(root, testLockName)); got != "{\"schema_version\":1,\"entries\":[]}\n" {
		t.Fatalf("lock = %q", got)
	}
	if got := readTestFile(t, filepath.Join(root, testIgnoreName)); got != ".chameleon/\n" {
		t.Fatalf(".gitignore = %q", got)
	}
	router := readTestFile(t, filepath.Join(root, testRouterName))
	if !strings.Contains(router, "# Chameleon Router") || !strings.Contains(router, "| Path | Description | When | Unless |") {
		t.Fatalf("router = %q", router)
	}
	agents := readTestFile(t, filepath.Join(root, testAgentsName))
	if !strings.HasPrefix(agents, "# AGENTS\n\n<!-- chameleon:router:start -->") {
		t.Fatalf("minimal AGENTS = %q", agents)
	}
	if strings.Count(agents, testStartMarker) != 1 ||
		strings.Count(agents, testEndMarker) != 1 ||
		!strings.Contains(agents, "Read [ROUTER.md](ROUTER.md)") {
		t.Fatalf("AGENTS owned section malformed: %q", agents)
	}
	unconfigured := buildversion.Info{Version: testVersionValue, Source: testDevSource}
	code, stdout, stderr = runIn(t, base, unconfigured, testCheckCommand, testRootFlag, root, testFormatFlag, testJSONName)
	if code != cobracli.ExitSuccess || stderr != "" || !strings.Contains(stdout, testErrorsEmpty) {
		t.Fatalf("init check = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestConfiguredInitInlineMode(t *testing.T) {
	base := t.TempDir()
	info := configuredInfo(testSchemaRef)
	code, stdout, stderr := runIn(t, base, info, testInitCommand, "--omit-router-file", "inline-harness")
	if code != cobracli.ExitSuccess || stderr != "" || !strings.Contains(stdout, "Committed (5):") {
		t.Fatalf("inline init = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	root := filepath.Join(base, "inline-harness")
	if _, err := os.Lstat(filepath.Join(root, testRouterName)); !os.IsNotExist(err) {
		t.Fatalf("inline init wrote ROUTER.md: %v", err)
	}
	manifest := readTestFile(t, filepath.Join(root, testManifestName))
	if !strings.Contains(manifest, "router:\n  mode: inline\n") {
		t.Fatalf("inline manifest mode missing:\n%s", manifest)
	}
	agents := readTestFile(t, filepath.Join(root, testAgentsName))
	if strings.Count(agents, testStartMarker) != 1 ||
		!strings.Contains(agents, "<!-- chameleon:router:mode: inline -->") ||
		!strings.Contains(agents, "| Path | Description | When | Unless |") {
		t.Fatalf("inline AGENTS = %q", agents)
	}
	code, stdout, stderr = runIn(t, base, buildversion.Info{Version: testVersionValue, Source: testDevSource},
		testCheckCommand, testRootFlag, root, testFormatFlag, testJSONName)
	if code != cobracli.ExitSuccess || stderr != "" || !strings.Contains(stdout, testErrorsEmpty) {
		t.Fatalf("inline check = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func TestInitPreservesExistingAgentsGitignoreAndUnrelatedFiles(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	existingAgents := "# Custom\r\nUSER_SENTINEL\r\nno trailing newline"
	existingIgnore := "user-entry\n*.env\n"
	writeTestFile(t, filepath.Join(root, testAgentsName), existingAgents)
	writeTestFile(t, filepath.Join(root, testIgnoreName), existingIgnore)
	writeTestFile(t, filepath.Join(root, testKeepFile), "KEEP_SENTINEL")
	code, stdout, stderr := runIn(t, base, configuredInfo("v0.1.0"), testInitCommand, testHarnessDir)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("existing init = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	agents := readTestFile(t, filepath.Join(root, testAgentsName))
	if !strings.HasPrefix(agents, existingAgents) {
		t.Fatalf("outside AGENTS bytes changed:\n%q", agents)
	}
	if strings.Count(agents, testStartMarker) != 1 ||
		!strings.Contains(agents, "<!-- chameleon:router:mode: file -->") {
		t.Fatalf("existing AGENTS section not added once:\n%q", agents)
	}
	if strings.Contains(strings.ReplaceAll(agents, "\r\n", ""), "\n") {
		t.Fatalf("AGENTS section did not preserve CRLF line endings:\n%q", agents)
	}
	if got := readTestFile(t, filepath.Join(root, testIgnoreName)); got != existingIgnore+".chameleon/\n" {
		t.Fatalf(".gitignore content = %q", got)
	}
	if got := readTestFile(t, filepath.Join(root, testKeepFile)); got != "KEEP_SENTINEL" {
		t.Fatalf("unrelated file changed = %q", got)
	}
	manifest := readTestFile(t, filepath.Join(root, testManifestName))
	if !strings.Contains(manifest, "soulcodex/chameleon/v0.1.0/schemas/chameleon.schema.json") {
		t.Fatalf("release tag schema header missing:\n%s", manifest)
	}
	code, stdout, stderr = runIn(t, base, buildversion.Info{Version: testVersionValue, Source: testDevSource},
		testCheckCommand, testRootFlag, root, testFormatFlag, testJSONName)
	if code != cobracli.ExitSuccess || stderr != "" {
		t.Fatalf("preserved init check = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
}
