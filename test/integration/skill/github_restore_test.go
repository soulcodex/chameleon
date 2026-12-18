package skill_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

func installedPayloadFiles() []fixtureFile {
	return []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/data.txt", Content: []byte("payload data\n")},
		{Path: remoteSkillDir + "/bin/tool.sh", Content: []byte(remoteScriptBody), Executable: true},
		{Path: remoteSkillDir + "/.hidden/note.txt", Content: []byte(remoteHiddenBody)},
	}
}

func installFixtureSkill(t *testing.T, f *fixture, g *githubFixture, files []fixtureFile) {
	t.Helper()
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "initial install report=%#v", report)
}

func TestLockedRestoreIsImmutableAndHandlesMissingPayloadOwnership(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := installedPayloadFiles()
	installFixtureSkill(t, f, g, files)
	installedDir := fixtureInstalledDir
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	payloadBefore := snapshotPayload(t, f.root, installedDir)

	g.addCommitRef(fixtureCommitB, fixtureTreeB, []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte("---\nname: changed\ndescription: Latest\n---\n# Changed\n")},
	})
	refHitsBefore := g.hitCount(fixtureRefPrefix + "heads/main")
	report, err := f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "locked no-op report=%#v", report)
	assert.Empty(t, report.Committed)
	assert.Equal(t, refHitsBefore, g.hitCount(fixtureRefPrefix+"heads/main"), "locked restore resolved a branch tip")
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assert.Equal(t, payloadBefore, snapshotPayload(t, f.root, installedDir))
	assertScratchClean(t)

	require.NoError(t, os.Remove(filepath.Join(f.root, fixtureStateDir, fixtureOwnershipFile)))
	report, err = f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "complete payload without receipt report=%#v", report)
	assert.Empty(t, report.Committed)
	_, statErr := os.Lstat(filepath.Join(f.root, fixtureStateDir, fixtureOwnershipFile))
	assert.ErrorIs(t, statErr, os.ErrNotExist, "restore adopted ownership for complete payload")
	f.write(fixtureOwnershipPath, receiptBefore)

	f.remove(installedDir + "/data.txt")
	report, err = f.restoreLocked(skillapp.RestoreRequest{Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "partial restore report=%#v", report)
	assert.Contains(t, summarizeActions(report.Committed), "create "+installedDir+"/data.txt")
	assert.Equal(t, "payload data\n", f.read(installedDir+"/data.txt"))
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assert.Equal(t, refHitsBefore, g.hitCount(fixtureRefPrefix+"heads/main"), "partial restore resolved a branch tip")

	require.NoError(t, os.RemoveAll(filepath.Join(f.root, installedDir)))
	report, err = f.restoreLocked(skillapp.RestoreRequest{Key: testSharedScope + "/" + remoteID})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "whole missing restore report=%#v", report)
	assert.Equal(t, payloadBefore, snapshotPayload(t, f.root, installedDir))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, refHitsBefore, g.hitCount(fixtureRefPrefix+"heads/main"), "whole missing restore resolved a branch tip")

	require.NoError(t, os.RemoveAll(filepath.Join(f.root, installedDir)))
	require.NoError(t, os.Remove(filepath.Join(f.root, fixtureStateDir, fixtureOwnershipFile)))
	report, err = f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "whole missing without receipt report=%#v", report)
	assert.Equal(t, payloadBefore, snapshotPayload(t, f.root, installedDir))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assertScratchClean(t)
}

func TestLockedRestoreRefusesPartialWithoutOwnershipAndChangedExtraFiles(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	installFixtureSkill(t, f, g, installedPayloadFiles())
	installedDir := fixtureInstalledDir
	require.NoError(t, os.Remove(filepath.Join(f.root, fixtureStateDir, fixtureOwnershipFile)))
	f.remove(installedDir + "/data.txt")
	before := f.tree()
	report, err := f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "partial without receipt report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.restore_ownership_required"))
	assert.Equal(t, before, f.tree(), "partial without receipt changed tree")

	fChanged, gChanged := newGitHubManifestFixture(t)
	installFixtureSkill(t, fChanged, gChanged, installedPayloadFiles())
	fChanged.write(installedDir+"/data.txt", "changed locally\n")
	beforeChanged := fChanged.tree()
	report, err = fChanged.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "changed payload report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.restore_changed_payload"))
	assert.Equal(t, beforeChanged, fChanged.tree(), "changed payload restore changed tree")

	fExtra, gExtra := newGitHubManifestFixture(t)
	installFixtureSkill(t, fExtra, gExtra, installedPayloadFiles())
	fExtra.write(installedDir+"/extra.txt", "extra\n")
	beforeExtra := fExtra.tree()
	report, err = fExtra.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "extra payload report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.restore_extra_payload"))
	assert.Equal(t, beforeExtra, fExtra.tree(), "extra payload restore changed tree")

	fMode, gMode := newGitHubManifestFixture(t)
	installFixtureSkill(t, fMode, gMode, installedPayloadFiles())
	fMode.chmod(installedDir+"/bin/tool.sh", 0o644)
	beforeMode := fMode.tree()
	report, err = fMode.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "mode changed payload report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.restore_changed_payload"))
	assert.Equal(t, beforeMode, fMode.tree(), "mode changed restore changed tree")
}

