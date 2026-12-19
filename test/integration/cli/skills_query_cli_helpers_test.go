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
	skillQueryMarkerPath           = "skill-query-work"
	skillQueryRestrictedPath       = "skill-query-restricted"
	skillQueryHomePath             = "skill-query-home"
	skillQueryBinaryName           = "chameleon-skill-query"
	skillQueryProcessSentinel      = "CLI_QUERY_PROCESS_SENTINEL"
	skillQueryProcessScript        = "git"
	skillQueryPayloadMarker        = "CLI_QUERY_PAYLOAD_SECRET_MARKER"
	skillQueryDescription          = "CLI query fixture"
	skillQueryTokenEnv             = "QUERY_SKILL_TOKEN"
	skillQueryTokenValue           = "CLI_QUERY_TOKEN_VALUE_MARKER"
	skillQueryRepository           = "https://github.com/acme/skills.git"
	skillQueryManifestMode         = 0o640
	skillQueryReviewCommand        = "shared/review"
	skillQueryMissingCommand       = "shared/missing"
	skillQueryAbsentCommand        = "shared/absent"
	skillQueryReviewID             = "review"
	skillQueryMissingID            = "missing"
	skillQueryListCommand          = "list"
	skillQueryInspectCommand       = "inspect"
	skillQueryEnableCommand        = "enable"
	skillQueryDisableCommand       = "disable"
	skillQueryLockEntryMissingCode = "lock.entry_missing"
	skillQueryEntryMissingCode     = "skill.entry_missing"
	skillQueryStatusMissing        = "missing"
	skillQueryStatusUnlocked       = "unlocked"
	skillQueryStatusCurrent        = "current"
	skillQuerySkillsFolder         = "skills"
	skillQueryDocsFolder           = "docs"
	skillQueryGuideFile            = "guide.md"
	skillQueryBinFolder            = "bin"
	skillQueryScriptFile           = "run.sh"
	skillQuerySkillFileName        = "SKILL.md"
	skillQueryReviewManifest       = `# keep CLI query comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
    profiles:
      default: {scopes: [shared]}
    entries:
      - id: review
        scope: shared
        enabled: true
        source: {type: local, path: review}
      - id: missing
        scope: shared
        enabled: false
        source: {type: local, path: missing}
mcp:
  servers: []
`
	skillQueryRemoteEntry = `      - id: remote
        scope: shared
        enabled: true
        source:
          type: git
          repository: ` + skillQueryRepository + `
          skill_path: skills/remote
          ref: refs/heads/main
          token_env: ` + skillQueryTokenEnv + `
`
)

type skillQueryDiagnostic struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	Message  string `json:"message"`
	Fix      string `json:"fix"`
}

type skillQueryListOutput struct {
	Entries  []map[string]any       `json:"entries"`
	Errors   []skillQueryDiagnostic `json:"errors"`
	Warnings []skillQueryDiagnostic `json:"warnings"`
}

type skillQueryInspectOutput struct {
	Entry     map[string]any         `json:"entry"`
	Resources []map[string]any       `json:"resources"`
	Errors    []skillQueryDiagnostic `json:"errors"`
	Warnings  []skillQueryDiagnostic `json:"warnings"`
}

type skillQueryHarness struct {
	t               *testing.T
	binary          string
	work            string
	rootPath        string
	manifestPath    string
	lockPath        string
	processSentinel string
	env             []string
	outputs         []string
	server          *httptest.Server
	hits            int32
	beforeQueries   map[string]string
	lockBefore      string
	manifestBefore  string
}

