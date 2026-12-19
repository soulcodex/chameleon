package skill_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	remoteCommit       = "0123456789abcdef0123456789abcdef01234567"
	otherRemoteCommit  = "222222222222222222222222222222222222abcd"
	remoteRepository   = "https://example.invalid/team/skills.git"
	remoteSkillPath    = "skills/remote-review"
	remoteID           = "remote-review"
	remoteWorkScope    = "work"
	remoteContainer    = "team-skills"
	remoteInstalledDir = "team-skills/work-root/remote-review"
	remoteDeclSHA      = "fd0987cb238e307da368bc665dd3621d4209c25a7b5c8230a92d9ff99280c5b6"
	remoteContentSHA   = "1eb26343c44495e5de0605b0e000f1f01a02a5782d5c3a4633381276070cd8a8"
	remoteSkillMD      = "---\nname: remote-review\ndescription: Remote fixture\n---\n# Remote body\n"
	remoteTool         = "#!/bin/sh\necho remote\n"
	remoteLockEntry    = `{"scope":"work","id":"remote-review","declaration_sha256":"` + remoteDeclSHA +
		`","source":{"type":"git","repository":"` + remoteRepository + `","skill_path":"` + remoteSkillPath +
		`","requested_ref":"` + remoteCommit + `","resolved_commit":"` + remoteCommit +
		`"},"destination":"remote-review","content_sha256":"` + remoteContentSHA + `"}`
	remoteLockJSON  = `{"schema_version":1,"entries":[` + remoteLockEntry + `]}` + "\n"
	remoteRefLine   = "              ref: " + remoteCommit + "\n"
	remoteEntryYAML = "      - id: remote-review\n" +
		"        scope: work\n" +
		"        enabled: true\n" +
		"        source:\n" +
		"          type: git\n" +
		"          repository: " + remoteRepository + "\n" +
		"          skill_path: " + remoteSkillPath + "\n" +
		"          ref: " + remoteCommit + "\n" +
		"          token_env: OPTIONAL_SKILLS_TOKEN\n"
)

func remoteManifest(includeEntry bool) string {
	entries := emptyEntriesBlock()
	if includeEntry {
		entries = "    entries:\n" + remoteEntryYAML
	}
	return "# keep remote comment\n" +
		"api_version: chameleon.soulcodex.link/v1alpha\n" +
		"locations:\n" +
		"  skills:\n" +
		"    folder: " + remoteContainer + "\n" +
		"    default_profile: default\n" +
		"    scopes:\n" +
		"      work: {path: work-root}\n" +
		"    profiles:\n" +
		"      default: {scopes: [work]}\n" +
		entries +
		"mcp:\n  servers: []\n"
}

func setupRemoteFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	f.writeMode(testManifestFile, remoteManifest(true), testFileMode)
	f.write(remoteInstalledDir+"/SKILL.md", remoteSkillMD)
	f.writeMode(remoteInstalledDir+"/bin/tool.sh", remoteTool, testExecMode)
	f.write(testLockFile, remoteLockJSON)
	return f
}

func TestRemotePinIsPreservedByLocalDeclareAndRelock(t *testing.T) {
	f := setupRemoteFixture(t)
	checkReport := f.check()
	require.False(t, checkReport.HasErrors(), "remote check errors = %#v", checkReport.Errors)
	assert.Empty(t, checkReport.Warnings)

	f.write(remoteContainer+"/work-root/local-review/SKILL.md",
		validSkillContent(testLocalReviewID, fixtureLocalDescription, fixtureLocalBodyText))
	f.write(remoteContainer+"/work-root/local-review/data.txt", fixtureLocalData)
	report, err := f.declare(testLocalReviewID, remoteWorkScope, testLocalReviewID, "", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "declare with remote pin report=%#v", report)
	lock := f.read(testLockFile)
	assert.Contains(t, lock, remoteLockEntry, "declare changed remote lock entry values")
	assert.Contains(t, lock, fixtureLocalLockFragment)
	assert.Contains(t, lock, `"skill_path":"skills/remote-review"`)
	assert.NotContains(t, lock, `"skill_path":"team-skills`)
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "check after declare errors = %#v", checkReport.Errors)

	f.write(remoteContainer+"/work-root/local-review/data.txt", "local edit\n")
	beforeCheck := f.tree()
	checkReport = f.check()
	require.True(t, checkReport.HasErrors())
	assert.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift))
	assert.Equal(t, beforeCheck, f.tree(), "offline remote-preserving check changed tree")
	report, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "local relock with remote pin report=%#v", report)
	updated := f.read(testLockFile)
	assert.Contains(t, updated, remoteLockEntry, "local relock rewrote remote lock entry")
	assert.Equal(t, remoteSkillMD, f.read(remoteInstalledDir+"/SKILL.md"))
	assert.Equal(t, remoteTool, f.read(remoteInstalledDir+"/bin/tool.sh"))
	checkReport = f.check()
	assert.False(t, checkReport.HasErrors(), "check after local relock errors = %#v", checkReport.Errors)
}

