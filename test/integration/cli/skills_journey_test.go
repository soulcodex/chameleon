package cli_test

import (
	"bytes"
	"encoding/json"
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
	skillCLICommand      = "skill"
	skillDeclareCommand  = "declare"
	skillLockCommand     = "lock"
	skillProfileCommand  = "skill-profile"
	skillProfileAdd      = "add"
	skillProfileDelete   = "delete"
	scopeCLICommand      = "scope"
	scopeAdd             = "add"
	scopeDelete          = "delete"
	scopeListCommand     = "list"
	scopeCustomID        = "custom"
	scopeCustomPath      = "custom-root"
	scopeSharedID        = "shared"
	scopeTeamProfile     = "team"
	reviewSkillID        = "review"
	reviewSkillPath      = "review"
	reviewDestination    = "installed/review"
	skillCLIJSONFormat   = mcpJSONFormat
	skillCLISecretMarker = "CLI_SKILL_PAYLOAD_SECRET_MARKER"
	skillCLIProcessHook  = "CLI_PROCESS_SENTINEL"
	skillCLIScriptBody   = "#!/bin/sh\nprintf launched > %s\nexit 99\n"
	skillCLIManifestPath = "chameleon.yaml"
	skillCLILockPath     = "chameleon.skills.lock.json"
	skillCLIAgentsPath   = "AGENTS.md"
	skillCLIRouterPath   = "ROUTER.md"
	skillCLIGitSentinel  = "git"
	skillCLIRestricted   = "restricted"
	skillCLIHome         = "home"
	skillCLIWork         = "work"
	emptyHarnessDir      = "empty-harness"
)

type cliRunResult struct {
	code   int
	stdout string
	stderr string
}

