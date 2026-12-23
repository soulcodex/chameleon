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
	updatePinnedID   = "pinned-review"
	updateLocalID    = "local-review"
	updateAlphaID    = "alpha"
	updateBetaID     = "beta"
	updateLegacyPath = "legacy.txt"
	updateStaleDir   = "stale-dir/old.txt"
	updateSentinel   = "keep sentinel\n"
)

func TestCheckUpdatesAndUpdateAdvanceTrackedBranchOnly(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	filesA := installedPayloadFiles()
	g.addCommitRef(fixtureCommitA, fixtureTreeA, filesA)
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testReportInitialInstall, report)
	report, err = f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, ID: updatePinnedID, Ref: fixtureCommitA,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "pinned install report=%#v", report)
	localTree := "skills/shared/" + updateLocalID
	f.write(localTree+"/SKILL.md", validSkillContent(updateLocalID, fixtureLocalDescription, testLocalHeading))
	f.write(localTree+"/data.txt", fixtureLocalData)
	report, err = f.declare(updateLocalID, testSharedScope, updateLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testReportLocalDeclare, report)
	localBefore := snapshotPayload(t, f.root, localTree)
	lockBefore := f.read(testLockFile)
	pinnedBefore := lockEntryMap(t, lockBefore, testSharedScope, updatePinnedID)
	localBeforeLock := lockEntryMap(t, lockBefore, testSharedScope, updateLocalID)
	manifestBefore := f.read(testManifestFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	installedDir := fixtureInstalledDir

	filesB := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte("---\nname: remote-review\ndescription: Updated fixture\n---\n# Updated\n")},
		{Path: remoteSkillDir + "/data.txt", Content: []byte("updated payload data\n")},
		{Path: remoteSkillDir + "/bin/tool.sh", Content: []byte(remoteScriptBody), Executable: true},
	}
	g.addCommitRef(fixtureCommitB, fixtureTreeB, filesB)
	beforeCheck := f.tree()
	requestsBefore := len(g.requestSnapshot())
	checkReport, err := f.checkUpdates(skillapp.CheckUpdatesRequest{})
	require.NoError(t, err)
	assert.Empty(t, checkReport.Conflicts)
	item := updateItemFor(t, checkReport, testSharedScope, remoteID)
	assert.Equal(t, skillapp.UpdateStatusAvailable, item.Status)
	assert.Equal(t, fixtureCommitA, item.Current)
	assert.Equal(t, fixtureCommitB, item.Candidate)
	pinnedItem := updateItemFor(t, checkReport, testSharedScope, updatePinnedID)
	assert.Equal(t, skillapp.UpdateStatusPinned, pinnedItem.Status)
	localItem := updateItemFor(t, checkReport, testSharedScope, updateLocalID)
	assert.Equal(t, skillapp.UpdateStatusLocal, localItem.Status)
	assert.Equal(t, beforeCheck, f.tree(), "check-updates changed protected tree")
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assert.GreaterOrEqual(t, len(g.requestSnapshot()), requestsBefore)
	assertScratchClean(t)

	dryReport, err := f.update(skillapp.UpdateRequest{DryRun: true})
	require.NoError(t, err)
	assert.Empty(t, dryReport.Conflicts)
	assert.Contains(t, summarizeActions(dryReport.Proposed), "replace "+installedDir+"/SKILL.md")
	assert.Equal(t, beforeCheck, f.tree(), "dry-run update changed protected tree")
	assertScratchClean(t)

	updateReport, err := f.update(skillapp.UpdateRequest{})
	require.NoError(t, err)
	assert.Empty(t, updateReport.Conflicts)
	require.NotEmpty(t, updateReport.Committed)
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	lockAfter := f.read(testLockFile)
	assert.Equal(t, fixtureCommitB, lockEntryMap(t, lockAfter, testSharedScope, remoteID)["source"].(map[string]any)["resolved_commit"])
	assert.Equal(t, pinnedBefore, lockEntryMap(t, lockAfter, testSharedScope, updatePinnedID))
	assert.Equal(t, localBeforeLock, lockEntryMap(t, lockAfter, testSharedScope, updateLocalID))
	assert.Equal(t, localBefore, snapshotPayload(t, f.root, localTree))
	assert.Equal(t, "---\nname: remote-review\ndescription: Updated fixture\n---\n# Updated\n", f.read(installedDir+"/SKILL.md"))
	assert.Equal(t, "updated payload data\n", f.read(installedDir+"/data.txt"))
	assert.Equal(t, remoteSkillBody, f.read("skills/shared/"+updatePinnedID+"/SKILL.md"))
	assert.False(t, f.check().HasErrors(), "check after update errors=%#v", f.check().Errors)
	assertScratchClean(t)
}

