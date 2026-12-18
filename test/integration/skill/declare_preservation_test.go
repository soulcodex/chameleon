package skill_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	firstLocalID    = "first-local"
	secondLocalID   = "second-local"
	firstLocalData  = "skills/shared/first-local/data.txt"
	firstLocalMain  = "skills/shared/first-local/SKILL.md"
	firstLocalV2    = "first-v2"
	secondLocalMain = "skills/shared/second-local/SKILL.md"
)

func TestDeclareRefusesPriorLocalDriftWithoutRefresh(t *testing.T) {
	f := newFixture(t)
	scopes, profiles := defaultScopesProfiles()
	writeBaseManifest(f, scopes, profiles, emptyEntriesBlock())
	f.write(testLockFile, emptyLockJSON())
	f.write(firstLocalMain, validSkillContent(firstLocalID, testFirstDescription, testFirstBody))
	f.write(firstLocalData, testOriginalData)
	f.write(secondLocalMain, validSkillContent(secondLocalID, testSecondDescription, testSecondBody))

	report, err := f.declare(firstLocalID, testSharedScope, firstLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "first declaration into empty lock report=%#v", report)
	checkReport := f.check()
	assert.False(t, checkReport.HasErrors(), "initial check errors=%#v", checkReport.Errors)

	f.write(firstLocalData, "drifted data\n")
	checkReport = f.check()
	require.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift))
	priorLock := f.read(testLockFile)
	before := f.tree()
	for _, dryRun := range []bool{true, false} {
		report, err := f.declare(secondLocalID, testSharedScope, secondLocalID, "", dryRun)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "declare with prior drift dryRun=%t report=%#v", dryRun, report)
		assert.Equal(t, dryRun, report.DryRun)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeContentDrift), testConflictFormat, report.Conflicts)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Empty(t, report.Failed)
		assert.Empty(t, report.Remaining)
		assert.Equal(t, before, f.tree(), "dryRun=%t refused declare changed tree", dryRun)
		assert.Equal(t, priorLock, f.read(testLockFile))
	}
	checkReport = f.check()
	assert.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift), "prior drift disappeared without skill lock")

	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "explicit local relock report=%#v", report)
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "check after explicit relock errors=%#v", checkReport.Errors)
	relocked := f.read(testLockFile)
	priorFirst := lockEntryMap(t, relocked, testSharedScope, firstLocalID)

	report, err = f.declare(secondLocalID, testSharedScope, secondLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare after explicit relock report=%#v", report)
	updated := f.read(testLockFile)
	assert.Equal(t, priorFirst, lockEntryMap(t, updated, testSharedScope, firstLocalID))
	secondEntry := lockEntryMap(t, updated, testSharedScope, secondLocalID)
	assert.Equal(t, secondLocalID, secondEntry["id"])
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "final check errors=%#v", checkReport.Errors)
}

func TestDeclareRefusesStaleLocalIntentWithoutRefresh(t *testing.T) {
	f := newFixture(t)
	scopes, profiles := defaultScopesProfiles()
	writeBaseManifest(f, scopes, profiles, emptyEntriesBlock())
	f.write(firstLocalMain, validSkillContent(firstLocalID, testFirstDescription, testFirstBody))
	f.write(firstLocalData, testOriginalData)
	f.write(secondLocalMain, validSkillContent(secondLocalID, testSecondDescription, testSecondBody))

	report, err := f.declare(firstLocalID, testSharedScope, firstLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "first declaration report=%#v", report)
	f.write("skills/shared/"+firstLocalV2+"/SKILL.md", validSkillContent(firstLocalID, testFirstDescription, testFirstBody))
	f.write("skills/shared/"+firstLocalV2+"/data.txt", testOriginalData)
	manifest := strings.Replace(f.read(testManifestFile), "        path: "+firstLocalID+"\n", "        path: "+firstLocalV2+"\n", 1)
	require.NotEqual(t, manifest, f.read(testManifestFile))
	f.writeMode(testManifestFile, manifest, testFileMode)
	checkReport := f.check()
	require.True(t, hasFindingCode(checkReport.Errors, testCodeDeclMismatch))

	priorLock := f.read(testLockFile)
	before := f.tree()
	for _, dryRun := range []bool{true, false} {
		report, err := f.declare(secondLocalID, testSharedScope, secondLocalID, "", dryRun)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "declare with stale intent dryRun=%t report=%#v", dryRun, report)
		assert.Equal(t, dryRun, report.DryRun)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeDeclMismatch), testConflictFormat, report.Conflicts)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Equal(t, before, f.tree(), "dryRun=%t refused stale declare changed tree", dryRun)
		assert.Equal(t, priorLock, f.read(testLockFile))
	}
	checkReport = f.check()
	assert.True(t, hasFindingCode(checkReport.Errors, testCodeDeclMismatch), "stale declaration disappeared without skill lock")

	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "explicit relock after intent change report=%#v", report)
	relocked := f.read(testLockFile)
	priorFirst := lockEntryMap(t, relocked, testSharedScope, firstLocalID)
	source, ok := priorFirst["source"].(map[string]any)
	require.True(t, ok, "prior source shape=%#v", priorFirst["source"])
	assert.Equal(t, firstLocalV2, source["path"])
	report, err = f.declare(secondLocalID, testSharedScope, secondLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare after explicit intent relock report=%#v", report)
	assert.Equal(t, priorFirst, lockEntryMap(t, f.read(testLockFile), testSharedScope, firstLocalID))
	assert.False(t, f.check().HasErrors())
}