func TestSkillsPublicCLIOfflineJourney(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, mcpTestBinaryName)
	buildCLI(t, binary)
	work := filepath.Join(base, skillCLIWork)
	require.NoError(t, os.Mkdir(work, 0o755))
	restricted := filepath.Join(base, skillCLIRestricted)
	require.NoError(t, os.Mkdir(restricted, 0o755))
	home := filepath.Join(base, skillCLIHome)
	require.NoError(t, os.Mkdir(home, 0o755))
	markerPath := filepath.Join(base, skillCLIProcessHook)
	writeFile(t, filepath.Join(restricted, skillCLIGitSentinel),
		fmt.Sprintf("#!/bin/sh\nprintf launched > %q\nexit 99\n", markerPath))
	require.NoError(t, os.Chmod(filepath.Join(restricted, skillCLIGitSentinel), 0o755))
	var hits int32
	sentinelServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer sentinelServer.Close()
	env := []string{
		"PATH=" + restricted,
		"HOME=" + home,
		"TMPDIR=" + restricted,
		"HTTP_PROXY=" + sentinelServer.URL,
		"HTTPS_PROXY=" + sentinelServer.URL,
		"ALL_PROXY=" + sentinelServer.URL,
	}
	outputs := make([]string, 0)
	run := func(args ...string) cliRunResult {
		t.Helper()
		var stdout, stderr bytes.Buffer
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
		outputs = append(outputs, result.stdout)
		return result
	}

	rootFlag := []string{testRootFlag, testHarnessDir}
	withRoot := func(args ...string) cliRunResult {
		t.Helper()
		return run(append(args, rootFlag...)...)
	}

	initResult := run(testInit, testHarnessDir)
	require.Equal(t, 0, initResult.code, testInitExitFmt, initResult.code, initResult.stdout, initResult.stderr)
	require.Empty(t, initResult.stderr)
	root := filepath.Join(work, testHarnessDir)
	agentsBefore := readFile(t, filepath.Join(root, skillCLIAgentsPath))
	routerBefore := readFile(t, filepath.Join(root, skillCLIRouterPath))
	skillDir := filepath.Join(root, "skills", scopeSharedID, reviewSkillPath)
	skillMD := "---\nname: review\ndescription: CLI fixture\nx-cli-keep: exact\n---\n# Review body\n"
	writeFile(t, filepath.Join(skillDir, skillQuerySkillFileName), skillMD)
	writeFile(t, filepath.Join(skillDir, "docs", "guide.md"), skillCLISecretMarker+"\n")
	writeFile(t, filepath.Join(skillDir, skillQueryBinFolder, "run.sh"), fmt.Sprintf(skillCLIScriptBody, markerPath))
	require.NoError(t, os.Chmod(filepath.Join(skillDir, skillQueryBinFolder, "run.sh"), 0o755))
	payloadBefore := map[string]string{
		"skills/shared/review/SKILL.md":      skillMD,
		"skills/shared/review/docs/guide.md": skillCLISecretMarker + "\n",
		"skills/shared/review/bin/run.sh":    fmt.Sprintf(skillCLIScriptBody, markerPath),
	}

	beforeScope := treeSnapshot(t, root)
	dryScope := withRoot(scopeCLICommand, scopeAdd, scopeCustomID, testPathFlag, scopeCustomPath,
		testDryRunFlag, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, dryScope.code, "dry scope = exit %d stdout %q stderr %q", dryScope.code, dryScope.stdout, dryScope.stderr)
	assert.Equal(t, beforeScope, treeSnapshot(t, root), "dry-run scope add changed tree")
	scopeReport := parseMutationReport(t, dryScope.stdout)
	assert.Equal(t, true, scopeReport["dry_run"])
	assert.Equal(t, []string{"replace " + skillCLIManifestPath}, actionLines(scopeReport["proposed"]))

	scopeResult := withRoot(scopeCLICommand, scopeAdd, scopeCustomID, testPathFlag, scopeCustomPath)
	require.Equal(t, 0, scopeResult.code, "scope add = exit %d stdout %q stderr %q", scopeResult.code, scopeResult.stdout, scopeResult.stderr)
	assert.Contains(t, scopeResult.stdout, testCommitted)
	_, statErr := os.Lstat(filepath.Join(root, "skills", scopeCustomPath))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "scope add created directory: %v", statErr)

	listScopes := withRoot(scopeCLICommand, scopeListCommand, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, listScopes.code, "scope list = exit %d stdout %q stderr %q", listScopes.code, listScopes.stdout, listScopes.stderr)
	var scopeItems []map[string]any
	require.NoError(t, json.Unmarshal([]byte(listScopes.stdout), &scopeItems), "scope list json=%q", listScopes.stdout)
	require.Len(t, scopeItems, 2)
	assert.Equal(t, scopeCustomID, scopeItems[0]["id"])
	assert.Equal(t, scopeCustomPath, scopeItems[0]["path"])
	assert.Equal(t, scopeSharedID, scopeItems[1]["id"])
	assert.Equal(t, scopeSharedID, scopeItems[1]["path"])

	profileResult := withRoot(skillProfileCommand, skillProfileAdd, scopeTeamProfile,
		"--scopes", "shared,custom")
	require.Equal(t, 0, profileResult.code, "profile add = exit %d stdout %q stderr %q", profileResult.code, profileResult.stdout, profileResult.stderr)
	listProfiles := withRoot(skillProfileCommand, scopeListCommand, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, listProfiles.code, "profile list = exit %d stdout %q stderr %q", listProfiles.code, listProfiles.stdout, listProfiles.stderr)
	var profileItems []map[string]any
	require.NoError(t, json.Unmarshal([]byte(listProfiles.stdout), &profileItems), "profile list json=%q", listProfiles.stdout)
	require.Len(t, profileItems, 2)
	assert.Equal(t, "default", profileItems[0]["id"])
	assert.Equal(t, scopeTeamProfile, profileItems[1]["id"])
	assert.Equal(t, []any{"custom", scopeSharedID}, profileItems[1]["scopes"])

	beforeDefaultDelete := treeSnapshot(t, root)
	deleteDefault := withRoot(skillProfileCommand, skillProfileDelete, "default")
	require.Equal(t, 1, deleteDefault.code, "default profile delete = exit %d stdout %q stderr %q", deleteDefault.code, deleteDefault.stdout, deleteDefault.stderr)
	assert.Contains(t, deleteDefault.stdout, "skill.default_profile_delete")
	assert.Equal(t, beforeDefaultDelete, treeSnapshot(t, root), "default profile delete changed tree")

	beforeDeclare := treeSnapshot(t, root)
	dryDeclare := withRoot(skillCLICommand, skillDeclareCommand, reviewSkillID, skillScopeFlag, scopeSharedID,
		testPathFlag, reviewSkillPath, "--destination", reviewDestination,
		testDryRunFlag, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, dryDeclare.code, "dry declare = exit %d stdout %q stderr %q", dryDeclare.code, dryDeclare.stdout, dryDeclare.stderr)
	assert.Equal(t, beforeDeclare, treeSnapshot(t, root), "dry-run declare changed tree")
	dryReport := parseMutationReport(t, dryDeclare.stdout)
	assert.Equal(t, []string{"replace " + skillCLIManifestPath, "replace " + skillCLILockPath}, actionLines(dryReport["proposed"]))

	declareResult := withRoot(skillCLICommand, skillDeclareCommand, reviewSkillID, skillScopeFlag, scopeSharedID,
		testPathFlag, reviewSkillPath, "--destination", reviewDestination,
		testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, declareResult.code, "declare = exit %d stdout %q stderr %q", declareResult.code, declareResult.stdout, declareResult.stderr)
	declareReport := parseMutationReport(t, declareResult.stdout)
	assert.Equal(t, []string{"replace " + skillCLIManifestPath, "replace " + skillCLILockPath}, actionLines(declareReport["committed"]))
	assertPayloadPreserved(t, root, payloadBefore)

	checkResult := withRoot(testCheck, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, checkResult.code, "check = exit %d stdout %q stderr %q", checkResult.code, checkResult.stdout, checkResult.stderr)
	require.Empty(t, checkResult.stderr)
	beforeDoctor := treeSnapshot(t, root)
	doctorResult := withRoot(testDoctorName)
	require.Equal(t, 0, doctorResult.code, "doctor = exit %d stdout %q stderr %q", doctorResult.code, doctorResult.stdout, doctorResult.stderr)
	assert.Equal(t, beforeDoctor, treeSnapshot(t, root), "check or doctor changed tree")

	writeFile(t, filepath.Join(skillDir, "docs", "guide.md"), "drifted "+skillCLISecretMarker+"\n")
	beforeDrift := treeSnapshot(t, root)
	driftCheck := withRoot(testCheck, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, driftCheck.code, "drift check = exit %d stdout %q stderr %q", driftCheck.code, driftCheck.stdout, driftCheck.stderr)
	assert.Contains(t, driftCheck.stdout, "lock.content_drift")
	assert.Contains(t, driftCheck.stdout, "skills/shared/review")
	assert.Equal(t, beforeDrift, treeSnapshot(t, root), "drift check changed tree")
	driftDoctor := withRoot(testDoctorName, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, driftDoctor.code, "drift doctor = exit %d stdout %q stderr %q", driftDoctor.code, driftDoctor.stdout, driftDoctor.stderr)
	assert.Equal(t, beforeDrift, treeSnapshot(t, root), "drift doctor changed tree")

	lockResult := withRoot(skillCLICommand, skillLockCommand, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, lockResult.code, "skill lock = exit %d stdout %q stderr %q", lockResult.code, lockResult.stdout, lockResult.stderr)
	lockReport := parseMutationReport(t, lockResult.stdout)
	assert.Equal(t, []string{"replace " + skillCLILockPath}, actionLines(lockReport["committed"]))
	cleanCheck := withRoot(testCheck, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, cleanCheck.code, "post-relock check = exit %d stdout %q stderr %q", cleanCheck.code, cleanCheck.stdout, cleanCheck.stderr)

	deleteProfile := withRoot(skillProfileCommand, skillProfileDelete, scopeTeamProfile)
	require.Equal(t, 0, deleteProfile.code, "profile delete = exit %d stdout %q stderr %q", deleteProfile.code, deleteProfile.stdout, deleteProfile.stderr)
	assert.Equal(t, skillMD, readFile(t, filepath.Join(skillDir, skillQuerySkillFileName)))
	deleteScope := withRoot(scopeCLICommand, scopeDelete, scopeCustomID)
	require.Equal(t, 0, deleteScope.code, "scope delete = exit %d stdout %q stderr %q", deleteScope.code, deleteScope.stdout, deleteScope.stderr)
	assert.Equal(t, agentsBefore, readFile(t, filepath.Join(root, skillCLIAgentsPath)))
	assert.Equal(t, routerBefore, readFile(t, filepath.Join(root, skillCLIRouterPath)))

	_, statErr = os.Lstat(markerPath)
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "controlled process sentinel launched: %v", statErr)
	assert.Zero(t, atomic.LoadInt32(&hits), "controlled HTTP sentinel received requests")
	forbidden := []string{skillCLISecretMarker, markerPath}
	for _, output := range outputs {
		for _, marker := range forbidden {
			assert.NotContains(t, output, marker, "CLI output leaked payload marker %q", marker)
		}
	}
	assert.True(t, strings.Contains(declareResult.stdout, skillCLIManifestPath))

	beforeInvocation := treeSnapshot(t, root)
	missingPath := run(scopeCLICommand, scopeAdd, scopeCustomID)
	require.Equal(t, 2, missingPath.code, "missing scope path = exit %d stdout %q stderr %q", missingPath.code, missingPath.stdout, missingPath.stderr)
	assert.Empty(t, missingPath.stdout)
	assert.Contains(t, missingPath.stderr, "scope add requires --path")
	assert.Equal(t, beforeInvocation, treeSnapshot(t, root), "invalid invocation changed tree")

	emptyRoot := filepath.Join(work, emptyHarnessDir)
	writeFile(t, filepath.Join(emptyRoot, skillCLIManifestPath),
		"api_version: chameleon.soulcodex.link/v1alpha\nlocations:\n  skills:\n    scopes: {}\n    profiles: {}\n    entries: []\n")
	for _, args := range [][]string{
		{scopeCLICommand, scopeListCommand, testFormatFlag, skillCLIJSONFormat, testRootFlag, emptyHarnessDir},
		{skillProfileCommand, scopeListCommand, testFormatFlag, skillCLIJSONFormat, testRootFlag, emptyHarnessDir},
	} {
		listResult := run(args...)
		require.Equal(t, 0, listResult.code, "empty list = exit %d stdout %q stderr %q", listResult.code, listResult.stdout, listResult.stderr)
		require.Empty(t, listResult.stderr)
		var items []any
		require.NoError(t, json.Unmarshal([]byte(listResult.stdout), &items), "empty list json=%q", listResult.stdout)
		assert.NotNil(t, items, "empty list must be an array")
		assert.Empty(t, items)
	}
}

func parseMutationReport(t *testing.T, raw string) map[string]any {
	t.Helper()
	var report map[string]any
	require.NoError(t, json.Unmarshal([]byte(raw), &report), "mutation report json=%q", raw)
	return report
}

func actionLines(value any) []string {
	items, _ := value.([]any)
	lines := make([]string, 0, len(items))
	for _, item := range items {
		action, ok := item.(map[string]any)
		if !ok {
			continue
		}
		lines = append(lines, fmt.Sprintf("%v %v", action["kind"], action["path"]))
	}
	return lines
}

func assertPayloadPreserved(t *testing.T, root string, payload map[string]string) {
	t.Helper()
	for rel, content := range payload {
		assert.Equal(t, content, readFile(t, filepath.Join(root, filepath.FromSlash(rel))))
	}
}
