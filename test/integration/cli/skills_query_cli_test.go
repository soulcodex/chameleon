package cli_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSkillsQueryListAndInspectPublicCLIOfflineJourney(t *testing.T) {
	h := newSkillQueryHarness(t)

	listResult := h.run(skillCLICommand, skillQueryListCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, listResult.code, "list exit=%d stdout=%q stderr=%q", listResult.code, listResult.stdout, listResult.stderr)
	require.Empty(t, listResult.stderr)
	var listed skillQueryListOutput
	require.NoError(t, json.Unmarshal([]byte(listResult.stdout), &listed), "list json=%q", listResult.stdout)
	require.Len(t, listed.Entries, 3)
	assert.Empty(t, listed.Warnings)
	assert.NotEmpty(t, listed.Errors)
	assert.Contains(t, listed.Errors, skillQueryDiagnostic{
		Code: skillQueryLockEntryMissingCode, Severity: "error", Path: skillCLILockPath,
		Message: "Declared skill shared/remote has no skills lock entry.",
		Fix:     "Update the manifest declaration or refresh the lock explicitly.",
	})
	for index, want := range []struct{ id, status string }{
		{skillQueryMissingID, skillQueryStatusMissing},
		{"remote", skillQueryStatusUnlocked},
		{skillQueryReviewID, skillQueryStatusCurrent},
	} {
		entry := listed.Entries[index]
		assert.Len(t, entry, 10)
		assert.Equal(t, scopeSharedID, entry["scope"])
		assert.Equal(t, want.id, entry["id"])
		assert.Equal(t, want.status, entry["status"])
	}
	assert.Equal(t, false, listed.Entries[0]["enabled"])
	assert.Equal(t, "skills/shared/missing", listed.Entries[0]["path"])
	assert.Equal(t, skillQueryRepository, listed.Entries[1]["source"].(map[string]any)["repository"])
	assert.Equal(t, nil, listed.Entries[1]["provenance"])
	assert.Equal(t, true, listed.Entries[2]["enabled"])
	assert.Equal(t, "local", listed.Entries[2]["source"].(map[string]any)["type"])
	assert.Equal(t, h.beforeQueries, treeSnapshot(t, h.rootPath), "skill list changed tree")

	textList := h.run(skillCLICommand, skillQueryListCommand, testRootFlag, testHarnessDir,
		"--scope", scopeSharedID, testFormatFlag, "text")
	require.Equal(t, 1, textList.code, "text list exit=%d stdout=%q stderr=%q", textList.code, textList.stdout, textList.stderr)
	require.Empty(t, textList.stderr)
	for _, want := range []string{"Entries (3):", "shared/missing", "shared/remote", "shared/review", "status=current"} {
		assert.Contains(t, textList.stdout, want)
	}
	unknownScope := h.run(skillCLICommand, skillQueryListCommand, "--scope", "absent", testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, unknownScope.code, "unknown scope exit=%d stdout=%q stderr=%q", unknownScope.code, unknownScope.stdout, unknownScope.stderr)
	require.Empty(t, unknownScope.stderr)
	var unknownOutput skillQueryListOutput
	require.NoError(t, json.Unmarshal([]byte(unknownScope.stdout), &unknownOutput))
	assert.Empty(t, unknownOutput.Entries)
	require.Len(t, unknownOutput.Errors, 1)
	assert.Equal(t, "skill.scope_missing", unknownOutput.Errors[0].Code)
	badFormat := h.run(skillCLICommand, skillQueryListCommand, testRootFlag, testHarnessDir, testFormatFlag, "yaml")
	require.Equal(t, 2, badFormat.code, "bad format exit=%d stdout=%q stderr=%q", badFormat.code, badFormat.stdout, badFormat.stderr)
	assert.Empty(t, badFormat.stdout)
	assert.Contains(t, badFormat.stderr, "format must be text or json")

	reviewInspect := h.run(skillCLICommand, skillQueryInspectCommand, skillQueryReviewCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 0, reviewInspect.code, "inspect exit=%d stdout=%q stderr=%q", reviewInspect.code, reviewInspect.stdout, reviewInspect.stderr)
	require.Empty(t, reviewInspect.stderr)
	var inspected skillQueryInspectOutput
	require.NoError(t, json.Unmarshal([]byte(reviewInspect.stdout), &inspected), "inspect json=%q", reviewInspect.stdout)
	require.NotNil(t, inspected.Entry)
	assert.Len(t, inspected.Entry, 10)
	assert.Empty(t, inspected.Errors)
	assert.Empty(t, inspected.Warnings)
	assert.Equal(t, skillQueryStatusCurrent, inspected.Entry["status"])
	assert.Equal(t, "local", inspected.Entry["source"].(map[string]any)["type"])
	assert.Equal(t, "skills/shared/review", inspected.Entry["path"])
	assert.Equal(t, true, inspected.Entry["lock"].(map[string]any)["entry"])
	assert.NotEmpty(t, inspected.Entry["provenance"].(map[string]any)["content_sha256"])
	require.Len(t, inspected.Resources, 3)
	assert.Equal(t, skillQuerySkillFileName, inspected.Resources[0]["path"])
	assert.Equal(t, false, inspected.Resources[0]["executable"])
	assert.Equal(t, skillQueryBinFolder+"/"+skillQueryScriptFile, inspected.Resources[1]["path"])
	assert.Equal(t, true, inspected.Resources[1]["executable"])
	assert.Equal(t, skillQueryDocsFolder+"/"+skillQueryGuideFile, inspected.Resources[2]["path"])

	remoteInspect := h.run(skillCLICommand, skillQueryInspectCommand, "shared/remote", testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, remoteInspect.code, "remote inspect exit=%d stdout=%q stderr=%q", remoteInspect.code, remoteInspect.stdout, remoteInspect.stderr)
	require.Empty(t, remoteInspect.stderr)
	var inspectedRemote skillQueryInspectOutput
	require.NoError(t, json.Unmarshal([]byte(remoteInspect.stdout), &inspectedRemote), "remote inspect json=%q", remoteInspect.stdout)
	require.NotNil(t, inspectedRemote.Entry)
	assert.Equal(t, skillQueryStatusUnlocked, inspectedRemote.Entry["status"])
	assert.Equal(t, skillQueryRepository, inspectedRemote.Entry["source"].(map[string]any)["repository"])
	assert.Equal(t, nil, inspectedRemote.Entry["provenance"])
	assert.Empty(t, inspectedRemote.Resources)
	assert.NotEmpty(t, inspectedRemote.Errors)

	missingInspect := h.run(skillCLICommand, skillQueryInspectCommand, skillQueryMissingCommand, testRootFlag, testHarnessDir, testFormatFlag, "text")
	require.Equal(t, 1, missingInspect.code, "missing inspect exit=%d stdout=%q stderr=%q", missingInspect.code, missingInspect.stdout, missingInspect.stderr)
	require.Empty(t, missingInspect.stderr)
	assert.Contains(t, missingInspect.stdout, "status: missing")
	assert.Contains(t, missingInspect.stdout, "resource.missing")
	absentInspect := h.run(skillCLICommand, skillQueryInspectCommand, skillQueryAbsentCommand, testRootFlag, testHarnessDir, testFormatFlag, skillCLIJSONFormat)
	require.Equal(t, 1, absentInspect.code, "absent inspect exit=%d stdout=%q stderr=%q", absentInspect.code, absentInspect.stdout, absentInspect.stderr)
	require.Empty(t, absentInspect.stderr)
	var inspectedAbsent skillQueryInspectOutput
	require.NoError(t, json.Unmarshal([]byte(absentInspect.stdout), &inspectedAbsent))
	assert.Nil(t, inspectedAbsent.Entry)
	require.Len(t, inspectedAbsent.Errors, 1)
	assert.Equal(t, skillQueryEntryMissingCode, inspectedAbsent.Errors[0].Code)
	invalidInspect := h.run(skillCLICommand, skillQueryInspectCommand, "malformed", testRootFlag, testHarnessDir)
	require.Equal(t, 2, invalidInspect.code, "invalid inspect exit=%d stdout=%q stderr=%q", invalidInspect.code, invalidInspect.stdout, invalidInspect.stderr)
	assert.Empty(t, invalidInspect.stdout)
	assert.Contains(t, invalidInspect.stderr, testErrorPrefix)
	badRoot := h.run(skillCLICommand, skillQueryListCommand, testRootFlag, "absent-root")
	require.Equal(t, 2, badRoot.code, "bad root exit=%d stdout=%q stderr=%q", badRoot.code, badRoot.stdout, badRoot.stderr)
	assert.Empty(t, badRoot.stdout)
	assert.Contains(t, badRoot.stderr, testErrorPrefix)
	assert.Equal(t, h.beforeQueries, treeSnapshot(t, h.rootPath), "read-only query changed tree")
	h.assertOfflineSentinels()
}
