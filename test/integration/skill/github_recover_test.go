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

const (
	recoverAlphaID   = "alpha"
	recoverBetaID    = "beta"
	recoverAlphaBody = "---\nname: alpha\ndescription: Alpha fixture\nx-custom: keep-exact\n---\n# Alpha\n"
	recoverBetaBody  = "---\nname: beta\ndescription: Beta fixture\n---\n# Beta\n"
)

func recoverFixtureFiles() []fixtureFile {
	return []fixtureFile{
		{Path: recoverAlphaID + "/" + fixtureSkillFileName, Content: []byte(recoverAlphaBody)},
		{Path: recoverAlphaID + "/data.txt", Content: []byte("alpha data\n")},
		{Path: recoverBetaID + "/" + fixtureSkillFileName, Content: []byte(recoverBetaBody)},
		{Path: recoverBetaID + "/data.txt", Content: []byte("beta data\n")},
	}
}

func lockEntries(t *testing.T, content string) []map[string]any {
	t.Helper()
	var document struct {
		SchemaVersion int              `json:"schema_version"`
		Entries       []map[string]any `json:"entries"`
	}
	require.NoError(t, json.Unmarshal([]byte(content), &document), "lock json=%q", content)
	require.Equal(t, 1, document.SchemaVersion)
	return document.Entries
}

func TestRecoverMetadataBuildsMissingLockIncrementallyWithoutOwnership(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := recoverFixtureFiles()
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope, All: true})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testReportInitialInstall, report)
	manifestBefore := f.read(testManifestFile)
	alphaBefore := snapshotPayload(t, f.root, "skills/shared/"+recoverAlphaID)
	betaBefore := snapshotPayload(t, f.root, "skills/shared/"+recoverBetaID)
	f.remove(testLockFile)
	require.NoError(t, os.Remove(filepath.Join(f.root, fixtureStateDir, fixtureOwnershipFile)))

	report, err = f.recoverMetadata(skillapp.RecoverRequest{
		Key: testSharedScope + "/" + recoverAlphaID, Source: fixtureRepoURL,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "recover alpha report=%#v", report)
	assert.Contains(t, summarizeActions(report.Committed), "create "+testLockFile)
	entries := lockEntries(t, f.read(testLockFile))
	require.Len(t, entries, 1)
	assert.Equal(t, recoverAlphaID, entries[0]["id"])
	assert.Equal(t, fixtureCommitA, entries[0]["source"].(map[string]any)["resolved_commit"])
	alphaEntry := entries[0]
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, alphaBefore, snapshotPayload(t, f.root, "skills/shared/"+recoverAlphaID))
	assert.Equal(t, betaBefore, snapshotPayload(t, f.root, "skills/shared/"+recoverBetaID))
	_, receiptErr := os.Lstat(filepath.Join(f.root, fixtureStateDir, fixtureOwnershipFile))
	assert.ErrorIs(t, receiptErr, os.ErrNotExist, "recovery manufactured ownership receipt")
	checkReport := f.check()
	assert.True(t, hasFindingCode(checkReport.Errors, testCodeEntryMissing), testReportCheckErrors, checkReport.Errors)
	assert.False(t, hasFindingCode(checkReport.Errors, testCodeMissingLock), "recovery left lock missing")

	report, err = f.recoverMetadata(skillapp.RecoverRequest{
		Key: testSharedScope + "/" + recoverBetaID, Source: fixtureRepoURL,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "recover beta report=%#v", report)
	assert.Contains(t, summarizeActions(report.Committed), "replace "+testLockFile)
	entries = lockEntries(t, f.read(testLockFile))
	require.Len(t, entries, 2)
	assert.Equal(t, recoverAlphaID, entries[0]["id"])
	assert.Equal(t, alphaEntry, entries[0], "later recovery changed unselected lock record")
	assert.Equal(t, recoverBetaID, entries[1]["id"])
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, alphaBefore, snapshotPayload(t, f.root, "skills/shared/"+recoverAlphaID))
	assert.Equal(t, betaBefore, snapshotPayload(t, f.root, "skills/shared/"+recoverBetaID))
	assert.False(t, f.check().HasErrors(), "check after recovery errors=%#v", f.check().Errors)
	assert.Greater(t, g.hitCount(fixtureTreePrefix+fixtureTreeA), 0)
	assertScratchClean(t)
}

func TestRecoverMetadataPreservesExistingValidSelectedPinAndUnknownFrontmatter(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	unknownContent := "---\nname: remote-review\ndescription: Remote fixture\nx-unknown: keep-exact\n---\n# Remote body\n"
	files := installedPayloadFiles()
	files[0] = fixtureFile{Path: remoteSkillDir + "/SKILL.md", Content: []byte(unknownContent)}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testReportInstall, report)
	unknownBefore := f.read(fixtureInstalledDir + "/SKILL.md")
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	manifestBefore := f.read(testManifestFile)
	payloadBefore := snapshotPayload(t, f.root, fixtureInstalledDir)
	g.addCommitRef(fixtureCommitC, fixtureTreeC, files)
	report, err = f.recoverMetadata(skillapp.RecoverRequest{
		Key: testSharedScope + "/" + remoteID, Source: fixtureRepoURL, Ref: fixtureCommitC,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "no-op recover report=%#v", report)
	assert.Empty(t, report.Committed)
	assert.Equal(t, lockBefore, f.read(testLockFile), "recovery advanced existing valid pin")
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assert.Equal(t, payloadBefore, snapshotPayload(t, f.root, fixtureInstalledDir))
	assert.Equal(t, unknownBefore, f.read(fixtureInstalledDir+"/SKILL.md"))
	assertScratchClean(t)
}

