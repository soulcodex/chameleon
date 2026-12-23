package skill_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	syncLocalMissingCode = "skill.sync_payload_missing"
	syncIncompleteCode   = "skill.sync_incomplete"
	syncReceiptCode      = "skill.sync_receipt"
	syncUnknownCode      = "skill.sync_unknown_data"
	syncProfileCollision = "skill.profile_collision"
	syncProfileSelection = "skill.profile_selection"
	syncMissingLock      = "lock.missing"
	syncInvalidLock      = "lock.invalid_json"
	syncDriftCode        = "lock.content_drift"
)

func TestSkillSyncRejectsProfileAndCurrentPayloadFailuresWithoutWrites(t *testing.T) {
	duplicate := newFixture(t)
	duplicate.writeMode(testManifestFile, syncDuplicateProfileManifest, testManifestMode)
	duplicate.write("team-skills/shared-root/theme/SKILL.md", validSkillContent("theme", "Shared theme", "# Shared"))
	duplicate.write("team-skills/work-root/theme/SKILL.md", validSkillContent("theme", "Work theme", "# Work"))
	lockReport, err := duplicate.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), "duplicate lock report=%#v", lockReport)
	before := duplicate.tree()
	report, err := duplicate.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "duplicate sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncProfileCollision), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, duplicate.tree(), "duplicate refusal changed tree")

	noDefault := newFixture(t)
	noDefault.writeMode(testManifestFile, syncNoDefaultManifest, testManifestMode)
	noDefault.write("team-skills/shared-root/shared-tool/SKILL.md", syncToolMD)
	lockReport, err = noDefault.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), "no-default lock report=%#v", lockReport)
	before = noDefault.tree()
	report, err = noDefault.syncSkill("", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing default sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncProfileSelection), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, noDefault.tree(), "missing default refusal changed tree")
	report, err = noDefault.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "explicit profile sync report=%#v", report)
	_, err = noDefault.syncSkill(testBadProfileID, false)
	assert.ErrorIs(t, err, skillapp.ErrProfileID)

	missingLock := newSyncConflictFixture(t)
	missingLock.remove(testLockFile)
	before = missingLock.tree()
	report, err = missingLock.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing lock sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncMissingLock), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, missingLock.tree(), "missing lock refusal changed tree")

	invalidLock := newSyncConflictFixture(t)
	invalidLock.write(testLockFile, `{"schema_version":1,"entries":[`)
	before = invalidLock.tree()
	report, err = invalidLock.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "invalid lock sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncInvalidLock), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, invalidLock.tree(), "invalid lock refusal changed tree")

	drifted := newSyncConflictFixture(t)
	drifted.write("team-skills/shared-root/shared-common/docs/guide.md", "drifted\n")
	before = drifted.tree()
	report, err = drifted.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "drifted payload sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncDriftCode), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, drifted.tree(), "drifted payload refusal changed tree")

	stale := newSyncConflictFixture(t)
	staleManifest := stale.read(testManifestFile)
	staleManifest = strings.Replace(staleManifest,
		"        source: {type: local, path: shared-tool}",
		"        destination: custom\n        source: {type: local, path: shared-tool}", 1)
	require.Contains(t, staleManifest, "destination: custom")
	stale.writeMode(testManifestFile, staleManifest, testManifestMode)
	before = stale.tree()
	report, err = stale.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "stale lock sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, testCodeDeclMismatch), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, stale.tree(), "stale lock refusal changed tree")

	missingPayload := newSyncConflictFixture(t)
	require.NoError(t, os.RemoveAll(filepath.Join(missingPayload.root, "team-skills", "shared-root", "shared-tool")))
	before = missingPayload.tree()
	report, err = missingPayload.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing payload sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncLocalMissingCode), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, missingPayload.tree(), "missing payload refusal changed tree")
}

func TestSkillSyncMissingRemotePayloadRequestsLockedInstallWithoutWrites(t *testing.T) {
	f := setupRemoteFixture(t)
	report, err := f.syncSkill("", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "complete remote sync report=%#v", report)
	stagedRemote := ".chameleon/skill-profiles/default/skills/" + remoteID
	assert.Equal(t, remoteSkillMD, f.read(stagedRemote+"/SKILL.md"))
	assert.Equal(t, remoteTool, f.read(stagedRemote+"/bin/tool.sh"))
	assert.Equal(t, os.FileMode(0o755), modeAt(t, f.root, stagedRemote+"/bin/tool.sh"))
	require.NoError(t, os.RemoveAll(filepath.Join(f.root, filepath.FromSlash(remoteInstalledDir))))
	before := f.tree()
	report, err = f.syncSkill("", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing remote payload sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncLocalMissingCode), testConflictFormat, report.Conflicts)
	assert.True(t, strings.Contains(conflictMessage(report.Conflicts), "skill install --locked"), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, f.tree(), "missing remote payload refusal changed tree")
}

func conflictMessage(conflicts []diagnostic.Diagnostic) string {
	parts := make([]string, 0, len(conflicts))
	for _, finding := range conflicts {
		parts = append(parts, finding.Message, finding.Fix)
	}
	return strings.Join(parts, " ")
}

