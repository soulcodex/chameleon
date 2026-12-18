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

func TestInstallRefusesUnknownExistingFilesAndDuplicateMembership(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/data.txt", Content: []byte("data\n")},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	f.write(fixtureInstalledSkillPath, remoteSkillBody)
	before := f.tree()
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "existing file install report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.install_target_exists"))
	assert.Equal(t, before, f.tree(), "existing target refusal changed tree")
	assertScratchClean(t)

	fDir, gDir := newGitHubManifestFixture(t)
	gDir.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	require.NoError(t, os.MkdirAll(filepath.Join(fDir.root, "skills/shared/remote-review/empty-sub"), 0o755))
	report, err = fDir.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "existing empty dirs report=%#v", report)
	assert.Equal(t, remoteSkillBody, fDir.read(fixtureInstalledSkillPath))
	info, statErr := os.Lstat(filepath.Join(fDir.root, "skills/shared/remote-review/empty-sub"))
	require.NoError(t, statErr)
	assert.True(t, info.IsDir(), "existing empty subdirectory was not preserved")
	beforeDuplicate := fDir.tree()
	report, err = fDir.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "duplicate install report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.duplicate_entry"))
	assert.Equal(t, beforeDuplicate, fDir.tree(), "duplicate membership changed tree")
}

func TestInstallPreservesPriorLocalAndRemoteLockEntries(t *testing.T) {
	f, g := newGitHubSkillFixture(t)
	files := []fixtureFile{
		{Path: "skills/remote-new/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: "skills/remote-new/data.txt", Content: []byte("new remote\n")},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	manifest := "# keep remote comment\n" +
		"api_version: chameleon.soulcodex.link/v1alpha\n" +
		"locations:\n" +
		"  skills:\n" +
		"    folder: " + remoteContainer + "\n" +
		"    scopes:\n" +
		"      shared: {path: shared-root}\n" +
		"      work: {path: work-root}\n" +
		"    profiles:\n" +
		"      default: {scopes: [shared, work]}\n" +
		"    entries:\n" + remoteEntryYAML +
		"mcp:\n  servers: []\n"
	f.writeMode(testManifestFile, manifest, testFileMode)
	f.write(remoteInstalledDir+"/SKILL.md", remoteSkillMD)
	f.writeMode(remoteInstalledDir+"/bin/tool.sh", remoteTool, testExecMode)
	f.write(testLockFile, remoteLockJSON)
	f.write(remoteContainer+"/shared-root/local-review/SKILL.md",
		validSkillContent(testLocalReviewID, fixtureLocalDescription, fixtureLocalBodyText))
	f.write(remoteContainer+"/shared-root/local-review/data.txt", fixtureLocalData)
	report, err := f.declare(testLocalReviewID, testSharedScope, testLocalReviewID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "local declare report=%#v", report)
	lockBefore := f.read(testLockFile)
	assert.Contains(t, lockBefore, remoteLockEntry)
	assert.Contains(t, lockBefore, fixtureLocalLockFragment)

	report, err = f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, ID: "remote-new",
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "install with prior lock report=%#v", report)
	manifestAfter := f.read(testManifestFile)
	assert.Contains(t, manifestAfter, "# keep remote comment")
	assert.Contains(t, manifestAfter, "id: remote-review")
	assert.Contains(t, manifestAfter, "id: local-review")
	assert.Contains(t, manifestAfter, "id: remote-new")
	lockAfter := f.read(testLockFile)
	assert.Contains(t, lockAfter, remoteLockEntry, "install rewrote prior remote lock entry")
	assert.Contains(t, lockAfter, fixtureLocalLockFragment)
	assert.Contains(t, lockAfter, `"id":"remote-new"`)
	assert.Equal(t, remoteSkillMD, f.read(remoteInstalledDir+"/SKILL.md"))
	assert.Equal(t, remoteTool, f.read(remoteInstalledDir+"/bin/tool.sh"))
	assert.Equal(t, fixtureLocalData, f.read(remoteContainer+"/shared-root/local-review/data.txt"))
	assert.Equal(t, remoteSkillBody, f.read(remoteContainer+"/shared-root/remote-new/SKILL.md"))
	assert.False(t, f.check().HasErrors(), "check after install errors=%#v", f.check().Errors)
	assertScratchClean(t)
}

func TestInstallRefusesPriorLocalDriftWithoutAcquiring(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{{Path: "remote-new/SKILL.md", Content: []byte(remoteSkillBody)}}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	f.write(fixtureLocalSkillPath,
		validSkillContent(testLocalReviewID, fixtureLocalDescription, fixtureLocalBodyText))
	f.write("skills/shared/local-review/data.txt", fixtureLocalData)
	report, err := f.declare(testLocalReviewID, testSharedScope, testLocalReviewID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts())
	f.write("skills/shared/local-review/data.txt", "local drift\n")
	before := f.tree()
	requestsBefore := len(g.requestSnapshot())
	report, err = f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, ID: "remote-new",
	})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "drifted local install report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "lock.content_drift"))
	assert.Equal(t, before, f.tree(), "drifted local install changed tree")
	assert.Len(t, g.requestSnapshot(), requestsBefore, "drifted local install performed acquisition requests")
	assertScratchClean(t)
}

func TestInstallRefusesDestinationCollisionWithExistingDeclaration(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{{Path: fixtureBetaSkillPath, Content: []byte(remoteSkillBody)}}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	f.write(fixtureLocalSkillPath,
		validSkillContent(testLocalReviewID, fixtureLocalDescription, fixtureLocalBodyText))
	report, err := f.declare(testLocalReviewID, testSharedScope, testLocalReviewID, "occupied", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts())
	before := f.tree()
	report, err = f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, ID: "remote-beta", Destination: "occupied",
	})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "destination collision report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.destination_collision"))
	assert.Equal(t, before, f.tree(), "destination collision changed tree")
	assert.True(t, strings.Contains(conflictText(report.Conflicts), "destination"))
	assertScratchClean(t)
}