func TestUpdateModeOnlyAndStaleOwnedRemovalPreserveSentinels(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	legacyContent := []byte("legacy\n")
	filesA := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/" + fixtureToolPath, Content: []byte(remoteScriptBody), Executable: false},
		{Path: remoteSkillDir + "/" + updateLegacyPath, Content: legacyContent},
		{Path: remoteSkillDir + "/" + updateStaleDir, Content: legacyContent},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, filesA)
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testReportInstall, report)
	installedDir := fixtureInstalledDir
	f.write("notes/sentinel.txt", updateSentinel)
	f.write(fixtureStateDir+"/sentinel.txt", updateSentinel)
	f.write("unmanaged/other.txt", updateSentinel)
	beforeSentinels := f.tree()
	filesB := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/" + fixtureToolPath, Content: []byte(remoteScriptBody), Executable: true},
	}
	g.addCommitRef(fixtureCommitB, fixtureTreeB, filesB)
	updateReport, err := f.update(skillapp.UpdateRequest{})
	require.NoError(t, err)
	assert.Empty(t, updateReport.Conflicts)
	assert.Contains(t, summarizeActions(updateReport.Committed), "replace "+installedDir+"/"+fixtureToolPath)
	assert.Contains(t, summarizeActions(updateReport.Committed), "remove "+installedDir+"/"+updateLegacyPath)
	assert.Equal(t, os.FileMode(0o755), fileMode(t, filepath.Join(f.root, installedDir, fixtureToolPath)))
	assert.Equal(t, remoteScriptBody, f.read(installedDir+"/"+fixtureToolPath))
	_, legacyErr := os.Lstat(filepath.Join(f.root, installedDir, updateLegacyPath))
	assert.ErrorIs(t, legacyErr, os.ErrNotExist)
	_, staleErr := os.Lstat(filepath.Join(f.root, installedDir, "stale-dir"))
	require.NoError(t, staleErr, "empty stale directory should remain")
	staleInfo, staleInfoErr := os.Lstat(filepath.Join(f.root, installedDir, "stale-dir"))
	require.NoError(t, staleInfoErr)
	assert.True(t, staleInfo.IsDir())
	afterTree := f.tree()
	for _, path := range []string{"notes/sentinel.txt", fixtureStateDir + "/sentinel.txt", "unmanaged/other.txt"} {
		assert.Equal(t, beforeSentinels[path], afterTree[path], "update changed unrelated sentinel %s", path)
	}
	assert.NotContains(t, f.read(fixtureOwnershipPath), updateLegacyPath)
	assert.NotContains(t, f.read(fixtureOwnershipPath), updateStaleDir)
	assertScratchClean(t)
}

