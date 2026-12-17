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
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	mcpCommand            = "mcp"
	mcpEnableCommand      = "enable"
	mcpListCommand        = "list"
	mcpFileFlag           = "--file"
	mcpJSONFormat         = "json"
	mcpTokenEnvName       = "MCP_SYNTHETIC_TOKEN"
	mcpTokenValue         = "SYNTHETIC_MCP_TOKEN_VALUE_MARKER"
	mcpLiteralMarker      = "literal-safe-marker"
	mcpTraceMarker        = "trace-safe-marker"
	mcpPrefixMarker       = "Bearer "
	mcpConflictHeading    = "Conflicts ("
	mcpErrorsZeroJSON     = "\"errors\": []"
	mcpWarningsZeroJSON   = "\"warnings\": []"
	mcpEnvironmentCode    = "mcp.environment_missing"
	mcpManifestReplace    = "replace " + testManifestFile
	mcpLocalImport        = "imports/local.yaml"
	mcpRemoteImport       = "imports/remote.yaml"
	mcpLocalID            = "local"
	mcpRemoteID           = "remote"
	mcpProcessSentinel    = "PROCESS_LAUNCHED_SENTINEL"
	mcpProcessSentinelMsg = "process sentinel was launched: %v"
	mcpRequestSentinelMsg = "HTTP/schema sentinel received requests"
	mcpScriptName         = "mcp-server-sentinel.sh"
	mcpAgentsFile         = "AGENTS.md"
	mcpHTTPStatusNoBody   = http.StatusNoContent
	mcpExitFindings       = 1
	mcpExitSuccess        = 0
	mcpTestBinaryName     = "chameleon-test"
	mcpRestrictedDirName  = "restricted-path"
	mcpWorkDirName        = "work"
)

