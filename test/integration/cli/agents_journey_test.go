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

const (
	testAgentCommand      = "agent"
	testAgentRoles        = "roles"
	testReviewerID        = "reviewer"
	testAgentDraftPath    = "roles/reviewer.md"
	testAgentAlternate    = "roles/team/lead.md"
	testReviewerMember    = "reviewer.md"
	testAlternateMember   = "team/lead.md"
	testAlternateAgentSrc = "---\ntype: Agent\nid: lead\nstatus: stable\ndescription: Lead alternate agent.\n---\nLead body.\n"
)

func TestAgentRestrictedPathPublicCLIJourney(t *testing.T) {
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
	customManifest := strings.Replace(initManifest, "  agents:\n    folder: agents\n", "  agents:\n    folder: "+testAgentRoles+"\n", 1)
	require.NotEqual(t, initManifest, customManifest, "init manifest did not contain default agents folder:\n%s", initManifest)
	writeFile(t, manifestPath, customManifest)
	agentsPath := filepath.Join(root, testAgentsFile)
	routerPath := filepath.Join(root, testRouterFile)
	agentsBefore := readFile(t, agentsPath)
	routerBefore := readFile(t, routerPath)

	beforeDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testAdd, testReviewerID, testDryRunFlag, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "dry-run add = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "create "+testAgentDraftPath)
	assert.Contains(t, stdout, "replace "+testManifestFile)
	assert.Equal(t, beforeDry, treeSnapshot(t, root), "dry-run agent add changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testAdd, "Bad Role", testRootFlag, testHarnessDir)
	require.Equal(t, 2, code, "invalid add = exit %d stdout %q stderr %q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, testErrorPrefix)
	assert.Equal(t, beforeDry, treeSnapshot(t, root), "invalid agent add changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testAdd, testReviewerID, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "add = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	draft := readFile(t, filepath.Join(root, testAgentDraftPath))
	assert.Contains(t, draft, "type: Agent")
	assert.Contains(t, draft, "id: "+testReviewerID)
	assert.Contains(t, draft, "status: draft")
	manifest := readFile(t, manifestPath)
	assert.Contains(t, manifest, "path: "+testReviewerMember)
	assert.NotContains(t, manifest, testAgentRoles+"/"+testReviewerMember)
	assert.Equal(t, agentsBefore, readFile(t, agentsPath))
	assert.Equal(t, routerBefore, readFile(t, routerPath))

	beforeCheck := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "check after add = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "Warnings (1)")
	assert.Contains(t, stdout, "[agent.draft]")
	assert.Contains(t, stdout, testAgentDraftPath)
	assert.Contains(t, stdout, testErrorsZero)
	assert.Equal(t, beforeCheck, treeSnapshot(t, root), "check after add changed tree")

	writeFile(t, filepath.Join(root, testAgentAlternate), testAlternateAgentSrc)
	beforeSyncDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testSyncCommand, testDryRunFlag, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "dry-run sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testDryRunText)
	assert.Contains(t, stdout, "replace "+testManifestFile)
	assert.Equal(t, beforeSyncDry, treeSnapshot(t, root), "dry-run agent sync changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testSyncCommand, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	assert.Contains(t, readFile(t, manifestPath), "path: "+testAlternateMember)
	assert.Equal(t, testAlternateAgentSrc, readFile(t, filepath.Join(root, testAgentAlternate)))
	assert.Equal(t, agentsBefore, readFile(t, agentsPath))
	assert.Equal(t, routerBefore, readFile(t, routerPath))

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testAgentCommand, testDelete, testReviewerID, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, testDeleteExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	_, err := os.Lstat(filepath.Join(root, testAgentDraftPath))
	assert.True(t, errors.Is(err, os.ErrNotExist), "delete kept agent source: %v", err)
	_, err = os.Stat(filepath.Join(root, testAgentRoles))
	assert.NoError(t, err, "delete removed container directory")
	manifest = readFile(t, manifestPath)
	assert.NotContains(t, manifest, testReviewerMember)
	assert.Contains(t, manifest, testAlternateMember)
	assert.Equal(t, agentsBefore, readFile(t, agentsPath))
	assert.Equal(t, routerBefore, readFile(t, routerPath))
	beforeFinalCheck := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	require.Equal(t, 0, code, "final check = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testErrorsZero)
	assert.Contains(t, stdout, testWarningsZero)
	assert.Equal(t, beforeFinalCheck, treeSnapshot(t, root), "final check changed tree")
}