func TestSkillSyncRejectsMissingForeignAndUnknownStagedDataWithoutWrites(t *testing.T) {
	missingReceipt := newSyncConflictFixture(t)
	missingReceipt.write(syncWorkStage+"/skills/"+syncSharedToolID+"/SKILL.md", syncToolMD)
	before := missingReceipt.tree()
	report, err := missingReceipt.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing receipt sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncReceiptCode), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, missingReceipt.tree(), "missing receipt refusal changed tree")

	foreign := newSyncConflictFixture(t)
	foreign.write(syncWorkStage+"/skills/"+syncSharedCommonID+"/SKILL.md", syncSharedCommonMD)
	foreignReceipt := skilldomain.Ownership{
		SchemaVersion: skilldomain.OwnershipSchemaVersion,
		Root:          filepath.Clean(foreign.root),
		Entries: []skilldomain.OwnershipEntry{
			{
				Scope:             testSharedScope,
				ID:                syncSharedCommonID,
				Target:            "skills/shared-root/" + syncSharedCommonID,
				DeclarationSHA256: strings.Repeat("a", 64),
				ContentSHA256:     strings.Repeat("b", 64),
				Files:             []string{fixtureSkillFileName},
			},
		},
	}
	receiptBytes, err := foreign.mutator.EncodeOwnership(foreignReceipt)
	require.NoError(t, err)
	foreign.writeBytes(syncWorkStage+"/skills-owned.json", receiptBytes, testFileMode)
	before = foreign.tree()
	report, err = foreign.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "foreign receipt sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncReceiptCode), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, foreign.tree(), "foreign receipt refusal changed tree")

	unknown := newSyncConflictFixture(t)
	first, err := unknown.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, first.HasConflicts(), "initial sync report=%#v", first)
	unknown.write(syncWorkStage+"/unknown.txt", "unknown\n")
	before = unknown.tree()
	report, err = unknown.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "unknown staged file sync report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, syncUnknownCode), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, unknown.tree(), "unknown stage refusal changed tree")
}

func TestSkillSyncRefusesMissingReceiptWithEmptyManagedStageOutput(t *testing.T) {
	const managedView = syncWorkStage + "/skills"
	cases := []struct {
		name string
		path string
	}{
		{name: "managed skills view", path: managedView},
		{name: "selected skill leaf", path: managedView + "/" + syncSharedToolID},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncConflictFixture(t)
			require.NoError(t, os.MkdirAll(filepath.Join(f.root, filepath.FromSlash(testCase.path)), 0o700))
			before := f.tree()
			manifestBefore := f.read(testManifestFile)
			lockBefore := f.read(testLockFile)
			for _, dry := range []bool{true, false} {
				report, err := f.syncSkill(syncWorkProfile, dry)
				require.NoError(t, err)
				require.True(t, report.HasConflicts(), "empty managed stage sync report=%#v", report)
				assert.Equal(t, dry, report.DryRun)
				assert.True(t, hasConflictCode(report.Conflicts, syncReceiptCode), testConflictFormat, report.Conflicts)
				assert.Equal(t, before, f.tree(), "empty managed stage refusal changed tree")
				assert.Equal(t, manifestBefore, f.read(testManifestFile))
				assert.Equal(t, lockBefore, f.read(testLockFile))
			}
		})
	}

	container := newSyncConflictFixture(t)
	require.NoError(t, os.MkdirAll(filepath.Join(container.root, filepath.FromSlash(syncWorkStage)), 0o700))
	beforeContainer := container.tree()
	report, err := container.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "empty profile container sync report=%#v", report)
	assert.NotEqual(t, beforeContainer, container.tree(), "empty profile container did not stage new output")
	assert.Equal(t, syncToolMD, container.read(managedView+"/"+syncSharedToolID+"/"+fixtureSkillFileName))
	assert.NotEmpty(t, container.read(syncWorkStage+"/"+skilldomain.OwnershipFileName))
}

func newSyncConflictFixture(t *testing.T) *fixture {
	t.Helper()
	f := newFixture(t)
	f.writeMode(testManifestFile, syncManifest, testManifestMode)
	writeSyncPayloads(t, f)
	lockReport, err := f.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), testLockReportFmt, lockReport)
	return f
}

const (
	syncDuplicateProfileManifest = `api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: team-skills
    default_profile: work
    scopes:
      shared: {path: shared-root}
      work: {path: work-root}
    profiles:
      work: {scopes: [shared, work]}
    entries:
      - id: theme
        scope: shared
        enabled: true
        source: {type: local, path: theme}
      - id: theme
        scope: work
        enabled: true
        source: {type: local, path: theme}
  state:
    folder: state-root
mcp:
  servers: []
`
	syncNoDefaultManifest = `api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: team-skills
    scopes:
      shared: {path: shared-root}
    profiles:
      work: {scopes: [shared]}
    entries:
      - id: shared-tool
        scope: shared
        enabled: true
        source: {type: local, path: shared-tool}
  state:
    folder: state-root
mcp:
  servers: []
`
)
