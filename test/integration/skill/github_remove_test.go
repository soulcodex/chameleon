package skill_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	removeLocalID       = "remove-local"
	removeImportedID    = "remove-imported"
	removeSentinelRel   = "notes/remove-sentinel.txt"
	removeSentinelValue = "remove sentinel\n"
)

func TestRemoveKeepsLocalAndImportedSourcesAndDeletesOwnedRemotePayload(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	installFixtureSkill(t, f, g, installedPayloadFiles())
	installedDir := fixtureInstalledDir
	f.write(fixtureAgentsPath, fixtureAgentsBody)
	f.write(fixtureRouterPath, fixtureRouterBody)
	f.write(removeSentinelRel, removeSentinelValue)
	f.write("skills/shared/"+removeLocalID+"/SKILL.md", validSkillContent(removeLocalID, "Local", testLocalHeading))
	f.write("skills/shared/"+removeLocalID+"/data.txt", fixtureLocalData)
	report, err := f.declare(removeLocalID, testSharedScope, removeLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare local report=%#v", report)
	manifestBefore := f.read(testManifestFile)
	agentsBefore := f.read(fixtureAgentsPath)
	routerBefore := f.read(fixtureRouterPath)
	report, err = f.removeSkill(skillapp.RemoveRequest{Key: testSharedScope + "/" + remoteID})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "remove remote report=%#v", report)
	assert.Contains(t, summarizeActions(report.Committed), "remove "+installedDir+"/SKILL.md")
	for _, file := range []string{fixtureSkillFileName, "data.txt", "bin/tool.sh", ".hidden/note.txt"} {
		_, statErr := os.Lstat(filepath.Join(f.root, installedDir, filepath.FromSlash(file)))
		assert.ErrorIs(t, statErr, os.ErrNotExist, "owned file remained: %s", file)
	}
	for _, directory := range []string{installedDir, installedDir + "/bin", installedDir + "/.hidden"} {
		info, statErr := os.Lstat(filepath.Join(f.root, filepath.FromSlash(directory)))
		require.NoError(t, statErr, "empty directory should remain: %s", directory)
		assert.True(t, info.IsDir())
	}
	manifest := f.read(testManifestFile)
	assert.NotContains(t, manifest, "id: "+remoteID)
	assert.Contains(t, manifest, "id: "+removeLocalID)
	assert.Equal(t, removeSentinelValue, f.read(removeSentinelRel))
	assert.Equal(t, agentsBefore, f.read(fixtureAgentsPath))
	assert.Equal(t, routerBefore, f.read(fixtureRouterPath))
	lock := f.read(testLockFile)
	assert.NotContains(t, lock, `"id":"`+remoteID+`"`)
	assert.Contains(t, lock, `"id":"`+removeLocalID+`"`)
	assert.NotContains(t, f.read(fixtureOwnershipPath), remoteID)
	assert.False(t, f.check().HasErrors(), "check after remote remove errors=%#v", f.check().Errors)
	assert.NotEqual(t, manifestBefore, manifest)

	localBefore := snapshotPayload(t, f.root, "skills/shared/"+removeLocalID)
	report, err = f.removeSkill(skillapp.RemoveRequest{Key: testSharedScope + "/" + removeLocalID})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "remove local report=%#v", report)
	assert.Equal(t, localBefore, snapshotPayload(t, f.root, "skills/shared/"+removeLocalID), "local source was removed")
	assert.NotContains(t, f.read(testManifestFile), "id: "+removeLocalID)
	assert.NotContains(t, f.read(testLockFile), `"id":"`+removeLocalID+`"`)
	assert.Equal(t, removeSentinelValue, f.read(removeSentinelRel))

	sourceDir := filepath.Join(f.base, removeImportedID)
	writeExternal(t, sourceDir, fixtureSkillFileName, []byte(validSkillContent(removeImportedID, "Imported", "# Imported")), testFileMode)
	report, err = f.importDirectory(skillapp.ImportRequest{Path: sourceDir, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "import for remove report=%#v", report)
	sourceBefore := treeSnapshot(t, sourceDir)
	importedCopy := snapshotPayload(t, f.root, "skills/shared/"+removeImportedID)
	report, err = f.removeSkill(skillapp.RemoveRequest{Key: testSharedScope + "/" + removeImportedID})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "remove imported report=%#v", report)
	assert.Equal(t, sourceBefore, treeSnapshot(t, sourceDir), "remove touched original import directory")
	assert.Equal(t, importedCopy, snapshotPayload(t, f.root, "skills/shared/"+removeImportedID))
	assert.NotContains(t, f.read(testManifestFile), "id: "+removeImportedID)
	assert.NotContains(t, f.read(testLockFile), `"id":"`+removeImportedID+`"`)
	assertScratchClean(t)
}

