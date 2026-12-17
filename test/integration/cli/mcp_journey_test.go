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
)

const (
	mcpCommand           = "mcp"
	mcpEnableCommand     = "enable"
	mcpListCommand       = "list"
	mcpFileFlag          = "--file"
	mcpJSONFormat        = "json"
	mcpTokenEnvName      = "MCP_SYNTHETIC_TOKEN"
	mcpTokenValue        = "SYNTHETIC_MCP_TOKEN_VALUE_MARKER"
	mcpLiteralMarker     = "literal-safe-marker"
	mcpTraceMarker       = "trace-safe-marker"
	mcpPrefixMarker      = "Bearer "
	mcpConflictHeading   = "Conflicts ("
	mcpErrorsZeroJSON    = "\"errors\": []"
	mcpWarningsZeroJSON  = "\"warnings\": []"
	mcpEnvironmentCode   = "mcp.environment_missing"
	mcpManifestReplace   = "replace " + testManifestFile
	mcpLocalImport       = "imports/local.yaml"
	mcpRemoteImport      = "imports/remote.yaml"
	mcpLocalID           = "local"
	mcpRemoteID          = "remote"
	mcpProcessSentinel   = "PROCESS_LAUNCHED_SENTINEL"
	mcpScriptName        = "mcp-server-sentinel.sh"
	mcpAgentsFile        = "AGENTS.md"
	mcpHTTPStatusNoBody  = http.StatusNoContent
	mcpExitFindings      = 1
	mcpExitSuccess       = 0
	mcpTestBinaryName    = "chameleon-test"
	mcpRestrictedDirName = "restricted-path"
	mcpWorkDirName       = "work"
)

