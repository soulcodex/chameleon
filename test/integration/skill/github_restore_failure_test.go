package skill_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

func TestLockedRestoreNeverFallsBackWhenLockedObjectIsMissing(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := installedPayloadFiles()
	installFixtureSkill(t, f, g, files)
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	installedDir := fixtureInstalledDir
	require.NoError(t, os.RemoveAll(filepath.Join(f.root, installedDir)))
	g.addCommitRef(fixtureCommitB, fixtureTreeB, []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte("---\nname: latest\ndescription: Latest\n---\n# Latest\n")},
	})
	g.deleteRoute(fixtureCommitPath + fixtureCommitA)
	refHits := g.hitCount(fixtureRefPrefix + "heads/main")
	_, err := f.restoreLocked(skillapp.RestoreRequest{})
	require.ErrorIs(t, err, skillapp.ErrAcquisitionNotFound)
	assert.Equal(t, refHits, g.hitCount(fixtureRefPrefix+"heads/main"))
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	_, statErr := os.Lstat(filepath.Join(f.root, installedDir))
	assert.ErrorIs(t, statErr, os.ErrNotExist, "missing locked object wrote payload")
	assertScratchClean(t)
}

func TestLockedRestoreRejectsBlobContentSizeAndCommitIdentityMismatch(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := installedPayloadFiles()
	installFixtureSkill(t, f, g, files)
	installedDir := fixtureInstalledDir
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	require.NoError(t, os.RemoveAll(filepath.Join(f.root, installedDir)))
	skillBlob := fixtureBlobID([]byte(remoteSkillBody))
	wrongContent := []byte(strings.Repeat("x", len(remoteSkillBody)))
	g.setRoute(fixtureBlobPrefix+skillBlob, fixtureRoute{body: wrongContent, contentType: fixtureOctetContentType})
	_, err := f.restoreLocked(skillapp.RestoreRequest{})
	require.ErrorIs(t, err, skillapp.ErrAcquisitionBlobMismatch)
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	_, statErr := os.Lstat(filepath.Join(f.root, installedDir))
	assert.ErrorIs(t, statErr, os.ErrNotExist, "mismatched blob wrote payload")
	assertScratchClean(t)

	g.setRoute(fixtureCommitPath+fixtureCommitA, fixtureRoute{
		body:        []byte(`{"sha":"` + fixtureCommitB + `","tree":{"sha":"` + fixtureTreeA + `"}}`),
		contentType: fixtureJSONContentType,
	})
	_, err = f.restoreLocked(skillapp.RestoreRequest{})
	require.ErrorIs(t, err, skillapp.ErrAcquisitionMalformed)
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assertScratchClean(t)
}

func TestLockedRestoreRejectsUnsupportedHostAndDeclarationMismatch(t *testing.T) {
	f, g := newGitHubSkillFixture(t)
	f.writeMode(testManifestFile, remoteManifest(true), testFileMode)
	f.write(remoteInstalledDir+"/SKILL.md", remoteSkillMD)
	f.writeMode(remoteInstalledDir+"/bin/tool.sh", remoteTool, testExecMode)
	f.write(testLockFile, remoteLockJSON)
	before := f.tree()
	_, err := f.restoreLocked(skillapp.RestoreRequest{Key: remoteWorkScope + "/" + remoteID})
	require.ErrorIs(t, err, skilldomain.ErrUnsupportedRepository)
	assert.Equal(t, before, f.tree(), "unsupported host restore changed tree")
	assert.Empty(t, g.requestSnapshot())
	assertScratchClean(t)

	fInstalled, gInstalled := newGitHubManifestFixture(t)
	installFixtureSkill(t, fInstalled, gInstalled, installedPayloadFiles())
	manifest := strings.Replace(fInstalled.read(testManifestFile), fixtureDefaultRefLine, "ref: refs/heads/other", 1)
	fInstalled.writeMode(testManifestFile, manifest, testFileMode)
	beforeMismatch := fInstalled.tree()
	requestsBefore := len(gInstalled.requestSnapshot())
	report, err := fInstalled.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "declaration mismatch restore report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "lock.declaration_mismatch"))
	assert.Equal(t, beforeMismatch, fInstalled.tree(), "declaration mismatch restore changed tree")
	assert.Len(t, gInstalled.requestSnapshot(), requestsBefore, "declaration mismatch restore performed acquisition")

	fEmptyLock, gEmptyLock := newGitHubManifestFixture(t)
	installFixtureSkill(t, fEmptyLock, gEmptyLock, installedPayloadFiles())
	fEmptyLock.write(testLockFile, emptyLockJSON())
	beforeEmpty := fEmptyLock.tree()
	report, err = fEmptyLock.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing lock entry restore report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, testCodeEntryMissing))
	assert.Equal(t, beforeEmpty, fEmptyLock.tree(), "missing lock entry restore changed tree")
}