func TestMCPDeclarationsPublicCLIJourney(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, mcpTestBinaryName)
	buildCLI(t, binary)
	work := filepath.Join(base, mcpWorkDirName)
	require.NoError(t, os.Mkdir(work, 0o755))
	restricted := filepath.Join(base, mcpRestrictedDirName)
	require.NoError(t, os.Mkdir(restricted, 0o755))
	home := t.TempDir()
	envBase := []string{"PATH=" + restricted, "HOME=" + home, "TMPDIR=" + restricted}
	var hits int32
	sentinelServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&hits, 1)
		writer.WriteHeader(mcpHTTPStatusNoBody)
	}))
	defer sentinelServer.Close()
	processSentinel := filepath.Join(base, mcpProcessSentinel)
	scriptPath := filepath.Join(base, mcpScriptName)
	writeFile(t, scriptPath, fmt.Sprintf("#!/bin/sh\nprintf launched > %q\nexit 99\n", processSentinel))
	require.NoError(t, os.Chmod(scriptPath, 0o755))
	runWithEnv := func(extraEnv []string, args ...string) (int, string, string) {
		t.Helper()
		var stdout, stderr bytes.Buffer
		command := exec.Command(binary, args...)
		command.Dir = work
		command.Env = append(append([]string(nil), envBase...), extraEnv...)
		command.Stdout = &stdout
		command.Stderr = &stderr
		err := command.Run()
		if err == nil {
			return mcpExitSuccess, stdout.String(), stderr.String()
		}
		var exitErr *exec.ExitError
		require.True(t, errors.As(err, &exitErr), testRunArgsFormat, args, err)
		return exitErr.ExitCode(), stdout.String(), stderr.String()
	}
	runBase := func(args ...string) (int, string, string) {
		t.Helper()
		return runWithEnv(nil, args...)
	}
	code, stdout, stderr := runBase(testInit, testHarnessDir)
	require.Equal(t, mcpExitSuccess, code, testInitExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)
	require.Contains(t, stdout, testCommitted)
	root := filepath.Join(work, testHarnessDir)
	manifestPath := filepath.Join(root, testManifestFile)
	agentsPath := filepath.Join(root, mcpAgentsFile)
	routerPath := filepath.Join(root, testRouterFile)
	agentsBefore := readFile(t, agentsPath)
	routerBefore := readFile(t, routerPath)
	localImport := fmt.Sprintf("# yaml-language-server: $schema=%s/mcp-server.schema.json\n"+
		"transport: stdio\nenabled: true\ncommand: [%q, \"--stdio\"]\ncwd: .\n"+
		"environment:\n  SAFE_LEVEL: {literal: %s}\n",
		sentinelServer.URL, scriptPath, mcpLiteralMarker)
	remoteImport := fmt.Sprintf("transport: streamable-http\nurl: %s/mcp\n"+
		"headers:\n  X-Trace: {literal: %s}\n"+
		"auth:\n  mode: headers\n  headers:\n"+
		"    Authorization: {env: %s, prefix: %q}\n",
		sentinelServer.URL, mcpTraceMarker, mcpTokenEnvName, mcpPrefixMarker)
	localPath := filepath.Join(root, filepath.FromSlash(mcpLocalImport))
	remotePath := filepath.Join(root, filepath.FromSlash(mcpRemoteImport))
	writeFile(t, localPath, localImport)
	writeFile(t, remotePath, remoteImport)

	code, stdout, stderr = runBase(mcpCommand, testAdd, mcpLocalID,
		mcpFileFlag, mcpLocalImport, testRootFlag, testHarnessDir)
	require.Equal(t, mcpExitSuccess, code, "add local = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	assert.Contains(t, stdout, mcpManifestReplace)
	code, stdout, stderr = runBase(mcpCommand, testAdd, mcpRemoteID,
		mcpFileFlag, mcpRemoteImport, testRootFlag, testHarnessDir)
	require.Equal(t, mcpExitSuccess, code, "add remote = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	{
		_, statErr := os.Lstat(processSentinel)
		assert.True(t, errors.Is(statErr, os.ErrNotExist), mcpProcessSentinelMsg, statErr)
		assert.Zero(t, atomic.LoadInt32(&hits), mcpRequestSentinelMsg)
	}
	assert.Equal(t, localImport, readFile(t, localPath), "add rewrote imported declaration files")
	assert.Equal(t, remoteImport, readFile(t, remotePath), "add rewrote imported declaration files")
	assert.Equal(t, agentsBefore, readFile(t, agentsPath), "MCP add changed AGENTS.md or ROUTER.md")
	assert.Equal(t, routerBefore, readFile(t, routerPath), "MCP add changed AGENTS.md or ROUTER.md")

	listOutput := func() []map[string]any {
		t.Helper()
		code, stdout, stderr := runBase(mcpCommand, mcpListCommand, testRootFlag, testHarnessDir, testFormatFlag, mcpJSONFormat)
		require.Equal(t, mcpExitSuccess, code, "list = exit %d stdout %q stderr %q", code, stdout, stderr)
		require.Empty(t, stderr)
		for _, forbidden := range []string{
			sentinelServer.URL, scriptPath, mcpLiteralMarker, mcpTraceMarker, mcpPrefixMarker,
			mcpTokenEnvName, mcpTokenValue, mcpLocalImport, mcpRemoteImport,
		} {
			assert.NotContains(t, stdout, forbidden, "list output leaked %q", forbidden)
		}
		var items []map[string]any
		require.NoError(t, json.Unmarshal([]byte(stdout), &items), "list json invalid output=%q", stdout)
		return items
	}
	items := listOutput()
	require.Len(t, items, 2)
	assert.Equal(t, mcpLocalID, items[0]["id"])
	assert.Equal(t, "stdio", items[0]["transport"])
	assert.Equal(t, false, items[0]["enabled"])
	assert.Equal(t, mcpRemoteID, items[1]["id"])
	assert.Equal(t, "streamable-http", items[1]["transport"])
	assert.Equal(t, false, items[1]["enabled"])
	for _, item := range items {
		assert.Len(t, item, 3, "list summary has unsafe fields: %#v", item)
	}

	code, stdout, stderr = runBase(mcpCommand, mcpEnableCommand, mcpLocalID, testRootFlag, testHarnessDir)
	require.Equal(t, mcpExitSuccess, code, "enable local = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	beforeFailedEnable := treeSnapshot(t, root)
	code, stdout, stderr = runBase(mcpCommand, mcpEnableCommand, mcpRemoteID, testRootFlag, testHarnessDir)
	require.Equal(t, mcpExitFindings, code, "enable missing env = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, mcpConflictHeading)
	assert.Contains(t, stdout, mcpEnvironmentCode)
	assert.Equal(t, beforeFailedEnable, treeSnapshot(t, root), "missing-env enable changed tree")
	{
		_, statErr := os.Lstat(processSentinel)
		assert.True(t, errors.Is(statErr, os.ErrNotExist), mcpProcessSentinelMsg, statErr)
		assert.Zero(t, atomic.LoadInt32(&hits), mcpRequestSentinelMsg)
	}

	code, stdout, stderr = runWithEnv([]string{mcpTokenEnvName + "=" + mcpTokenValue},
		mcpCommand, mcpEnableCommand, mcpRemoteID, testRootFlag, testHarnessDir)
	require.Equal(t, mcpExitSuccess, code, "enable remote = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)

	code, stdout, stderr = runBase(testCheck, testRootFlag, testHarnessDir, testFormatFlag, mcpJSONFormat)
	require.Equal(t, mcpExitFindings, code, "check missing env = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, mcpEnvironmentCode)
	code, configuredOut, checkErr := runWithEnv([]string{mcpTokenEnvName + "=" + mcpTokenValue},
		testCheck, testRootFlag, testHarnessDir, testFormatFlag, mcpJSONFormat)
	require.Equal(t, mcpExitSuccess, code, "configured check = exit %d output=%q stderr=%q", code, configuredOut, checkErr)
	require.Empty(t, checkErr)
	assert.Contains(t, configuredOut, mcpErrorsZeroJSON)
	assert.Contains(t, configuredOut, mcpWarningsZeroJSON)
	for _, forbidden := range []string{
		mcpTokenValue, mcpLiteralMarker, mcpTraceMarker, sentinelServer.URL, scriptPath,
	} {
		assert.NotContains(t, configuredOut, forbidden, "check output leaked %q", forbidden)
	}
	items = listOutput()
	require.Len(t, items, 2)
	assert.Equal(t, true, items[0]["enabled"])
	assert.Equal(t, true, items[1]["enabled"])
	{
		_, statErr := os.Lstat(processSentinel)
		assert.True(t, errors.Is(statErr, os.ErrNotExist), mcpProcessSentinelMsg, statErr)
		assert.Zero(t, atomic.LoadInt32(&hits), mcpRequestSentinelMsg)
	}
	assert.Equal(t, localImport, readFile(t, localPath), "MCP operations rewrote imported declaration files")
	assert.Equal(t, remoteImport, readFile(t, remotePath), "MCP operations rewrote imported declaration files")
	assert.NotEmpty(t, readFile(t, manifestPath), "manifest missing after MCP journey")
	assert.Equal(t, agentsBefore, readFile(t, agentsPath), "MCP journey changed AGENTS.md or ROUTER.md")
	assert.Equal(t, routerBefore, readFile(t, routerPath), "MCP journey changed AGENTS.md or ROUTER.md")
}