func TestRecoverMetadataRefusesMismatchesAndInvalidExistingLocks(t *testing.T) {
	t.Run("candidate source mismatch", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		installFixtureSkill(t, f, g, installedPayloadFiles())
		before := f.tree()
		requestsBefore := len(g.requestSnapshot())
		report, err := f.recoverMetadata(skillapp.RecoverRequest{
			Key: testSharedScope + "/" + remoteID, Source: "acme/other-repo",
		})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.recover_source_mismatch"), testConflictFormat, report.Conflicts)
		assert.Equal(t, before, f.tree(), "source mismatch recovery changed tree")
		assert.Len(t, g.requestSnapshot(), requestsBefore)
	})
	t.Run("exact selector mismatch", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		files := installedPayloadFiles()
		g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
		report, err := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Ref: fixtureCommitA,
		})
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), testReportInstall, report)
		f.remove(testLockFile)
		g.addCommitRef(fixtureCommitB, fixtureTreeB, files)
		before := f.tree()
		report, err = f.recoverMetadata(skillapp.RecoverRequest{
			Key: testSharedScope + "/" + remoteID, Source: fixtureRepoURL, Ref: fixtureCommitB,
		})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.recover_selector_mismatch"), testConflictFormat, report.Conflicts)
		assert.Equal(t, before, f.tree(), "selector mismatch recovery changed tree")
		_, statErr := os.Lstat(filepath.Join(f.root, testLockFile))
		assert.ErrorIs(t, statErr, os.ErrNotExist)
		assertScratchClean(t)
	})
	t.Run("candidate payload mismatch", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		installFixtureSkill(t, f, g, installedPayloadFiles())
		targetBefore := snapshotPayload(t, f.root, fixtureInstalledDir)
		f.remove(testLockFile)
		changed := installedPayloadFiles()
		changed[0] = fixtureFile{Path: remoteSkillDir + "/SKILL.md", Content: []byte("---\nname: changed\ndescription: Changed\n---\n# Changed\n")}
		g.addCommitRef(fixtureCommitB, fixtureTreeB, changed)
		before := f.tree()
		report, err := f.recoverMetadata(skillapp.RecoverRequest{
			Key: testSharedScope + "/" + remoteID, Source: fixtureRepoURL,
		})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.recover_payload_mismatch"), testConflictFormat, report.Conflicts)
		assert.Equal(t, before, f.tree(), "payload mismatch recovery changed tree")
		assert.Equal(t, targetBefore, snapshotPayload(t, f.root, fixtureInstalledDir))
		assertScratchClean(t)
	})
	invalidLocks := []struct {
		name     string
		content  string
		wantCode string
	}{
		{name: "malformed lock", content: "{", wantCode: "lock.invalid_json"},
		{name: "unknown version", content: `{"schema_version":2,"entries":[]}` + "\n", wantCode: "lock.schema_invalid"},
		{
			name:     "duplicate key",
			content:  `{"schema_version":1,"schema_version":1,"entries":[]}` + "\n",
			wantCode: "lock.duplicate_key",
		},
	}
	for _, testCase := range invalidLocks {
		t.Run(testCase.name, func(t *testing.T) {
			f, g := newGitHubManifestFixture(t)
			installFixtureSkill(t, f, g, installedPayloadFiles())
			f.write(testLockFile, testCase.content)
			before := f.tree()
			requestsBefore := len(g.requestSnapshot())
			report, err := f.recoverMetadata(skillapp.RecoverRequest{
				Key: testSharedScope + "/" + remoteID, Source: fixtureRepoURL,
			})
			require.NoError(t, err)
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode), testConflictFormat, report.Conflicts)
			assert.Equal(t, before, f.tree(), "invalid lock recovery changed tree")
			assert.Equal(t, testCase.content, f.read(testLockFile))
			assert.Len(t, g.requestSnapshot(), requestsBefore)
		})
	}
	t.Run("existing selected lock pin conflicts with installed payload", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		installFixtureSkill(t, f, g, installedPayloadFiles())
		entry := lockEntryMap(t, f.read(testLockFile), testSharedScope, remoteID)
		oldDigest := entry["content_sha256"].(string)
		conflicting := strings.Replace(f.read(testLockFile), oldDigest, strings.Repeat("0", 64), 1)
		require.NotEqual(t, oldDigest, strings.Repeat("0", 64))
		f.write(testLockFile, conflicting)
		before := f.tree()
		report, err := f.recoverMetadata(skillapp.RecoverRequest{
			Key: testSharedScope + "/" + remoteID, Source: fixtureRepoURL,
		})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.recover_lock_conflict"), testConflictFormat, report.Conflicts)
		assert.Equal(t, before, f.tree(), "conflicting lock recovery changed tree")
		assert.Equal(t, conflicting, f.read(testLockFile))
	})
}