func TestDeclareRefusesMissingExistingLocalResolution(t *testing.T) {
	f := newFixture(t)
	scopes, profiles := defaultScopesProfiles()
	writeBaseManifest(f, scopes, profiles, emptyEntriesBlock())
	f.write(firstLocalMain, validSkillContent(firstLocalID, testFirstDescription, testFirstBody))
	f.write(firstLocalData, testOriginalData)
	f.write(secondLocalMain, validSkillContent(secondLocalID, testSecondDescription, testSecondBody))

	report, err := f.declare(firstLocalID, testSharedScope, firstLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "first declaration with missing lock report=%#v", report)
	f.remove(testLockFile)

	beforeMissing := f.tree()
	for _, dryRun := range []bool{true, false} {
		report, err := f.declare(secondLocalID, testSharedScope, secondLocalID, "", dryRun)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "declare with missing lock dryRun=%t report=%#v", dryRun, report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeMissingLock), testConflictFormat, report.Conflicts)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Equal(t, beforeMissing, f.tree(), "dryRun=%t missing-lock declare changed tree", dryRun)
	}

	f.write(testLockFile, emptyLockJSON())
	beforeEmpty := f.tree()
	for _, dryRun := range []bool{true, false} {
		report, err := f.declare(secondLocalID, testSharedScope, secondLocalID, "", dryRun)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "declare with missing entry dryRun=%t report=%#v", dryRun, report)
		assert.True(t, hasConflictCode(report.Conflicts, "lock.entry_missing"), testConflictFormat, report.Conflicts)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Equal(t, beforeEmpty, f.tree(), "dryRun=%t missing-entry declare changed tree", dryRun)
	}

	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "explicit lock for existing local declaration report=%#v", report)
	checkReport := f.check()
	assert.False(t, checkReport.HasErrors(), "check after explicit lock errors=%#v", checkReport.Errors)
	report, err = f.declare(secondLocalID, testSharedScope, secondLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare after explicit lock report=%#v", report)
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "final check errors=%#v", checkReport.Errors)
}

func TestDeclarePreservesPriorLocalAndRemoteEntriesAfterExplicitRelock(t *testing.T) {
	f := setupRemoteFixture(t)
	localDir := remoteContainer + "/work-root/" + firstLocalID
	secondDir := remoteContainer + "/work-root/" + secondLocalID
	f.write(localDir+"/SKILL.md", validSkillContent(firstLocalID, testFirstDescription, testFirstBody))
	f.write(localDir+"/data.txt", testOriginalData)
	f.write(secondDir+"/SKILL.md", validSkillContent(secondLocalID, testSecondDescription, testSecondBody))

	report, err := f.declare(firstLocalID, remoteWorkScope, firstLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare local with remote pin report=%#v", report)
	checkReport := f.check()
	assert.False(t, checkReport.HasErrors(), "initial remote/local check errors=%#v", checkReport.Errors)

	f.write(localDir+"/data.txt", "drifted local data\n")
	checkReport = f.check()
	require.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift))
	priorLock := f.read(testLockFile)
	before := f.tree()
	for _, dryRun := range []bool{true, false} {
		report, err := f.declare(secondLocalID, remoteWorkScope, secondLocalID, "", dryRun)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "declare with local drift and remote pin dryRun=%t report=%#v", dryRun, report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeContentDrift), testConflictFormat, report.Conflicts)
		assert.Empty(t, report.Proposed)
		assert.Empty(t, report.Committed)
		assert.Equal(t, before, f.tree(), "dryRun=%t refused declare changed tree", dryRun)
		assert.Equal(t, priorLock, f.read(testLockFile))
	}
	require.True(t, hasFindingCode(f.check().Errors, testCodeContentDrift))

	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "explicit relock with remote pin report=%#v", report)
	relocked := f.read(testLockFile)
	assert.Contains(t, relocked, remoteLockEntry, "explicit relock changed remote lock entry values")
	priorRemote := lockEntryMap(t, relocked, remoteWorkScope, remoteID)
	priorFirst := lockEntryMap(t, relocked, remoteWorkScope, firstLocalID)
	assert.False(t, f.check().HasErrors())

	report, err = f.declare(secondLocalID, remoteWorkScope, secondLocalID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare after explicit relock report=%#v", report)
	updated := f.read(testLockFile)
	assert.Equal(t, priorRemote, lockEntryMap(t, updated, remoteWorkScope, remoteID))
	assert.Equal(t, priorFirst, lockEntryMap(t, updated, remoteWorkScope, firstLocalID))
	assert.Equal(t, secondLocalID, lockEntryMap(t, updated, remoteWorkScope, secondLocalID)["id"])
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "final remote/local check errors=%#v", checkReport.Errors)
}

func lockEntryMap(t *testing.T, content, scope, id string) map[string]any {
	t.Helper()
	var document struct {
		Entries []map[string]any `json:"entries"`
	}
	require.NoError(t, json.Unmarshal([]byte(content), &document), "lock json=%q", content)
	for _, entry := range document.Entries {
		if entry["scope"] == scope && entry["id"] == id {
			return entry
		}
	}
	t.Fatalf("lock entry %s/%s not found in %s", scope, id, content)
	return nil
}
