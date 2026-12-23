package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	nativeBudgetManifest = "api_version: chameleon.soulcodex.link/v1alpha\nmarkdown:\n  max_lines: 6\n"
	nativeBudgetOverride = "api_version: chameleon.soulcodex.link/v1alpha\nmarkdown:\n  max_lines: 6\n  overrides:\n    AGENTS.md: 7\n"
	nativeBudgetNull     = "api_version: chameleon.soulcodex.link/v1alpha\nmarkdown:\n  max_lines: null\n"
	nativeBudgetAgents   = "OUTSIDE_AGENTS_SENTINEL\n"
)

func TestSyncNativeAgentsBudgetIncludesCopiedRootContext(t *testing.T) {
	f := newSyncFixture(t)
	root := filepath.Join(t.TempDir(), "native-budget")
	require.NoError(t, os.MkdirAll(root, 0o755))
	manifestPath := filepath.Join(root, testManifestFile)
	agentsPath := filepath.Join(root, testAgentsFile)
	writeFile(t, manifestPath, nativeBudgetManifest)
	writeFile(t, agentsPath, nativeBudgetAgents)
	installedBefore := installedSnapshot(f)

	code, stdout, stderr := f.run(testSyncCommand, testRootFlag, root)
	require.Equal(t, 1, code, "native AGENTS budget exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "[markdown.over_line_limit]")
	assert.Contains(t, stdout, testAgentsFile)
	assert.Contains(t, stdout, syncCommittedZero)
	_, err := os.Lstat(filepath.Join(root, syncDefaultState))
	assert.True(t, os.IsNotExist(err), "native AGENTS budget conflict wrote stage state")
	assert.Equal(t, nativeBudgetAgents, readFile(t, agentsPath))
	assertInstalledPreserved(t, f, installedBefore)

	writeFile(t, manifestPath, nativeBudgetOverride)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, root)
	require.Equal(t, 0, code, "native AGENTS override exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	stage := filepath.Join(root, syncDefaultState, syncStagingFolder, syncStageAdapter)
	nativeRoot := filepath.Join(stage, syncChameleonName, syncHarnessFolder)
	canonical := readFile(t, agentsPath)
	native := readFile(t, filepath.Join(nativeRoot, testAgentsFile))
	assert.NotContains(t, canonical, nativeRoot)
	assert.True(t, strings.HasPrefix(canonical, nativeBudgetAgents))
	assert.True(t, strings.HasPrefix(native, nativeBudgetAgents))
	assert.Contains(t, native, syncNativeRootPrefix+"`"+filepath.ToSlash(nativeRoot)+"`")
	assert.Equal(t, 6, strings.Count(canonical, "\n"))
	assert.Equal(t, 7, strings.Count(native, "\n"))
	assert.FileExists(t, filepath.Join(nativeRoot, testRouterFile))
	assertInstalledPreserved(t, f, installedBefore)

	writeFile(t, manifestPath, nativeBudgetNull)
	beforeNull := treeSnapshot(t, root)
	code, stdout, stderr = f.run(testSyncCommand, testRootFlag, root)
	require.Equal(t, 0, code, "native AGENTS null policy exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, syncProposedZero)
	assert.Equal(t, beforeNull, treeSnapshot(t, root))
	assertInstalledPreserved(t, f, installedBefore)
}
