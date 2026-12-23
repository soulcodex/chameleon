package cli_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	initExistingDir   = "existing"
	initLockName      = "chameleon.skills.lock.json"
	initIgnoreName    = ".gitignore"
	initKeepFile      = "keep.txt"
	initStartMarker   = "<!-- chameleon:router:start -->"
	initEndMarker     = "<!-- chameleon:router:end -->"
	initManifestAPI   = "api_version: chameleon.soulcodex.link/v1alpha\n"
	initErrorsEmpty   = "\"errors\": []"
	initSchemaErrText = "schema identity"
)

func TestUnconfiguredDevInitRefusesBeforeWrites(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: "",
	})
	work, restricted := newCLIWorkspace(t)
	target := filepath.Join(work, testHarnessDir)
	code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, target, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 2, code, "unconfigured init = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, initSchemaErrText)
	_, err := os.Lstat(target)
	assert.True(t, errors.Is(err, os.ErrNotExist), "unconfigured init created root: %v", err)
	dryTarget := filepath.Join(work, "dry")
	require.NoError(t, os.Mkdir(dryTarget, 0o755))
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testInit, dryTarget, testDryRunFlag)
	require.Equal(t, 2, code, "unconfigured dry-run = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, initSchemaErrText)
	entries, err := os.ReadDir(dryTarget)
	require.NoError(t, err)
	assert.Empty(t, entries, "unconfigured dry-run wrote files")
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, "--help")
	require.Equal(t, 0, code, "unconfigured help = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testInit)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, "version")
	require.Equal(t, 0, code, "unconfigured version = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Equal(t, "chameleon 0.1.0 (dev)\n", stdout)
	checkRoot := filepath.Join(work, initExistingDir)
	writeFile(t, filepath.Join(checkRoot, testManifestFile), initManifestAPI)
	writeFile(t, filepath.Join(checkRoot, initLockName), testEmptyLockJSON)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, checkRoot, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "unconfigured check = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
}

func TestConfiguredInitCreatesMinimalFileModeAndChecks(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	work, restricted := newCLIWorkspace(t)
	code, stdout, stderr := runPublicCLI(t, binary, work, restricted,
		testInit, testHarnessDir, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "configured init = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	var report map[string]any
	require.NoError(t, json.Unmarshal([]byte(stdout), &report), "init report json invalid output=%q", stdout)
	assert.Equal(t, false, report["dry_run"])
	var committed []string
	for _, item := range report["committed"].([]any) {
		action := item.(map[string]any)
		committed = append(committed, action["kind"].(string)+" "+action["path"].(string))
	}
	assert.Equal(t, []string{
		"directory .", "create .gitignore", "create AGENTS.md", "create ROUTER.md",
		"create chameleon.skills.lock.json", "create chameleon.yaml",
	}, committed)
	root := filepath.Join(work, testHarnessDir)
	wantNames := []string{initIgnoreName, testAgentsFile, testRouterFile, initLockName, testManifestFile}
	sort.Strings(wantNames)
	entries, err := os.ReadDir(root)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	assert.Equal(t, wantNames, names)
	manifest := readFile(t, filepath.Join(root, testManifestFile))
	wantHeader := "# yaml-language-server: $schema=https://raw.githubusercontent.com/soulcodex/chameleon/" + testSchemaRef + "/schemas/chameleon.schema.json\n"
	assert.True(t, strings.HasPrefix(manifest, wantHeader), "manifest header = %q", strings.SplitN(manifest, "\n", 2)[0])
	for _, want := range []string{
		initManifestAPI,
		"markdown:\n  max_lines: 300\n",
		"router:\n  mode: file\n",
		"locations:\n",
		"skills:\n",
		"default_profile: default\n",
		"entries: []\n",
		"state:\n    folder: .chameleon\n",
		"mcp:\n  servers: []\n",
	} {
		assert.Contains(t, manifest, want)
	}
	assert.Equal(t, testEmptyLockJSON, readFile(t, filepath.Join(root, initLockName)))
	assert.Equal(t, ".chameleon/\n", readFile(t, filepath.Join(root, initIgnoreName)))
	router := readFile(t, filepath.Join(root, testRouterFile))
	assert.Contains(t, router, "# Chameleon Router")
	assert.Contains(t, router, "| Path | Description | When | Unless |")
	agents := readFile(t, filepath.Join(root, testAgentsFile))
	assert.True(t, strings.HasPrefix(agents, "# AGENTS\n\n<!-- chameleon:router:start -->"))
	assert.Equal(t, 1, strings.Count(agents, initStartMarker))
	assert.Equal(t, 1, strings.Count(agents, initEndMarker))
	assert.Contains(t, agents, "Read [ROUTER.md](ROUTER.md)")
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testCheck, testRootFlag, root, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "init check = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
}

func TestConfiguredInitInlineMode(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	work, restricted := newCLIWorkspace(t)
	code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, "--omit-router-file", "inline-harness")
	require.Equal(t, 0, code, "inline init = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "Committed (5):")
	root := filepath.Join(work, "inline-harness")
	_, err := os.Lstat(filepath.Join(root, testRouterFile))
	assert.True(t, os.IsNotExist(err), "inline init wrote ROUTER.md: %v", err)
	manifest := readFile(t, filepath.Join(root, testManifestFile))
	assert.Contains(t, manifest, "router:\n  mode: inline\n")
	agents := readFile(t, filepath.Join(root, testAgentsFile))
	assert.Equal(t, 1, strings.Count(agents, initStartMarker))
	assert.Contains(t, agents, "<!-- chameleon:router:mode: inline -->")
	assert.Contains(t, agents, "| Path | Description | When | Unless |")
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testCheck, testRootFlag, root, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "inline check = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
}

func TestInitPreservesExistingAgentsGitignoreAndUnrelatedFiles(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testReleaseChannel, schemaSourceRef: "",
	})
	work, restricted := newCLIWorkspace(t)
	root := filepath.Join(work, testHarnessDir)
	existingAgents := "# Custom\r\nUSER_SENTINEL\r\nno trailing newline"
	existingIgnore := "user-entry\n*.env\n"
	writeFile(t, filepath.Join(root, testAgentsFile), existingAgents)
	writeFile(t, filepath.Join(root, initIgnoreName), existingIgnore)
	writeFile(t, filepath.Join(root, initKeepFile), "KEEP_SENTINEL")
	code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
	require.Equal(t, 0, code, "existing init = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	agents := readFile(t, filepath.Join(root, testAgentsFile))
	assert.True(t, strings.HasPrefix(agents, existingAgents), "outside AGENTS bytes changed:\n%q", agents)
	assert.Equal(t, 1, strings.Count(agents, initStartMarker))
	assert.Contains(t, agents, "<!-- chameleon:router:mode: file -->")
	assert.NotContains(t, strings.ReplaceAll(agents, "\r\n", ""), "\n", "AGENTS section did not preserve CRLF line endings")
	assert.Equal(t, existingIgnore+".chameleon/\n", readFile(t, filepath.Join(root, initIgnoreName)))
	assert.Equal(t, "KEEP_SENTINEL", readFile(t, filepath.Join(root, initKeepFile)))
	manifest := readFile(t, filepath.Join(root, testManifestFile))
	assert.Contains(t, manifest, "soulcodex/chameleon/v0.1.0/schemas/chameleon.schema.json")
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testCheck, testRootFlag, root, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "preserved init check = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
}
