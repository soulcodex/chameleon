package cli_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	organizeWorkDir          = "organize-work"
	organizeRestrictedDir    = "organize-restricted"
	organizeHomeDir          = "organize-home"
	organizeBinaryName       = "chameleon-organize"
	organizeProcessSentinel  = "CLI_ORGANIZE_PROCESS_SENTINEL"
	organizeScriptName       = "git"
	organizePayloadMarker    = "CLI_ORGANIZE_PAYLOAD_SECRET_MARKER"
	organizeTokenValue       = "CLI_ORGANIZE_TOKEN_VALUE_MARKER"
	organizeManifestPath     = "team-skills"
	organizeStateRoot        = "state-root"
	organizeMoveCommand      = "move"
	organizeSyncCommand      = "sync"
	organizeWorkProfile      = "work"
	organizeMoveKey          = "shared/review"
	organizeMovedKey         = "work/review"
	organizeScopeFlag        = "--scope"
	organizeProfileFlag      = "--profile"
	organizeOldTree          = "team-skills/shared-root/review"
	organizeNewTree          = "team-skills/work-root/moved/review"
	organizeStagedSkill      = "state-root/skill-profiles/work/skills/review"
	organizeReceiptPath      = "state-root/skill-profiles/work/skills-owned.json"
	organizeMovedPath        = "moved/review"
	organizeScriptTemplate   = "#!/bin/sh\nprintf launched > %q\nexit 99\n"
	organizeCommittedZero    = "Committed (0):"
	organizeProcessMsg       = "controlled process sentinel launched: %v"
	organizeHTTPSentinelMsg  = "controlled HTTP sentinel received requests"
	organizeManifestMode     = 0o640
	organizeManifestTemplate = `# keep organize CLI comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: team-skills
    default_profile: work
    scopes:
      shared: {path: shared-root}
      work: {path: work-root}
    profiles:
      work: {scopes: [shared, work]}
    entries:
      - id: review
        scope: shared
        enabled: true
        source: {type: local, path: review}
  state:
    folder: state-root
mcp:
  servers: []
`
)