func newSkillQueryHarness(t *testing.T) *skillQueryHarness {
	t.Helper()
	base := t.TempDir()
	h := &skillQueryHarness{t: t, binary: filepath.Join(base, skillQueryBinaryName), work: filepath.Join(base, skillQueryMarkerPath)}
	buildCLI(t, h.binary)
	require.NoError(t, os.Mkdir(h.work, 0o755))
	restricted := filepath.Join(base, skillQueryRestrictedPath)
	require.NoError(t, os.Mkdir(restricted, 0o755))
	home := filepath.Join(base, skillQueryHomePath)
	require.NoError(t, os.Mkdir(home, 0o755))
	h.processSentinel = filepath.Join(base, skillQueryProcessSentinel)
	scriptPath := filepath.Join(restricted, skillQueryProcessScript)
	writeFile(t, scriptPath, fmt.Sprintf(skillCLIScriptBody, h.processSentinel))
	require.NoError(t, os.Chmod(scriptPath, 0o755))
	h.server = httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&h.hits, 1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(h.server.Close)
	h.env = []string{
		"PATH=" + restricted, "HOME=" + home, "TMPDIR=" + restricted,
		"HTTP_PROXY=" + h.server.URL, "HTTPS_PROXY=" + h.server.URL, "ALL_PROXY=" + h.server.URL,
		skillQueryTokenEnv + "=" + skillQueryTokenValue,
	}
	h.rootPath = filepath.Join(h.work, testHarnessDir)
	h.manifestPath = filepath.Join(h.rootPath, testManifestFile)
	h.lockPath = filepath.Join(h.rootPath, skillCLILockPath)
	writeFile(t, h.manifestPath, skillQueryReviewManifest)
	require.NoError(t, os.Chmod(h.manifestPath, skillQueryManifestMode))
	reviewDir := filepath.Join(h.rootPath, skillQuerySkillsFolder, scopeSharedID, skillQueryReviewID)
	writeFile(t, filepath.Join(reviewDir, skillQuerySkillFileName),
		"---\nname: review\ndescription: "+skillQueryDescription+"\n---\n# Review\n"+skillQueryPayloadMarker+"\n")
	writeFile(t, filepath.Join(reviewDir, skillQueryDocsFolder, skillQueryGuideFile), "# Guide\n")
	scriptPayload := filepath.Join(reviewDir, skillQueryBinFolder, skillQueryScriptFile)
	writeFile(t, scriptPayload, fmt.Sprintf(skillCLIScriptBody, h.processSentinel))
	require.NoError(t, os.Chmod(scriptPayload, 0o755))
	writeFile(t, filepath.Join(h.rootPath, skillQuerySkillsFolder, scopeSharedID, skillQueryMissingID, skillQuerySkillFileName),
		"---\nname: missing\ndescription: Missing fixture\n---\n# Missing\n")
	lockResult := h.run(skillCLICommand, skillLockCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, lockResult.code, "lock exit=%d stdout=%q stderr=%q", lockResult.code, lockResult.stdout, lockResult.stderr)
	require.Empty(t, lockResult.stderr)
	require.NoError(t, os.RemoveAll(filepath.Join(h.rootPath, skillQuerySkillsFolder, scopeSharedID, skillQueryMissingID)))
	updated := strings.Replace(readFile(t, h.manifestPath), "mcp:\n", skillQueryRemoteEntry+"mcp:\n", 1)
	require.NotEqual(t, readFile(t, h.manifestPath), updated)
	require.NoError(t, os.WriteFile(h.manifestPath, []byte(updated), skillQueryManifestMode))
	h.beforeQueries = treeSnapshot(t, h.rootPath)
	h.lockBefore = readFile(t, h.lockPath)
	h.manifestBefore = readFile(t, h.manifestPath)
	return h
}

func (h *skillQueryHarness) run(args ...string) cliRunResult {
	h.t.Helper()
	var stdout, stderr strings.Builder
	command := exec.Command(h.binary, args...)
	command.Dir = h.work
	command.Env = h.env
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	result := cliRunResult{stdout: stdout.String(), stderr: stderr.String()}
	if err == nil {
		result.code = 0
	} else {
		var exitErr *exec.ExitError
		require.True(h.t, errors.As(err, &exitErr), testRunArgsFormat, args, err)
		result.code = exitErr.ExitCode()
	}
	h.outputs = append(h.outputs, result.stdout, result.stderr)
	return result
}

func (h *skillQueryHarness) assertOfflineSentinels() {
	h.t.Helper()
	_, err := os.Lstat(h.processSentinel)
	assert.True(h.t, errors.Is(err, os.ErrNotExist), "controlled process sentinel launched: %v", err)
	assert.Zero(h.t, atomic.LoadInt32(&h.hits), "controlled HTTP sentinel received requests")
	for _, output := range h.outputs {
		for _, forbidden := range []string{
			skillQueryPayloadMarker, skillQueryDescription, skillQueryTokenValue,
			skillQueryProcessSentinel, h.server.URL, skillQueryTokenEnv,
		} {
			assert.NotContains(h.t, output, forbidden, "CLI output leaked %q", forbidden)
		}
	}
}

func assertSameCLITreeExcept(t *testing.T, before, after map[string]string, excluded ...string) {
	t.Helper()
	skip := make(map[string]bool, len(excluded))
	for _, path := range excluded {
		skip[path] = true
	}
	require.Len(t, after, len(before))
	for path, value := range before {
		if skip[path] {
			continue
		}
		assert.Equal(t, value, after[path], "CLI mutation changed tree path %s", path)
	}
}