func TestUpdateRefusesDriftInvalidPayloadUnownedReceiptAndMixedSelection(t *testing.T) {
	t.Run("remote local edit blocks before requests", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		installFixtureSkill(t, f, g, installedPayloadFiles())
		f.write(fixtureInstalledDir+"/data.txt", "edited locally\n")
		g.addCommitRef(fixtureCommitB, fixtureTreeB, installedPayloadFiles())
		before := f.tree()
		requestsBefore := len(g.requestSnapshot())
		checkReport, err := f.checkUpdates(skillapp.CheckUpdatesRequest{})
		require.NoError(t, err)
		assert.Equal(t, skillapp.UpdateStatusBlocked, updateItemFor(t, checkReport, testSharedScope, remoteID).Status)
		assert.True(t, hasConflictCode(checkReport.Conflicts, testCodeContentDrift))
		assert.Equal(t, before, f.tree(), "drift check changed tree")
		assert.Len(t, g.requestSnapshot(), requestsBefore, "blocked drift performed network")
		updateReport, err := f.update(skillapp.UpdateRequest{})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(updateReport.Conflicts, testCodeContentDrift))
		assert.Empty(t, updateReport.Committed)
		assert.Equal(t, before, f.tree(), "drift update changed tree")
		assert.Len(t, g.requestSnapshot(), requestsBefore, "blocked update performed network")
	})
	t.Run("invalid new markdown blocks update but not metadata check", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		installFixtureSkill(t, f, g, installedPayloadFiles())
		g.addCommitRef(fixtureCommitB, fixtureTreeB, []fixtureFile{
			{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
			{Path: remoteSkillDir + "/.hidden/over.md", Content: []byte(strings.Repeat(testOverLimitLine, 301))},
		})
		before := f.tree()
		checkReport, err := f.checkUpdates(skillapp.CheckUpdatesRequest{})
		require.NoError(t, err)
		assert.Empty(t, checkReport.Conflicts)
		assert.Equal(t, skillapp.UpdateStatusAvailable, updateItemFor(t, checkReport, testSharedScope, remoteID).Status)
		assert.Equal(t, before, f.tree(), "metadata check changed tree")
		updateReport, err := f.update(skillapp.UpdateRequest{})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(updateReport.Conflicts, testCodeMarkdownOverLimit))
		assert.Empty(t, updateReport.Committed)
		assert.Equal(t, before, f.tree(), "invalid markdown update changed tree")
		assertScratchClean(t)
	})
	t.Run("selected link in new tree blocks update", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		installFixtureSkill(t, f, g, installedPayloadFiles())
		content := []byte(remoteSkillBody)
		entries := []map[string]any{
			blobTreeEntry(remoteSkillDir+"/SKILL.md", content, false),
			kindTreeEntry(remoteSkillDir+"/link", "120000", fixtureBlobKind),
		}
		addCustomRepo(g, fixtureCommitB, fixtureTreeB, entries, map[string][]byte{fixtureSkillMapKey: content})
		before := f.tree()
		updateReport, err := f.update(skillapp.UpdateRequest{})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(updateReport.Conflicts, testCodeResourceSpecial))
		assert.Equal(t, before, f.tree(), "link update changed tree")
		assertScratchClean(t)
	})
	t.Run("moved ownership receipt blocks update", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		installFixtureSkill(t, f, g, installedPayloadFiles())
		receipt := strings.Replace(f.read(fixtureOwnershipPath), `"target":"`+fixtureInstalledDir+`"`, `"target":"skills/shared/moved"`, 1)
		require.NotEqual(t, f.read(fixtureOwnershipPath), receipt)
		f.write(fixtureOwnershipPath, receipt)
		g.addCommitRef(fixtureCommitB, fixtureTreeB, installedPayloadFiles())
		before := f.tree()
		updateReport, err := f.update(skillapp.UpdateRequest{})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(updateReport.Conflicts, "skill.ownership_mismatch"))
		assert.Empty(t, updateReport.Committed)
		assert.Equal(t, before, f.tree(), "unowned update changed tree")
	})
	t.Run("ambiguous case destination blocks update", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		initial := append(installedPayloadFiles(), fixtureFile{
			Path: remoteSkillDir + "/docs/guide.md", Content: []byte("# Docs\n"),
		})
		installFixtureSkill(t, f, g, initial)
		g.addCommitRef(fixtureCommitB, fixtureTreeB, []fixtureFile{
			{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
			{Path: remoteSkillDir + "/Docs/new.md", Content: []byte("# Docs\n")},
		})
		before := f.tree()
		updateReport, err := f.update(skillapp.UpdateRequest{})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(updateReport.Conflicts, "skill.update_target"))
		assert.Equal(t, before, f.tree(), "target collision update changed tree")
	})
	t.Run("mixed valid and invalid selection refuses all writes", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		alphaSkill := []byte(validSkillContent(updateAlphaID, testAlphaDescription, testAlphaHeading))
		betaSkill := []byte(validSkillContent(updateBetaID, testBetaDescription, testBetaHeading))
		g.addCommitRef(fixtureCommitA, fixtureTreeA, []fixtureFile{
			{Path: updateAlphaID + "/" + fixtureSkillFileName, Content: alphaSkill},
			{Path: updateBetaID + "/" + fixtureSkillFileName, Content: betaSkill},
		})
		report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope, All: true})
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "two install report=%#v", report)
		validNew := []byte(validSkillContent(updateAlphaID, testAlphaDescription, "# alpha updated"))
		invalidBeta := []byte("---\nname: beta\n---\n# missing description\n")
		g.addCommitRef(fixtureCommitB, fixtureTreeB, []fixtureFile{
			{Path: updateAlphaID + "/" + fixtureSkillFileName, Content: validNew},
			{Path: updateBetaID + "/" + fixtureSkillFileName, Content: invalidBeta},
		})
		before := f.tree()
		updateReport, err := f.update(skillapp.UpdateRequest{All: true})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(updateReport.Conflicts, testCodeMetadataDescription))
		assert.Empty(t, updateReport.Committed)
		assert.Equal(t, before, f.tree(), "mixed selection update changed tree")
		assertScratchClean(t)
	})
}