func TestRemoteLockRefusesDriftSelectorOrMissingEvidenceWithoutWrites(t *testing.T) {
	t.Run("changed remote bytes", func(t *testing.T) {
		f := setupRemoteFixture(t)
		f.writeMode(remoteInstalledDir+"/bin/tool.sh", "#!/bin/sh\necho changed\n", testExecMode)
		before := f.tree()
		checkReport := f.check()
		require.True(t, hasFindingCode(checkReport.Errors, testCodeContentDrift))
		assert.Equal(t, before, f.tree(), "check changed tree")
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "changed remote bytes report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeRemoteConflict))
		assert.Equal(t, before, f.tree(), "refused remote relock changed tree")
	})
	t.Run("changed branch selector", func(t *testing.T) {
		f := setupRemoteFixture(t)
		manifest := strings.Replace(remoteManifest(true), "ref: "+remoteCommit, fixtureDefaultRefLine, 1)
		f.writeMode(testManifestFile, manifest, testFileMode)
		before := f.tree()
		checkReport := f.check()
		assert.True(t, hasFindingCode(checkReport.Errors, testCodeDeclMismatch))
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "changed selector report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeRemoteConflict))
		assert.Equal(t, before, f.tree(), "changed selector relock changed tree")
	})
	t.Run("changed commit selector", func(t *testing.T) {
		f := setupRemoteFixture(t)
		manifest := strings.Replace(remoteManifest(true), "ref: "+remoteCommit, "ref: "+otherRemoteCommit, 1)
		f.writeMode(testManifestFile, manifest, testFileMode)
		before := f.tree()
		checkReport := f.check()
		assert.True(t, hasFindingCode(checkReport.Errors, testCodeDeclMismatch), testReportCheckErrors, checkReport.Errors)
		assert.True(t, hasFindingCode(checkReport.Errors, testCodePinConflict), testReportCheckErrors, checkReport.Errors)
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "changed commit report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeRemoteConflict), testConflictFormat, report.Conflicts)
		assert.Equal(t, before, f.tree(), "changed commit relock changed tree")
	})
	t.Run("conflicting lock pin", func(t *testing.T) {
		f := setupRemoteFixture(t)
		conflicting := strings.Replace(remoteLockJSON, `"resolved_commit":"`+remoteCommit, `"resolved_commit":"`+otherRemoteCommit, 1)
		f.write(testLockFile, conflicting)
		before := f.tree()
		checkReport := f.check()
		assert.True(t, hasFindingCode(checkReport.Errors, testCodePinConflict))
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "conflicting pin report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodePinConflict))
		assert.Equal(t, before, f.tree(), "conflicting pin relock changed tree")
	})
	t.Run("stale source field with matching declaration digest", func(t *testing.T) {
		f := setupRemoteFixture(t)
		stale := strings.Replace(remoteLockJSON,
			`"skill_path":"`+remoteSkillPath+`"`, `"skill_path":"skills/other-review"`, 1)
		require.NotEqual(t, remoteLockJSON, stale)
		f.write(testLockFile, stale)
		before := f.tree()
		checkReport := f.check()
		assert.True(t, hasFindingCode(checkReport.Errors, testCodeDeclMismatch))
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "stale source field report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeRemoteConflict))
		assert.Equal(t, before, f.tree(), "stale source field relock changed tree")
	})
	t.Run("missing lock evidence", func(t *testing.T) {
		f := setupRemoteFixture(t)
		f.remove(testLockFile)
		before := f.tree()
		checkReport := f.check()
		assert.True(t, hasFindingCode(checkReport.Errors, testCodeMissingLock))
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "missing remote lock report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeRemoteMissing))
		assert.Equal(t, before, f.tree(), "missing remote lock relock changed tree")
	})
	t.Run("missing lock entry", func(t *testing.T) {
		f := setupRemoteFixture(t)
		f.write(testLockFile, emptyLockJSON())
		before := f.tree()
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "missing remote entry report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeRemoteMissing))
		assert.Equal(t, before, f.tree(), "missing remote entry relock changed tree")
	})
	t.Run("orphan remote lock entry", func(t *testing.T) {
		f := setupRemoteFixture(t)
		f.writeMode(testManifestFile, remoteManifest(false), testFileMode)
		before := f.tree()
		checkReport := f.check()
		assert.True(t, hasFindingCode(checkReport.Errors, testCodeEntryOrphan))
		report, err := f.lock(false)
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "orphan remote entry report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeRemoteOrphan))
		assert.Equal(t, before, f.tree(), "orphan remote entry relock changed tree")
	})
}
