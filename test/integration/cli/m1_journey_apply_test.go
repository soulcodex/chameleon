package cli_test

import (
	"crypto/tls"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func m1JourneyApplyAndReconcile(t *testing.T, state *m1JourneyState) {
	t.Helper()
	fixture := state.fixture
	runtime := state.runtime
	manifestPath := state.manifestPath
	lockPath := state.lockPath
	canonicalImported := state.canonicalImported
	externalRoot := state.externalRoot
	networkRequestsDone := state.networkRequestsDone

	target := filepath.Join(runtime.work, m1TargetWorkRel)
	unrelatedFile := filepath.Join(target, m1UnrelatedFileRel)
	unrelatedAgent := filepath.Join(target, filepath.FromSlash(m1UnrelatedAgentRel))
	unrelatedSkill := filepath.Join(target, filepath.FromSlash(m1UnrelatedSkillRel))
	writeFile(t, unrelatedFile, m1UnrelatedFile)
	writeFile(t, unrelatedAgent, m1UnrelatedAgent)
	writeFile(t, unrelatedSkill, m1UnrelatedSkill)
	require.NoError(t, os.Chmod(unrelatedFile, m1UnrelatedFileMode))
	require.NoError(t, os.Chmod(unrelatedAgent, m1UnrelatedAgentMode))
	require.NoError(t, os.Chmod(unrelatedSkill, m1UnrelatedSkillMode))
	unrelatedFileBefore := treeSnapshot(t, unrelatedFile)
	unrelatedAgentBefore := treeSnapshot(t, unrelatedAgent)
	unrelatedSkillBefore := treeSnapshot(t, unrelatedSkill)
	targetBeforeApply := treeSnapshot(t, target)
	manifestBeforeStage := readFile(t, manifestPath)
	lockBeforeStage := readFile(t, lockPath)
	code, stdout, stderr := runtime.runRoot(testSyncCommand, m1ProfileFlag, m1WorkProfile, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "work stage exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	syncReport := parseMutationReport(t, stdout)
	assert.Equal(t, false, syncReport["dry_run"])
	syncActions := actionLines(syncReport["committed"])
	for _, expectedAction := range []string{
		"create " + m1StageConfigRel, "create " + m1StageAgentRel, "create " + m1StageRuleRel,
		"create " + m1StageRemoteSkill + "/SKILL.md", "create " + m1StageImportedSkill + "/SKILL.md",
	} {
		assert.Contains(t, syncActions, expectedAction)
	}
	assert.Equal(t, manifestBeforeStage, readFile(t, manifestPath))
	assert.Equal(t, lockBeforeStage, readFile(t, lockPath))
	assert.Equal(t, targetBeforeApply, treeSnapshot(t, target), "ordinary stage changed apply target")
	assert.Equal(t, networkRequestsDone, fixture.requestCount(), "ordinary stage used the network")
	stageRoot := filepath.Join(runtime.root, filepath.FromSlash(m1StageRel))
	for _, expected := range []struct {
		rel, content string
		mode         os.FileMode
	}{
		{m1StageRemoteSkill + "/SKILL.md", m1RemoteSkillBBody, 0o644},
		{m1StageRemoteSkill + "/" + m1RemoteDataRel, m1RemoteDataB, 0o644},
		{m1StageRemoteSkill + "/" + m1RemoteToolRel, string(state.script), 0o755},
		{m1StageRemoteSkill + "/" + m1RemoteAssetRel, m1RemoteBinary, 0o644},
		{m1StageImportedSkill + "/SKILL.md", m1ImportedBody, 0o644},
		{m1StageImportedSkill + "/" + m1ImportedDataRel, m1ImportedData, 0o644},
		{m1StageImportedSkill + "/" + m1ImportedAssetRel, m1ImportedBinary, 0o644},
		{m1StageImportedSkill + "/" + m1ImportedHiddenRel, m1ImportedHidden, 0o644},
		{m1StageImportedSkill + "/" + m1ImportedScriptRel, string(state.script), 0o755},
		{m1StageRuleRel, m1RuleSource, 0o644},
	} {
		path := filepath.Join(runtime.root, filepath.FromSlash(expected.rel))
		assert.Equal(t, expected.content, readFile(t, path), expected.rel)
		assert.Equal(t, expected.mode, modeAtCLI(t, path), expected.rel)
	}
	stageAgent := readFile(t, filepath.Join(runtime.root, filepath.FromSlash(m1StageAgentRel)))
	assert.Contains(t, stageAgent, "name: reviewer")
	assert.Contains(t, stageAgent, "M1_AGENT_BODY_SENTINEL")
	var stageConfig m1RenderedConfig
	require.NoError(t, json.Unmarshal([]byte(readFile(t,
		filepath.Join(runtime.root, filepath.FromSlash(m1StageConfigRel)))), &stageConfig))
	require.Len(t, stageConfig.Instructions, 1)
	assert.Equal(t, filepath.ToSlash(filepath.Join(runtime.root, filepath.FromSlash(m1StageInstructionsRel))),
		stageConfig.Instructions[0])
	require.Len(t, stageConfig.MCP.Servers, 1)
	stageServer, ok := stageConfig.MCP.Servers[m1McpID]
	require.True(t, ok)
	assert.Equal(t, m1RenderedServer{
		Type: m1SourceLocal, Command: []string{runtime.processScript, "--mcp"},
		Cwd: filepath.ToSlash(runtime.root), Disabled: true,
	}, stageServer)
	assertNoSymlinks(t, stageRoot)

	code, stdout, stderr = runtime.runRoot(testSyncCommand, m1ApplyFlag, testDryRunFlag, m1ProfileFlag,
		m1WorkProfile, m1ConfigDirFlag, m1TargetWorkRel, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "dry-run apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	dryReport := parseMutationReport(t, stdout)
	assert.Equal(t, true, dryReport["dry_run"])
	assert.NotEmpty(t, actionLines(dryReport["proposed"]))
	assert.Empty(t, actionLines(dryReport["committed"]))
	assert.Equal(t, targetBeforeApply, treeSnapshot(t, target), "dry-run apply wrote target")
	stageTree := treeSnapshot(t, stageRoot)
	assert.Equal(t, networkRequestsDone, fixture.requestCount(), "dry-run apply used the network")

	code, stdout, stderr = runtime.runRoot(testSyncCommand, m1ApplyFlag, m1ProfileFlag, m1WorkProfile,
		m1ConfigDirFlag, m1TargetWorkRel, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "work apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stderr, m1ApplyNotice)
	applyReport := parseMutationReport(t, stdout)
	assert.Equal(t, false, applyReport["dry_run"])
	assert.NotEmpty(t, actionLines(applyReport["committed"]))
	assert.Empty(t, actionLines(applyReport["failed"]))
	assert.Empty(t, actionLines(applyReport["remaining"]))
	for _, expected := range []struct {
		rel, content string
		mode         os.FileMode
	}{
		{m1TargetRemoteRel + "/SKILL.md", m1RemoteSkillBBody, 0o644},
		{m1TargetRemoteRel + "/" + m1RemoteDataRel, m1RemoteDataB, 0o644},
		{m1TargetRemoteRel + "/" + m1RemoteToolRel, string(state.script), 0o755},
		{m1TargetRemoteRel + "/" + m1RemoteAssetRel, m1RemoteBinary, 0o644},
		{m1TargetImportedRel + "/SKILL.md", m1ImportedBody, 0o644},
		{m1TargetImportedRel + "/" + m1ImportedDataRel, m1ImportedData, 0o644},
		{m1TargetImportedRel + "/" + m1ImportedAssetRel, m1ImportedBinary, 0o644},
		{m1TargetImportedRel + "/" + m1ImportedHiddenRel, m1ImportedHidden, 0o644},
		{m1TargetImportedRel + "/" + m1ImportedScriptRel, string(state.script), 0o755},
		{m1TargetRuleRel, m1RuleSource, 0o644},
	} {
		path := filepath.Join(target, filepath.FromSlash(expected.rel))
		assert.Equal(t, expected.content, readFile(t, path), expected.rel)
		backing := symlinkTarget(t, path)
		assert.True(t, filepath.IsAbs(backing) && filepath.Clean(backing) == backing, expected.rel)
		backingInfo, statErr := os.Lstat(backing)
		require.NoError(t, statErr, expected.rel)
		assert.True(t, backingInfo.Mode().IsRegular(), expected.rel)
		assert.Equal(t, expected.mode, backingInfo.Mode().Perm(), expected.rel)
	}
	targetAgentPath := filepath.Join(target, filepath.FromSlash(m1TargetAgentRel))
	targetAgent := readFile(t, targetAgentPath)
	assert.Contains(t, targetAgent, "name: reviewer")
	assert.Contains(t, targetAgent, "M1_AGENT_BODY_SENTINEL")
	assert.True(t, filepath.IsAbs(symlinkTarget(t, targetAgentPath)))
	assert.Contains(t, readFile(t, filepath.Join(target, filepath.FromSlash(m1TargetRouterRel))), m1RuleLink)
	var workConfig m1RenderedConfig
	require.NoError(t, json.Unmarshal([]byte(readFile(t,
		filepath.Join(target, filepath.FromSlash(m1TargetConfigRel)))), &workConfig))
	require.Len(t, workConfig.Instructions, 1)
	assert.Equal(t, filepath.ToSlash(filepath.Join(target, filepath.FromSlash(m1TargetInstructionsRel))),
		workConfig.Instructions[0])
	require.Len(t, workConfig.MCP.Servers, 1)
	workServer, ok := workConfig.MCP.Servers[m1McpID]
	require.True(t, ok)
	assert.Equal(t, m1RenderedServer{
		Type: m1SourceLocal, Command: []string{runtime.processScript, "--mcp"},
		Cwd: filepath.ToSlash(runtime.root), Disabled: true,
	}, workServer)
	assert.Equal(t, unrelatedFileBefore, treeSnapshot(t, unrelatedFile))
	assert.Equal(t, unrelatedAgentBefore, treeSnapshot(t, unrelatedAgent))
	assert.Equal(t, unrelatedSkillBefore, treeSnapshot(t, unrelatedSkill))
	assert.Equal(t, stageTree, treeSnapshot(t, stageRoot))
	assert.Equal(t, networkRequestsDone, fixture.requestCount(), "work apply used the network")
	_, err := os.Lstat(state.defaultConfig)
	assert.True(t, os.IsNotExist(err), "apply activated default OpenCode configuration: %v", err)
	_, err = os.Lstat(runtime.processMarker)
	assert.True(t, os.IsNotExist(err), "MCP process sentinel was launched: %v", err)

	canonicalSkill := filepath.Join(canonicalImported, skillQuerySkillFileName)
	manifestBeforeDrift := readFile(t, manifestPath)
	var lockBeforeDriftDoc m1LockDocument
	require.NoError(t, json.Unmarshal([]byte(readFile(t, lockPath)), &lockBeforeDriftDoc))
	require.Len(t, lockBeforeDriftDoc.Entries, 2)
	writeFile(t, canonicalSkill, m1ImportedEdited)
	assert.Equal(t, m1ImportedEdited, readFile(t, canonicalSkill))
	assert.Equal(t, state.externalBefore, treeSnapshot(t, externalRoot))
	code, stdout, stderr = runtime.runRoot(testCheck, testFormatFlag, mcpJSONFormat,
		m1ConfigDirFlag, m1TargetWorkRel)
	require.Equal(t, 1, code, "drift check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, m1DriftCode)
	assert.Contains(t, stdout, m1ImportedCanonical)
	assert.Equal(t, manifestBeforeDrift, readFile(t, manifestPath))
	assert.Equal(t, lockBeforeStage, readFile(t, lockPath))
	code, stdout, stderr = runtime.runRoot(skillCLICommand, skillLockCommand, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "offline relock exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, actionLines(parseMutationReport(t, stdout)["committed"]), "replace "+initLockName)
	assert.Equal(t, manifestBeforeDrift, readFile(t, manifestPath))
	lockAfterRelock := readFile(t, lockPath)
	assert.NotEqual(t, lockBeforeStage, lockAfterRelock)
	var relocked m1LockDocument
	require.NoError(t, json.Unmarshal([]byte(lockAfterRelock), &relocked))
	require.Len(t, relocked.Entries, 2)
	assert.Equal(t, lockBeforeDriftDoc.Entries[0], relocked.Entries[0])
	assert.Equal(t, lockBeforeDriftDoc.Entries[1].DeclarationSHA256, relocked.Entries[1].DeclarationSHA256)
	assert.NotEqual(t, lockBeforeDriftDoc.Entries[1].ContentSHA256, relocked.Entries[1].ContentSHA256)
	assert.Equal(t, m1ImportedEdited, readFile(t, canonicalSkill))
	code, stdout, stderr = runtime.runRoot(testCheck, testFormatFlag, mcpJSONFormat,
		m1ConfigDirFlag, m1TargetWorkRel)
	require.Equal(t, 0, code, "post-relock check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
	assert.Contains(t, stdout, mcpWarningsZeroJSON)

	code, stdout, stderr = runtime.runRoot(testSyncCommand, m1ApplyFlag, m1ProfileFlag, m1WorkProfile,
		m1ConfigDirFlag, m1TargetWorkRel, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "work reapply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stderr, m1ApplyNotice)
	assert.NotEmpty(t, actionLines(parseMutationReport(t, stdout)["committed"]))
	assert.Equal(t, m1ImportedEdited, readFile(t, filepath.Join(target, filepath.FromSlash(m1TargetImportedRel), skillQuerySkillFileName)))
	assert.Equal(t, m1RemoteSkillBBody, readFile(t, filepath.Join(target, filepath.FromSlash(m1TargetRemoteRel), skillQuerySkillFileName)))
	assert.Equal(t, m1ImportedBody, readFile(t, filepath.Join(runtime.root, filepath.FromSlash(m1StageImportedSkill), skillQuerySkillFileName)))
	assert.Equal(t, stageTree, treeSnapshot(t, stageRoot), "reapply changed separate stage")
	assert.Equal(t, unrelatedFileBefore, treeSnapshot(t, unrelatedFile))
	assert.Equal(t, unrelatedAgentBefore, treeSnapshot(t, unrelatedAgent))
	assert.Equal(t, unrelatedSkillBefore, treeSnapshot(t, unrelatedSkill))
	assert.Equal(t, networkRequestsDone, fixture.requestCount(), "work reapply used the network")
	code, stdout, stderr = runtime.runRoot(testCheck, testFormatFlag, mcpJSONFormat,
		m1ConfigDirFlag, m1TargetWorkRel)
	require.Equal(t, 0, code, "post-reapply check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
	assert.Contains(t, stdout, mcpWarningsZeroJSON)

	manifestBeforePersonal := readFile(t, manifestPath)
	lockBeforePersonal := readFile(t, lockPath)
	configBeforePersonal := readFile(t, filepath.Join(target, filepath.FromSlash(m1TargetConfigRel)))
	code, stdout, stderr = runtime.runRoot(testSyncCommand, m1ApplyFlag, m1ProfileFlag, m1PersonalProfile,
		m1ConfigDirFlag, m1TargetWorkRel, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "personal apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stderr, m1ApplyNotice)
	personalReport := parseMutationReport(t, stdout)
	assert.NotEmpty(t, actionLines(personalReport["committed"]))
	assert.Empty(t, actionLines(personalReport["remaining"]))
	_, err = os.Lstat(filepath.Join(target, filepath.FromSlash(m1TargetImportedRel), skillQuerySkillFileName))
	assert.True(t, os.IsNotExist(err), "unchanged owned work output survived personal apply: %v", err)
	assert.Equal(t, m1RemoteSkillBBody, readFile(t, filepath.Join(target, filepath.FromSlash(m1TargetRemoteRel), skillQuerySkillFileName)))
	remoteToolPath := filepath.Join(target, filepath.FromSlash(m1TargetRemoteRel), m1RemoteToolRel)
	remoteToolBackingInfo, err := os.Lstat(symlinkTarget(t, remoteToolPath))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o755), remoteToolBackingInfo.Mode().Perm())
	assert.Equal(t, configBeforePersonal, readFile(t, filepath.Join(target, filepath.FromSlash(m1TargetConfigRel))))
	assert.Equal(t, unrelatedFileBefore, treeSnapshot(t, unrelatedFile))
	assert.Equal(t, unrelatedAgentBefore, treeSnapshot(t, unrelatedAgent))
	assert.Equal(t, unrelatedSkillBefore, treeSnapshot(t, unrelatedSkill))
	assert.Equal(t, stageTree, treeSnapshot(t, stageRoot), "personal apply changed separate stage")
	assert.Equal(t, manifestBeforePersonal, readFile(t, manifestPath))
	assert.Equal(t, lockBeforePersonal, readFile(t, lockPath))
	assert.Equal(t, m1ImportedEdited, readFile(t, canonicalSkill))
	assert.Equal(t, state.externalBefore, treeSnapshot(t, externalRoot))
	assert.Equal(t, networkRequestsDone, fixture.requestCount(), "personal apply used the network")
	assertNoSymlinks(t, stageRoot)
	_, err = os.Lstat(state.defaultConfig)
	assert.True(t, os.IsNotExist(err), "personal apply activated default OpenCode configuration: %v", err)
	_, err = os.Lstat(runtime.processMarker)
	assert.True(t, os.IsNotExist(err), "MCP process sentinel was launched: %v", err)

	code, stdout, stderr = runtime.runRoot(testCheck, testFormatFlag, mcpJSONFormat,
		m1ConfigDirFlag, m1TargetWorkRel)
	require.Equal(t, 0, code, "final check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, initErrorsEmpty)
	assert.Contains(t, stdout, mcpWarningsZeroJSON)
	code, stdout, stderr = runtime.runRoot(skillCLICommand, m1ListCommand, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "final list exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stderr)
	var listReport m1SkillListReport
	require.NoError(t, json.Unmarshal([]byte(stdout), &listReport))
	require.Len(t, listReport.Entries, 2)
	assert.Equal(t, m1SkillListEntry{
		Scope: m1SharedScope, ID: m1RemoteSkillID, Enabled: true, Status: m1StatusCurrent,
	}, listReport.Entries[0])
	assert.Equal(t, m1SkillListEntry{
		Scope: m1WorkScope, ID: m1ImportedID, Enabled: true, Status: m1StatusCurrent,
	}, listReport.Entries[1])
	assert.Empty(t, listReport.Errors)
	assert.Empty(t, listReport.Warnings)

	requests := fixture.requestSnapshot()
	require.NotEmpty(t, requests)
	for _, request := range requests {
		assert.Equal(t, http.MethodGet, request.method)
		assert.Equal(t, m1APIHost, request.host)
		assert.True(t, request.authorized, "fixture request was not bearer-authenticated")
		assert.True(t, request.secure, "fixture request was not TLS")
		assert.Equal(t, m1APIHost, request.serverName)
		assert.GreaterOrEqual(t, request.tlsVersion, uint16(tls.VersionTLS12))
		assert.True(t, request.path == m1RepoPrefix || strings.HasPrefix(request.path, m1RepoPrefix+"/"),
			"unexpected fixture request path %q", request.path)
	}
	for _, output := range runtime.outputs {
		assert.NotContains(t, output, m1TokenValue, "CLI output leaked synthetic token")
		assert.NotContains(t, output, "PRIVATE KEY", "CLI output leaked CA key material")
	}
	restrictedEntries, err := os.ReadDir(runtime.restricted)
	require.NoError(t, err)
	assert.Empty(t, restrictedEntries, "compiled CLI left files in restricted runtime directory")
}