func TestSkillsMoveAndSyncPublicCLIOfflineJourney(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, organizeBinaryName)
	buildCLI(t, binary)
	work := filepath.Join(base, organizeWorkDir)
	require.NoError(t, os.Mkdir(work, 0o755))
	restricted := filepath.Join(base, organizeRestrictedDir)
	require.NoError(t, os.Mkdir(restricted, 0o755))
	home := filepath.Join(base, organizeHomeDir)
	require.NoError(t, os.Mkdir(home, 0o755))
	processSentinel := filepath.Join(base, organizeProcessSentinel)
	writeFile(t, filepath.Join(restricted, organizeScriptName),
		fmt.Sprintf(organizeScriptTemplate, processSentinel))
	require.NoError(t, os.Chmod(filepath.Join(restricted, organizeScriptName), 0o755))
	var hits int32
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	env := []string{
		"PATH=" + restricted, "HOME=" + home, "TMPDIR=" + restricted,
		"HTTP_PROXY=" + server.URL, "HTTPS_PROXY=" + server.URL, "ALL_PROXY=" + server.URL,
		"ORGANIZE_CREDENTIAL_TOKEN=" + organizeTokenValue,
	}
	outputs := make([]string, 0)
	run := func(args ...string) cliRunResult {
		t.Helper()
		var stdout, stderr strings.Builder
		command := exec.Command(binary, args...)
		command.Dir = work
		command.Env = env
		command.Stdout = &stdout
		command.Stderr = &stderr
		err := command.Run()
		result := cliRunResult{stdout: stdout.String(), stderr: stderr.String()}
		if err == nil {
			result.code = 0
		} else {
			var exitErr *exec.ExitError
			require.True(t, errors.As(err, &exitErr), testRunArgsFormat, args, err)
			result.code = exitErr.ExitCode()
		}
		outputs = append(outputs, result.stdout, result.stderr)
		return result
	}
	rootPath := filepath.Join(work, testHarnessDir)
	manifestPath := filepath.Join(rootPath, testManifestFile)
	scriptPath := filepath.Join(rootPath, filepath.FromSlash(organizeOldTree), skillQueryBinFolder, skillQueryScriptFile)
	writeFile(t, manifestPath, organizeManifestTemplate)
	require.NoError(t, os.Chmod(manifestPath, organizeManifestMode))
	writeFile(t, filepath.Join(rootPath, filepath.FromSlash(organizeOldTree), skillQuerySkillFileName),
		"---\nname: review\ndescription: Organize fixture\n---\n# Review\n"+organizePayloadMarker+"\n")
	writeFile(t, scriptPath, fmt.Sprintf(organizeScriptTemplate, processSentinel))
	require.NoError(t, os.Chmod(scriptPath, 0o755))
	lockResult := run(skillCLICommand, skillLockCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, lockResult.code, "lock exit=%d stdout=%q stderr=%q", lockResult.code, lockResult.stdout, lockResult.stderr)
	require.Empty(t, lockResult.stderr)
	beforeMove := treeSnapshot(t, rootPath)
	manifestBeforeMove := readFile(t, manifestPath)

	dryMove := run(skillCLICommand, organizeMoveCommand, organizeMoveKey, organizeScopeFlag, organizeWorkProfile,
		testPathFlag, organizeMovedPath, testDryRunFlag, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, dryMove.code, "dry move exit=%d stdout=%q stderr=%q", dryMove.code, dryMove.stdout, dryMove.stderr)
	require.Empty(t, dryMove.stderr)
	dryMoveReport := parseMutationReport(t, dryMove.stdout)
	dryMoveActions := organizeActions(t, dryMoveReport["proposed"])
	assert.Equal(t, []string{
		"directory " + organizeManifestPath + "/work-root",
		"directory " + organizeManifestPath + "/work-root/moved",
		"rename " + organizeOldTree + " -> " + organizeNewTree,
		"replace " + testManifestFile,
		"replace " + skillCLILockPath,
	}, dryMoveActions)
	assert.Equal(t, beforeMove, treeSnapshot(t, rootPath), "dry move changed tree")

	moveResult := run(skillCLICommand, organizeMoveCommand, organizeMoveKey, organizeScopeFlag, organizeWorkProfile,
		testPathFlag, organizeMovedPath, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, moveResult.code, "move exit=%d stdout=%q stderr=%q", moveResult.code, moveResult.stdout, moveResult.stderr)
	require.Empty(t, moveResult.stderr)
	moveReport := parseMutationReport(t, moveResult.stdout)
	assert.Equal(t, dryMoveActions, organizeActions(t, moveReport["committed"]))
	assert.NotEqual(t, manifestBeforeMove, readFile(t, manifestPath))
	assert.Contains(t, readFile(t, manifestPath), "# keep organize CLI comment")
	assert.Equal(t, organizePayloadMarker+"\n", organizeReadPayloadTail(t, filepath.Join(rootPath, filepath.FromSlash(organizeNewTree), skillQuerySkillFileName)))
	_, statErr := os.Lstat(filepath.Join(rootPath, filepath.FromSlash(organizeOldTree)))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "old skill tree remains: %v", statErr)
	afterMove := treeSnapshot(t, rootPath)
	manifestAfterMove := readFile(t, manifestPath)
	lockAfterMove := readFile(t, filepath.Join(rootPath, skillCLILockPath))

	repeatMove := run(skillCLICommand, organizeMoveCommand, organizeMovedKey, organizeScopeFlag, organizeWorkProfile,
		testPathFlag, organizeMovedPath, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, repeatMove.code, "repeat move exit=%d stdout=%q stderr=%q", repeatMove.code, repeatMove.stdout, repeatMove.stderr)
	repeatMoveReport := parseMutationReport(t, repeatMove.stdout)
	assert.Empty(t, organizeActions(t, repeatMoveReport["proposed"]))
	assert.Empty(t, organizeActions(t, repeatMoveReport["committed"]))
	assert.Equal(t, afterMove, treeSnapshot(t, rootPath), "repeat move changed tree")

	drySync := run(skillCLICommand, organizeSyncCommand, organizeProfileFlag, organizeWorkProfile, testDryRunFlag,
		testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, drySync.code, "dry sync exit=%d stdout=%q stderr=%q", drySync.code, drySync.stdout, drySync.stderr)
	require.Empty(t, drySync.stderr)
	drySyncReport := parseMutationReport(t, drySync.stdout)
	drySyncActions := organizeActions(t, drySyncReport["proposed"])
	require.NotEmpty(t, drySyncActions)
	assert.Equal(t, "create "+organizeReceiptPath, drySyncActions[len(drySyncActions)-1])
	assert.Equal(t, afterMove, treeSnapshot(t, rootPath), "dry sync changed tree")

	syncResult := run(skillCLICommand, organizeSyncCommand, organizeProfileFlag, organizeWorkProfile,
		testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, syncResult.code, "sync exit=%d stdout=%q stderr=%q", syncResult.code, syncResult.stdout, syncResult.stderr)
	require.Empty(t, syncResult.stderr)
	syncReport := parseMutationReport(t, syncResult.stdout)
	assert.Equal(t, drySyncActions, organizeActions(t, syncReport["committed"]))
	assert.Empty(t, organizeActions(t, syncReport["failed"]))
	assert.Empty(t, organizeActions(t, syncReport["remaining"]))
	assert.Equal(t, organizePayloadMarker+"\n", organizeReadPayloadTail(t, filepath.Join(rootPath, filepath.FromSlash(organizeStagedSkill), skillQuerySkillFileName)))
	stagedInfo, infoErr := os.Lstat(filepath.Join(rootPath, filepath.FromSlash(organizeStagedSkill), skillQueryBinFolder, skillQueryScriptFile))
	require.NoError(t, infoErr)
	assert.Equal(t, os.FileMode(0o755), stagedInfo.Mode().Perm())
	assert.Equal(t, manifestAfterMove, readFile(t, manifestPath))
	assert.Equal(t, lockAfterMove, readFile(t, filepath.Join(rootPath, skillCLILockPath)))
	assert.Equal(t, os.FileMode(organizeManifestMode), modeAtCLI(t, manifestPath))
	_, statErr = os.Lstat(filepath.Join(rootPath, organizeStateRoot))
	assert.NoError(t, statErr)
	afterSync := treeSnapshot(t, rootPath)

	noopSync := run(skillCLICommand, organizeSyncCommand, organizeProfileFlag, organizeWorkProfile,
		testRootFlag, testHarnessDir, testFormatFlag, diTextFormat)
	require.Equal(t, 0, noopSync.code, "no-op sync exit=%d stdout=%q stderr=%q", noopSync.code, noopSync.stdout, noopSync.stderr)
	require.Empty(t, noopSync.stderr)
	assert.Contains(t, noopSync.stdout, "Proposed (0):")
	assert.Contains(t, noopSync.stdout, organizeCommittedZero)
	assert.Equal(t, afterSync, treeSnapshot(t, rootPath), "no-op sync changed tree")

	badScope := run(skillCLICommand, organizeMoveCommand, organizeMovedKey, organizeScopeFlag, "absent",
		testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, badScope.code, "bad scope exit=%d stdout=%q stderr=%q", badScope.code, badScope.stdout, badScope.stderr)
	require.Empty(t, badScope.stderr)
	assert.Contains(t, badScope.stdout, "skill.scope_missing")
	assert.Equal(t, afterSync, treeSnapshot(t, rootPath), "conflict move changed tree")

	missingScope := run(skillCLICommand, organizeMoveCommand, organizeMovedKey, testRootFlag, testHarnessDir)
	require.Equal(t, 2, missingScope.code, "missing scope exit=%d stdout=%q stderr=%q", missingScope.code, missingScope.stdout, missingScope.stderr)
	assert.Empty(t, missingScope.stdout)
	assert.Contains(t, missingScope.stderr, testErrorPrefix)
	badProfile := run(skillCLICommand, organizeSyncCommand, organizeProfileFlag, "Bad", testRootFlag, testHarnessDir)
	require.Equal(t, 2, badProfile.code, "bad profile exit=%d stdout=%q stderr=%q", badProfile.code, badProfile.stdout, badProfile.stderr)
	assert.Empty(t, badProfile.stdout)
	assert.Contains(t, badProfile.stderr, testErrorPrefix)
	badRoot := run(skillCLICommand, organizeSyncCommand, testRootFlag, "absent-root")
	require.Equal(t, 2, badRoot.code, "bad root exit=%d stdout=%q stderr=%q", badRoot.code, badRoot.stdout, badRoot.stderr)
	assert.Empty(t, badRoot.stdout)
	assert.Contains(t, badRoot.stderr, testErrorPrefix)

	_, statErr = os.Lstat(processSentinel)
	assert.True(t, errors.Is(statErr, os.ErrNotExist), organizeProcessMsg, statErr)
	assert.Zero(t, atomic.LoadInt32(&hits), organizeHTTPSentinelMsg)
	for _, output := range outputs {
		for _, forbidden := range []string{
			organizePayloadMarker, organizeTokenValue, organizeProcessSentinel, server.URL,
		} {
			assert.NotContains(t, output, forbidden, "CLI output leaked %q", forbidden)
		}
	}
}

func organizeActions(t *testing.T, raw any) []string {
	t.Helper()
	items, ok := raw.([]any)
	require.True(t, ok, "actions shape %#v", raw)
	result := make([]string, 0, len(items))
	for _, item := range items {
		action, ok := item.(map[string]any)
		require.True(t, ok, "action shape %#v", item)
		line := fmt.Sprintf("%v %v", action["kind"], action["path"])
		if target, exists := action["target"]; exists {
			line += " -> " + fmt.Sprintf("%v", target)
		}
		result = append(result, line)
	}
	return result
}

func organizeReadPayloadTail(t *testing.T, path string) string {
	t.Helper()
	data := readFile(t, path)
	lines := strings.Split(strings.TrimSpace(data), "\n")
	require.NotEmpty(t, lines)
	return lines[len(lines)-1] + "\n"
}

func modeAtCLI(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	require.NoError(t, err)
	return info.Mode().Perm()
}