func TestMCPDeclarationsPublicCLIJourney(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, mcpTestBinaryName)
	buildCLI(t, binary)
	work := filepath.Join(base, mcpWorkDirName)
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatalf(testMkdirWorkFmt, err)
	}
	restricted := filepath.Join(base, mcpRestrictedDirName)
	if err := os.Mkdir(restricted, 0o755); err != nil {
		t.Fatalf("mkdir restricted: %v", err)
	}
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
	if err := os.Chmod(scriptPath, 0o755); err != nil {
		t.Fatalf("chmod sentinel script: %v", err)
	}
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
		if !errors.As(err, &exitErr) {
			t.Fatalf("run %v: %v", args, err)
		}
		return exitErr.ExitCode(), stdout.String(), stderr.String()
	}
	runBase := func(args ...string) (int, string, string) {
		t.Helper()
		return runWithEnv(nil, args...)
	}
	assertNoSideEffects := func() {
		t.Helper()
		if _, err := os.Lstat(processSentinel); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("process sentinel was launched: %v", err)
		}
		if atomic.LoadInt32(&hits) != 0 {
			t.Fatalf("HTTP/schema sentinel received %d requests", hits)
		}
	}
	code, stdout, stderr := runBase(testInit, testHarnessDir)
	if code != mcpExitSuccess || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf(testInitExitFmt, code, stdout, stderr)
	}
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
	if code != mcpExitSuccess || stderr != "" || !strings.Contains(stdout, testCommitted) ||
		!strings.Contains(stdout, mcpManifestReplace) {
		t.Fatalf("add local = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	code, stdout, stderr = runBase(mcpCommand, testAdd, mcpRemoteID,
		mcpFileFlag, mcpRemoteImport, testRootFlag, testHarnessDir)
	if code != mcpExitSuccess || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("add remote = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertNoSideEffects()
	if readFile(t, localPath) != localImport || readFile(t, remotePath) != remoteImport {
		t.Fatal("add rewrote imported declaration files")
	}
	if readFile(t, agentsPath) != agentsBefore || readFile(t, routerPath) != routerBefore {
		t.Fatal("MCP add changed AGENTS.md or ROUTER.md")
	}

	listOutput := func() []map[string]any {
		t.Helper()
		code, stdout, stderr := runBase(mcpCommand, mcpListCommand, testRootFlag, testHarnessDir, testFormatFlag, mcpJSONFormat)
		if code != mcpExitSuccess || stderr != "" {
			t.Fatalf("list = exit %d stdout %q stderr %q", code, stdout, stderr)
		}
		for _, forbidden := range []string{
			sentinelServer.URL, scriptPath, mcpLiteralMarker, mcpTraceMarker, mcpPrefixMarker,
			mcpTokenEnvName, mcpTokenValue, mcpLocalImport, mcpRemoteImport,
		} {
			if strings.Contains(stdout, forbidden) {
				t.Fatalf("list output leaked %q:\n%s", forbidden, stdout)
			}
		}
		var items []map[string]any
		if err := json.Unmarshal([]byte(stdout), &items); err != nil {
			t.Fatalf("list json invalid: %v output=%q", err, stdout)
		}
		return items
	}
	items := listOutput()
	if len(items) != 2 || items[0]["id"] != mcpLocalID || items[0]["transport"] != "stdio" ||
		items[0]["enabled"] != false || items[1]["id"] != mcpRemoteID ||
		items[1]["transport"] != "streamable-http" || items[1]["enabled"] != false {
		t.Fatalf("initial list = %#v", items)
	}
	for _, item := range items {
		if len(item) != 3 {
			t.Fatalf("list summary has unsafe fields: %#v", item)
		}
	}

	code, stdout, stderr = runBase(mcpCommand, mcpEnableCommand, mcpLocalID, testRootFlag, testHarnessDir)
	if code != mcpExitSuccess || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("enable local = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	beforeFailedEnable := treeSnapshot(t, root)
	code, stdout, stderr = runBase(mcpCommand, mcpEnableCommand, mcpRemoteID, testRootFlag, testHarnessDir)
	if code != mcpExitFindings || stderr != "" ||
		!strings.Contains(stdout, mcpConflictHeading) || !strings.Contains(stdout, mcpEnvironmentCode) {
		t.Fatalf("enable missing env = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertTreeEqual(t, beforeFailedEnable, treeSnapshot(t, root), "missing-env enable changed tree")
	assertNoSideEffects()

	code, stdout, stderr = runWithEnv([]string{mcpTokenEnvName + "=" + mcpTokenValue},
		mcpCommand, mcpEnableCommand, mcpRemoteID, testRootFlag, testHarnessDir)
	if code != mcpExitSuccess || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("enable remote = exit %d stdout %q stderr %q", code, stdout, stderr)
	}

	code, stdout, stderr = runBase(testCheck, testRootFlag, testHarnessDir, testFormatFlag, mcpJSONFormat)
	if code != mcpExitFindings || stderr != "" || !strings.Contains(stdout, mcpEnvironmentCode) {
		t.Fatalf("check missing env = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	code, configuredOut, checkErr := runWithEnv([]string{mcpTokenEnvName + "=" + mcpTokenValue},
		testCheck, testRootFlag, testHarnessDir, testFormatFlag, mcpJSONFormat)
	if code != mcpExitSuccess || checkErr != "" || !strings.Contains(configuredOut, mcpErrorsZeroJSON) ||
		!strings.Contains(configuredOut, mcpWarningsZeroJSON) {
		t.Fatalf("configured check = exit %d output=%q stderr=%q", code, configuredOut, checkErr)
	}
	for _, forbidden := range []string{
		mcpTokenValue, mcpLiteralMarker, mcpTraceMarker, sentinelServer.URL, scriptPath,
	} {
		if strings.Contains(configuredOut, forbidden) {
			t.Fatalf("check output leaked %q:\n%s", forbidden, configuredOut)
		}
	}
	items = listOutput()
	if len(items) != 2 || items[0]["enabled"] != true || items[1]["enabled"] != true {
		t.Fatalf("list after enables = %#v", items)
	}
	assertNoSideEffects()
	if readFile(t, localPath) != localImport || readFile(t, remotePath) != remoteImport {
		t.Fatal("MCP operations rewrote imported declaration files")
	}
	if readFile(t, manifestPath) == "" {
		t.Fatal("manifest missing after MCP journey")
	}
	if readFile(t, agentsPath) != agentsBefore || readFile(t, routerPath) != routerBefore {
		t.Fatal("MCP journey changed AGENTS.md or ROUTER.md")
	}
}
