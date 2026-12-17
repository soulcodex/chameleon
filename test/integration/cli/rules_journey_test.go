package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRulesRestrictedPathPublicCLIJourney(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, mcpTestBinaryName)
	buildCLI(t, binary)
	work := filepath.Join(base, mcpWorkDirName)
	require.NoError(t, os.Mkdir(work, 0o755))
	restricted := filepath.Join(base, mcpRestrictedDirName)
	require.NoError(t, os.Mkdir(restricted, 0o755))
	root := filepath.Join(work, testHarnessDir)

	code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
	require.Equal(t, 0, code, testInitExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)
	require.Contains(t, stdout, testCommitted)
	manifestPath := filepath.Join(root, testManifestFile)
	initManifest := readFile(t, manifestPath)
	customManifest := strings.Replace(initManifest, "  rules:\n    folder: rules\n", "  rules:\n    folder: "+testGuidance+"\n", 1)
	require.NotEqual(t, initManifest, customManifest, "init manifest did not contain default rules folder:\n%s", initManifest)
	writeFile(t, manifestPath, customManifest)

	beforeDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testAdd, testGoName, testPathFlag, testPathDdd, testFormatFlag, testMarkdown, testDryRunFlag, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "dry-run add = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "create "+testDraftRule)
	assert.Contains(t, stdout, "replace "+testManifestFile)
	assert.Equal(t, beforeDry, treeSnapshot(t, root), "dry-run add changed tree")

	for _, testCase := range []struct {
		args []string
		want string
	}{
		{args: []string{testRules, testAdd, testGoName, testPathFlag, "bad..path", testRootFlag, testHarnessDir}, want: testErrorPrefix},
		{args: []string{testRules, testAdd, testGoName, testFormatFlag, "json", testRootFlag, testHarnessDir}, want: "supports only markdown"},
	} {
		code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCase.args...)
		require.Equal(t, 2, code, "invalid invocation %v = exit %d stdout %q stderr %q", testCase.args, code, stdout, stderr)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, testCase.want)
		assert.Equal(t, beforeDry, treeSnapshot(t, root), "invalid invocation changed tree")
	}

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testAdd, testGoName, testPathFlag, testPathDdd, testFormatFlag, testMarkdown, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "add = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	draft := readFile(t, filepath.Join(root, testDraftRule))
	assert.Contains(t, draft, "type: Guidance")
	assert.Contains(t, draft, "status: draft")
	manifest := readFile(t, manifestPath)
	assert.Contains(t, manifest, "path: "+testMemberGo)
	assert.NotContains(t, manifest, testGuidance+"/"+testMemberGo)
	assert.NotContains(t, readFile(t, filepath.Join(root, testRouterFile)), testMemberGo)

	beforeRepeat := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testAdd, testGoName, testPathFlag, testPathDdd, testRootFlag, testHarnessDir)
	require.Equal(t, 1, code, "repeat add = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "Conflicts (")
	assert.Equal(t, beforeRepeat, treeSnapshot(t, root), "repeat add conflict changed tree")

	beforeCheck := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "check after add = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "Warnings (1)")
	assert.Contains(t, stdout, "[rule.draft]")
	assert.Contains(t, stdout, testDraftRule)
	assert.Contains(t, stdout, testErrorsZero)
	assert.Equal(t, beforeCheck, treeSnapshot(t, root), "check after add changed tree")

	writeFile(t, filepath.Join(root, testActiveRule), testActiveSource)
	beforeSyncDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testSyncCommand, testPathFlag, testPathDdd, testDryRunFlag, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "dry-run sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "replace "+testManifestFile)
	assert.Contains(t, stdout, "replace "+testRouterFile)
	assert.Equal(t, beforeSyncDry, treeSnapshot(t, root), "dry-run sync changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testSyncCommand, testPathFlag, testPathDdd, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	assert.Contains(t, readFile(t, manifestPath), "path: "+testMemberActive)
	router := readFile(t, filepath.Join(root, testRouterFile))
	activeLink := "[guidance/ddd/active.md](guidance/ddd/active.md)"
	assert.Contains(t, router, activeLink)
	assert.NotContains(t, router, testBodySentinel)
	assert.Equal(t, testActiveSource, readFile(t, filepath.Join(root, testActiveRule)))

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testDelete, testGoName, testPathFlag, testPathDdd, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, testDeleteExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	_, err := os.Lstat(filepath.Join(root, testDraftRule))
	assert.True(t, errors.Is(err, os.ErrNotExist), "delete kept draft source: %v", err)
	info, err := os.Lstat(filepath.Join(root, testGuidance, testPathDdd))
	require.NoError(t, err)
	assert.True(t, info.IsDir(), "delete removed parent directory")
	manifest = readFile(t, manifestPath)
	assert.NotContains(t, manifest, testMemberGo)
	assert.Contains(t, manifest, testMemberActive)
	assert.Equal(t, testActiveSource, readFile(t, filepath.Join(root, testActiveRule)))
	beforeFinalCheck := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "final check = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testErrorsZero)
	assert.Contains(t, stdout, testWarningsZero)
	assert.Equal(t, beforeFinalCheck, treeSnapshot(t, root), "final check changed tree")
}
