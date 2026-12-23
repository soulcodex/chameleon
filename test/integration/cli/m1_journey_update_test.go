package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func m1JourneyUpdateAndRestore(t *testing.T, state *m1JourneyState) {
	t.Helper()
	fixture := state.fixture
	runtime := state.runtime
	manifestPath := state.manifestPath
	lockPath := state.lockPath
	installed := state.installed
	requestsAfterInstall := fixture.requestCount()

	fixture.setBranch(m1CommitB)
	manifestBeforeUpdate := readFile(t, manifestPath)
	lockBeforeUpdate := readFile(t, lockPath)
	treeBeforeCheckUpdates := treeSnapshot(t, runtime.root)
	code, stdout, stderr := runtime.runRoot(skillCLICommand, m1CheckUpdates, m1ScopeFlag, m1SharedScope,
		testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "check-updates exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	var checkUpdates m1UpdateStatus
	require.NoError(t, json.Unmarshal([]byte(stdout), &checkUpdates))
	require.Len(t, checkUpdates.Items, 1)
	assert.Equal(t, m1UpdateItem{
		Scope: m1SharedScope, ID: m1RemoteSkillID, Source: m1RepoURL,
		Current: m1CommitA, Candidate: m1CommitB, Status: m1UpdateAvailable,
	}, checkUpdates.Items[0])
	assert.Greater(t, fixture.requestCount(), requestsAfterInstall)
	checkUpdatesRequests := fixture.requestCount()
	assert.Equal(t, treeBeforeCheckUpdates, treeSnapshot(t, runtime.root))
	assert.Equal(t, manifestBeforeUpdate, readFile(t, manifestPath))
	assert.Equal(t, lockBeforeUpdate, readFile(t, lockPath))

	code, stdout, stderr = runtime.runRoot(skillCLICommand, m1UpdateCommand, m1ScopeFlag, m1SharedScope,
		testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "update exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	updateReport := parseMutationReport(t, stdout)
	assert.Equal(t, false, updateReport["dry_run"])
	assert.Empty(t, updateReport["conflicts"])
	assert.Empty(t, actionLines(updateReport["failed"]))
	assert.Empty(t, actionLines(updateReport["remaining"]))
	committed := actionLines(updateReport["committed"])
	assert.Contains(t, committed, "replace "+m1RemoteTargetRel+"/SKILL.md")
	assert.Contains(t, committed, "replace "+m1RemoteTargetRel+"/"+m1RemoteDataRel)
	assert.Contains(t, committed, "remove "+m1RemoteTargetRel+"/"+m1RemoteLegacyRel)
	assert.Greater(t, fixture.requestCount(), checkUpdatesRequests)
	assert.Equal(t, manifestBeforeUpdate, readFile(t, manifestPath))
	assert.NotEqual(t, lockBeforeUpdate, readFile(t, lockPath))
	assert.NotContains(t, readFile(t, lockPath), m1CommitA)
	assert.Contains(t, readFile(t, lockPath), m1CommitB)
	assert.Equal(t, m1RemoteSkillBBody, readFile(t, filepath.Join(installed, skillQuerySkillFileName)))
	assert.Equal(t, m1RemoteDataB, readFile(t, filepath.Join(installed, m1RemoteDataRel)))
	assert.Equal(t, string(state.script), readFile(t, filepath.Join(installed, m1RemoteToolRel)))
	assert.Equal(t, os.FileMode(0o755), modeAtCLI(t, filepath.Join(installed, m1RemoteToolRel)))
	assert.Equal(t, m1ImportedBody, readFile(t, filepath.Join(state.canonicalImported, skillQuerySkillFileName)))
	_, err := os.Lstat(filepath.Join(installed, m1RemoteLegacyRel))
	assert.True(t, os.IsNotExist(err), "stale owned legacy file survived update: %v", err)

	require.NoError(t, os.RemoveAll(installed))
	manifestBeforeRestore := readFile(t, manifestPath)
	lockBeforeRestore := readFile(t, lockPath)
	refHitsBeforeRestore := fixture.hitCount(m1RefPath)
	updateRequests := fixture.requestCount()
	code, stdout, stderr = runtime.runRoot(skillCLICommand, m1InstallCommand, m1LockedFlag)
	require.Equal(t, 0, code, "locked restore exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	assert.Equal(t, manifestBeforeRestore, readFile(t, manifestPath))
	assert.Equal(t, lockBeforeRestore, readFile(t, lockPath))
	assert.Equal(t, refHitsBeforeRestore, fixture.hitCount(m1RefPath), "locked restore re-resolved branch tip")
	assert.Greater(t, fixture.requestCount(), updateRequests)
	assert.Equal(t, m1RemoteSkillBBody, readFile(t, filepath.Join(installed, skillQuerySkillFileName)))
	assert.Equal(t, m1RemoteDataB, readFile(t, filepath.Join(installed, m1RemoteDataRel)))
	assert.Equal(t, string(state.script), readFile(t, filepath.Join(installed, m1RemoteToolRel)))
	assert.Equal(t, os.FileMode(0o755), modeAtCLI(t, filepath.Join(installed, m1RemoteToolRel)))
	_, err = os.Lstat(filepath.Join(installed, m1RemoteLegacyRel))
	assert.True(t, os.IsNotExist(err), "locked restore recreated stale legacy payload: %v", err)
	state.networkRequestsDone = fixture.requestCount()
	code, stdout, stderr = runtime.runRoot(testCheck, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "post-restore check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
	assert.Contains(t, stdout, mcpWarningsZeroJSON)
}