func TestLockedRestoreSelectionNarrowsAndUnrelatedLockEvidenceBlocks(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := append(installedPayloadFiles(),
		fixtureFile{Path: "other/SKILL.md", Content: []byte(remoteSkillBody)},
		fixtureFile{Path: "other/data.txt", Content: []byte("other\n")},
	)
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	report, err := f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, All: true,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "two install report=%#v", report)
	require.NoError(t, os.RemoveAll(filepath.Join(f.root, "skills/shared/other")))
	report, err = f.restoreLocked(skillapp.RestoreRequest{Key: testSharedScope + "/other"})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "narrow restore report=%#v", report)
	assert.Equal(t, remoteSkillBody, f.read("skills/shared/other/SKILL.md"))
	assert.Equal(t, remoteSkillBody, f.read(fixtureInstalledSkillPath))
	report, err = f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "default restore report=%#v", report)

	f.write(fixtureLocalSkillPath, validSkillContent(testLocalReviewID, fixtureLocalDescription, "# Local"))
	report, err = f.declare(testLocalReviewID, testSharedScope, testLocalReviewID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "local declare report=%#v", report)
	f.write(fixtureLocalSkillPath, "drifted local\n")
	before := f.tree()
	report, err = f.restoreLocked(skillapp.RestoreRequest{Key: testSharedScope + "/other"})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "unrelated drift restore report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "lock.content_drift"))
	assert.Equal(t, before, f.tree(), "unrelated drift restore changed tree")
}

func TestLockedRestoreChangedScopePathPreservesOldTargetAndCreatesNewOwnership(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	installFixtureSkill(t, f, g, installedPayloadFiles())
	oldPayload := snapshotPayload(t, f.root, fixtureInstalledDir)
	manifest := strings.Replace(
		f.read(testManifestFile), "shared: {path: shared}", "shared: {path: relocated}", 1,
	)
	f.writeMode(testManifestFile, manifest, testFileMode)
	lockBefore := f.read(testLockFile)
	report, err := f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "relocated restore report=%#v", report)
	assert.Equal(t, oldPayload, snapshotPayload(t, f.root, fixtureInstalledDir), "old target was modified")
	assert.Equal(t, remoteSkillBody, f.read("skills/relocated/remote-review/SKILL.md"))
	assert.Equal(t, remoteScriptBody, f.read("skills/relocated/remote-review/bin/tool.sh"))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	var receipt struct {
		Entries []struct {
			Target string `json:"target"`
		} `json:"entries"`
	}
	require.NoError(t, json.Unmarshal([]byte(f.read(fixtureOwnershipPath)), &receipt))
	require.Len(t, receipt.Entries, 1)
	assert.Equal(t, "skills/relocated/remote-review", receipt.Entries[0].Target)
	assertScratchClean(t)
}

func snapshotPayload(t *testing.T, root, rel string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	base := filepath.Join(root, filepath.FromSlash(rel))
	err := filepath.WalkDir(base, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		relative, relErr := filepath.Rel(base, path)
		if relErr != nil {
			return relErr
		}
		info, infoErr := entry.Info()
		if infoErr != nil {
			return infoErr
		}
		if entry.IsDir() {
			snapshot[filepath.ToSlash(relative)] = "dir:" + info.Mode().Perm().String()
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		snapshot[filepath.ToSlash(relative)] = info.Mode().Perm().String() + ":" + string(data)
		return nil
	})
	require.NoError(t, err)
	return snapshot
}
