package cli_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type m1JourneyState struct {
	fixture             *m1GitHubFixture
	runtime             *m1Runtime
	script              []byte
	manifestPath        string
	lockPath            string
	installed           string
	canonicalImported   string
	externalRoot        string
	externalBefore      map[string]string
	defaultConfig       string
	networkRequestsDone int
}

func TestM1CompiledCrossFeatureJourney(t *testing.T) {
	fixture := newM1GitHubFixture(t)
	base := t.TempDir()
	runtime := newM1Runtime(t, base, fixture)
	script := []byte(fmt.Sprintf(m1ProcessScriptFmt, runtime.processMarker))
	fixture.addCommit(m1CommitA, m1TreeA, m1RemoteFilesA(script))
	fixture.addCommit(m1CommitB, m1TreeB, m1RemoteFilesB(script))
	fixture.setBranch(m1CommitA)

	code, stdout, stderr := runtime.run(testInit, testHarnessDir)
	require.Equal(t, 0, code, testInitExitFmt, code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	manifestPath := filepath.Join(runtime.root, testManifestFile)
	lockPath := filepath.Join(runtime.root, initLockName)
	agentsPath := filepath.Join(runtime.root, testAgentsFile)
	routerPath := filepath.Join(runtime.root, testRouterFile)
	assert.FileExists(t, manifestPath)
	assert.FileExists(t, lockPath)
	assert.FileExists(t, agentsPath)
	assert.FileExists(t, routerPath)
	defaultConfig := filepath.Join(runtime.home, ".config", "opencode")
	_, err := os.Lstat(defaultConfig)
	assert.True(t, os.IsNotExist(err), "init activated OpenCode configuration: %v", err)

	for _, args := range [][]string{
		{scopeCLICommand, scopeAdd, m1WorkScope, testPathFlag, m1WorkScope},
		{scopeCLICommand, scopeAdd, m1PersonalScope, testPathFlag, m1PersonalScope},
		{skillProfileCommand, skillProfileAdd, m1WorkProfile, m1ScopesFlag, m1SharedScope + "," + m1WorkScope},
		{skillProfileCommand, skillProfileAdd, m1PersonalProfile, m1ScopesFlag, m1SharedScope + "," + m1PersonalScope},
	} {
		code, stdout, stderr = runtime.runRoot(args...)
		require.Equal(t, 0, code, "organize %v exit=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		assert.Empty(t, stderr)
		assert.Contains(t, stdout, testCommitted)
	}
	code, stdout, stderr = runtime.runRoot(scopeCLICommand, scopeListCommand, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "scope list exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	var scopes []struct {
		ID   string `json:"id"`
		Path string `json:"path"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &scopes))
	scopeMap := make(map[string]string)
	for _, scope := range scopes {
		scopeMap[scope.ID] = scope.Path
	}
	assert.Equal(t, map[string]string{
		m1SharedScope: m1SharedScope, m1WorkScope: m1WorkScope, m1PersonalScope: m1PersonalScope,
	}, scopeMap)

	code, stdout, stderr = runtime.runRoot(skillProfileCommand, scopeListCommand, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "profile list exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	var profiles []struct {
		ID     string   `json:"id"`
		Scopes []string `json:"scopes"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &profiles))
	profileMap := make(map[string][]string)
	for _, profile := range profiles {
		profileMap[profile.ID] = profile.Scopes
	}
	assert.Equal(t, map[string][]string{
		m1DefaultProfile:  {m1SharedScope},
		m1WorkProfile:     {m1SharedScope, m1WorkScope},
		m1PersonalProfile: {m1PersonalScope, m1SharedScope},
	}, profileMap)

	code, stdout, stderr = runtime.runRoot(m1RulesCommand, testAdd, m1RuleID, testPathFlag, m1RuleDir,
		testFormatFlag, testMarkdown)
	require.Equal(t, 0, code, "rule add exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	rulePath := filepath.Join(runtime.root, filepath.FromSlash(m1RuleDraftRel))
	assert.FileExists(t, rulePath)
	writeFile(t, rulePath, m1RuleSource)
	code, stdout, stderr = runtime.runRoot(m1RulesCommand, testSyncCommand, testPathFlag, m1RuleDir)
	require.Equal(t, 0, code, "rule sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	manifest := readFile(t, manifestPath)
	assert.Contains(t, manifest, "path: "+m1RuleMember)
	router := readFile(t, routerPath)
	assert.Contains(t, router, m1RuleLink)
	assert.NotContains(t, router, "M1_RULE_BODY_SENTINEL")
	assert.Equal(t, m1RuleSource, readFile(t, rulePath))
	agentsAfterRule := readFile(t, agentsPath)

	code, stdout, stderr = runtime.runRoot(m1AgentCommand, m1AgentAddCommand, m1AgentID)
	require.Equal(t, 0, code, "agent add exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	draftAgentPath := filepath.Join(runtime.root, filepath.FromSlash(m1AgentRel))
	assert.FileExists(t, draftAgentPath)
	authoredAgentPath := filepath.Join(runtime.root, filepath.FromSlash(m1AgentAuthoredRel))
	writeFile(t, authoredAgentPath, m1AgentSource)
	require.NoError(t, os.Remove(draftAgentPath))
	code, stdout, stderr = runtime.runRoot(m1AgentCommand, testSyncCommand)
	require.Equal(t, 0, code, "agent sync exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	manifest = readFile(t, manifestPath)
	assert.Contains(t, manifest, "path: "+m1AgentAuthoredMember)
	assert.NotContains(t, manifest, "path: "+m1AgentMember)
	assert.Equal(t, m1AgentSource, readFile(t, authoredAgentPath))
	assert.Equal(t, agentsAfterRule, readFile(t, agentsPath))
	assert.Equal(t, router, readFile(t, routerPath))
	code, stdout, stderr = runtime.runRoot(testCheck, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "initial check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
	assert.Contains(t, stdout, mcpWarningsZeroJSON)
	assert.Zero(t, fixture.requestCount(), "offline authoring performed network requests")

	code, stdout, stderr = runtime.runRoot(skillCLICommand, m1InstallCommand, m1RepoSource,
		m1ScopeFlag, m1SharedScope, m1SkillFlag, m1RemoteSkillDir, m1TokenEnvFlag, m1TokenEnv)
	require.Equal(t, 0, code, "remote install exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	manifest = readFile(t, manifestPath)
	assert.Contains(t, manifest, "repository: "+m1RepoURL)
	assert.Contains(t, manifest, "skill_path: "+m1RemoteSkillDir)
	assert.Contains(t, manifest, "token_env: "+m1TokenEnv)
	installed := filepath.Join(runtime.root, filepath.FromSlash(m1RemoteTargetRel))
	assert.Equal(t, m1RemoteSkillABody, readFile(t, filepath.Join(installed, skillQuerySkillFileName)))
	assert.Equal(t, m1RemoteDataA, readFile(t, filepath.Join(installed, m1RemoteDataRel)))
	assert.Equal(t, string(script), readFile(t, filepath.Join(installed, m1RemoteToolRel)))
	assert.Equal(t, m1RemoteBinary, readFile(t, filepath.Join(installed, m1RemoteAssetRel)))
	assert.Equal(t, m1RemoteLegacy, readFile(t, filepath.Join(installed, m1RemoteLegacyRel)))
	assert.Equal(t, os.FileMode(0o755), modeAtCLI(t, filepath.Join(installed, m1RemoteToolRel)))
	info, err := os.Lstat(filepath.Join(installed, m1RemoteToolRel))
	require.NoError(t, err)
	assert.True(t, info.Mode().IsRegular())
	assert.NotContains(t, readFile(t, lockPath), m1TokenValue)
	requestsAfterInstall := fixture.requestCount()
	require.Greater(t, requestsAfterInstall, 0)

	externalRoot := filepath.Join(base, m1ExternalParent, m1ImportedID)
	writeFile(t, filepath.Join(externalRoot, skillQuerySkillFileName), m1ImportedBody)
	writeFile(t, filepath.Join(externalRoot, m1ImportedDataRel), m1ImportedData)
	writeFile(t, filepath.Join(externalRoot, m1ImportedAssetRel), m1ImportedBinary)
	writeFile(t, filepath.Join(externalRoot, filepath.FromSlash(m1ImportedHiddenRel)), m1ImportedHidden)
	writeFile(t, filepath.Join(externalRoot, filepath.FromSlash(m1ImportedScriptRel)), string(script))
	require.NoError(t, os.Chmod(filepath.Join(externalRoot, filepath.FromSlash(m1ImportedScriptRel)), 0o755))
	externalBefore := treeSnapshot(t, externalRoot)
	code, stdout, stderr = runtime.runRoot(skillCLICommand, m1ImportCommand, testPathFlag, externalRoot,
		m1ScopeFlag, m1WorkScope)
	require.Equal(t, 0, code, "import exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	assert.Equal(t, externalBefore, treeSnapshot(t, externalRoot))
	canonicalImported := filepath.Join(runtime.root, filepath.FromSlash(m1ImportedCanonical))
	assert.Equal(t, m1ImportedBody, readFile(t, filepath.Join(canonicalImported, skillQuerySkillFileName)))
	assert.Equal(t, m1ImportedData, readFile(t, filepath.Join(canonicalImported, m1ImportedDataRel)))
	assert.Equal(t, m1ImportedBinary, readFile(t, filepath.Join(canonicalImported, m1ImportedAssetRel)))
	assert.Equal(t, m1ImportedHidden, readFile(t, filepath.Join(canonicalImported, filepath.FromSlash(m1ImportedHiddenRel))))
	assert.Equal(t, string(script), readFile(t, filepath.Join(canonicalImported, filepath.FromSlash(m1ImportedScriptRel))))
	assert.Equal(t, os.FileMode(0o755), modeAtCLI(t, filepath.Join(canonicalImported, filepath.FromSlash(m1ImportedScriptRel))))
	manifest = readFile(t, manifestPath)
	assert.Contains(t, manifest, "id: "+m1ImportedID)
	assert.Contains(t, manifest, "scope: "+m1WorkScope)
	assert.Contains(t, manifest, "type: local")
	var lockDoc m1LockDocument
	require.NoError(t, json.Unmarshal([]byte(readFile(t, lockPath)), &lockDoc))
	require.Len(t, lockDoc.Entries, 2)
	assert.Equal(t, 1, lockDoc.SchemaVersion)
	assert.Equal(t, m1SharedScope, lockDoc.Entries[0].Scope)
	assert.Equal(t, m1RemoteSkillID, lockDoc.Entries[0].ID)
	assert.Equal(t, m1LockSource{
		Type: "git", Repository: m1RepoURL, SkillPath: m1RemoteSkillDir,
		RequestedRef: m1DefaultRef, ResolvedCommit: m1CommitA,
	}, lockDoc.Entries[0].Source)
	assert.Equal(t, m1WorkScope, lockDoc.Entries[1].Scope)
	assert.Equal(t, m1ImportedID, lockDoc.Entries[1].ID)
	assert.Equal(t, m1LockSource{Type: m1SourceLocal, Path: m1ImportedID}, lockDoc.Entries[1].Source)

	mcpImportPath := filepath.Join(runtime.root, filepath.FromSlash(m1McpImport))
	mcpYAML := fmt.Sprintf(m1McpTemplate, runtime.processScript, m1McpLiteral)
	writeFile(t, mcpImportPath, mcpYAML)
	code, stdout, stderr = runtime.runRoot(mcpCommand, testAdd, m1McpID, m1FileFlag, m1McpImport)
	require.Equal(t, 0, code, "mcp add exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCommitted)
	assert.Equal(t, mcpYAML, readFile(t, mcpImportPath))
	manifest = readFile(t, manifestPath)
	assert.Contains(t, manifest, "id: "+m1McpID)
	assert.Contains(t, manifest, "enabled: false")
	code, stdout, stderr = runtime.runRoot(mcpCommand, mcpListCommand, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "mcp list exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	var mcpList []struct {
		ID        string `json:"id"`
		Transport string `json:"transport"`
		Enabled   bool   `json:"enabled"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &mcpList))
	require.Len(t, mcpList, 1)
	assert.Equal(t, m1McpID, mcpList[0].ID)
	assert.Equal(t, "stdio", mcpList[0].Transport)
	assert.False(t, mcpList[0].Enabled)
	assert.NotContains(t, stdout, runtime.processScript)
	assert.NotContains(t, stdout, m1McpLiteral)
	assert.Equal(t, requestsAfterInstall, fixture.requestCount(), "import or MCP operations used the network")
	code, stdout, stderr = runtime.runRoot(testCheck, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "pre-update check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
	assert.Contains(t, stdout, mcpWarningsZeroJSON)
	assert.Equal(t, requestsAfterInstall, fixture.requestCount(), "offline check used the network")

	state := &m1JourneyState{
		fixture: fixture, runtime: runtime, script: script,
		manifestPath: manifestPath, lockPath: lockPath,
		installed: installed, canonicalImported: canonicalImported,
		externalRoot: externalRoot, externalBefore: externalBefore, defaultConfig: defaultConfig,
	}
	m1JourneyUpdateAndRestore(t, state)
	m1JourneyApplyAndReconcile(t, state)
}