func TestRemoveRefusesChangedUnknownMissingOrForeignTargetsWithoutWrites(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(t *testing.T, f *fixture)
	}{
		{
			name: "edited payload",
			mutate: func(_ *testing.T, f *fixture) {
				f.write(fixtureInstalledDir+"/data.txt", "edited locally\n")
			},
		},
		{
			name: "unknown extra file",
			mutate: func(_ *testing.T, f *fixture) {
				f.write(fixtureInstalledDir+"/extra.txt", "unknown\n")
			},
		},
		{
			name: "missing owned file",
			mutate: func(_ *testing.T, f *fixture) {
				f.remove(fixtureInstalledDir + "/data.txt")
			},
		},
		{
			name: "missing ownership receipt",
			mutate: func(t *testing.T, f *fixture) {
				require.NoError(t, os.Remove(filepath.Join(f.root, fixtureStateDir, fixtureOwnershipFile)))
			},
		},
		{
			name: "moved ownership target",
			mutate: func(t *testing.T, f *fixture) {
				receipt := strings.Replace(
					f.read(fixtureOwnershipPath), `"target":"`+fixtureInstalledDir+`"`, `"target":"skills/shared/moved"`, 1,
				)
				require.NotEqual(t, f.read(fixtureOwnershipPath), receipt)
				f.write(fixtureOwnershipPath, receipt)
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f, g := newGitHubManifestFixture(t)
			installFixtureSkill(t, f, g, installedPayloadFiles())
			testCase.mutate(t, f)
			before := f.tree()
			requestsBefore := len(g.requestSnapshot())
			report, err := f.removeSkill(skillapp.RemoveRequest{Key: testSharedScope + "/" + remoteID})
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "unsafe remove accepted: %#v", report)
			assert.True(t, hasConflictCode(report.Conflicts, "skill.ownership_mismatch"), testConflictFormat, report.Conflicts)
			assert.Empty(t, report.Committed)
			assert.Equal(t, before, f.tree(), "refused remove changed tree")
			assert.Len(t, g.requestSnapshot(), requestsBefore, "remove performed network requests")
			assertScratchClean(t)
		})
	}
}

func TestRemoveLateReceiptFailureReportsCommittedPrefixWithoutRollback(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires non-root permission denial for late receipt failure")
	}
	f, g := newGitHubManifestFixture(t)
	installFixtureSkill(t, f, g, installedPayloadFiles())
	stateDir := filepath.Join(f.root, fixtureStateDir)
	require.NoError(t, os.Chmod(stateDir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(stateDir, 0o755) })
	receiptBefore := f.read(fixtureOwnershipPath)
	report, err := f.removeSkill(skillapp.RemoveRequest{Key: testSharedScope + "/" + remoteID})
	require.Error(t, err, "remove succeeded despite unwritable receipt directory")
	assert.Empty(t, report.Conflicts)
	committed := summarizeActions(report.Committed)
	assert.Contains(t, committed, "remove "+fixtureInstalledDir+"/SKILL.md")
	assert.Contains(t, committed, "replace "+testManifestFile)
	assert.Contains(t, committed, "replace "+testLockFile)
	failed := summarizeActions(report.Failed)
	assert.Equal(t, []string{"replace " + fixtureOwnershipPath}, failed)
	assert.Empty(t, report.Remaining)
	_, statErr := os.Lstat(filepath.Join(f.root, fixtureInstalledDir, fixtureSkillFileName))
	assert.ErrorIs(t, statErr, os.ErrNotExist, "committed payload removal was rolled back")
	assert.NotContains(t, f.read(testManifestFile), "id: "+remoteID)
	assert.NotContains(t, f.read(testLockFile), `"id":"`+remoteID+`"`)
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assertScratchClean(t)
}
