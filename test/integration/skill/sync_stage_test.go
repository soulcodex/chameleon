package skill_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	syncManifest = `# keep sync comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: team-skills
    default_profile: work
    scopes:
      shared: {path: shared-root}
      work: {path: work-root}
      personal: {path: personal-root}
    profiles:
      work: {scopes: [shared, work]}
      personal: {scopes: [shared, personal]}
    entries:
      - id: shared-tool
        scope: shared
        enabled: true
        source: {type: local, path: shared-tool}
      - id: shared-common
        scope: shared
        enabled: true
        source: {type: local, path: shared-common}
      - id: work-only
        scope: work
        enabled: true
        source: {type: local, path: work-only}
      - id: personal-only
        scope: personal
        enabled: true
        source: {type: local, path: personal-only}
      - id: disabled-local
        scope: shared
        enabled: false
        source: {type: local, path: disabled-local}
  state:
    folder: state-root
mcp:
  servers: []
`
	syncStateRoot       = "state-root"
	syncWorkProfile     = "work"
	syncPersonalProfile = "personal"
	syncSharedToolID    = "shared-tool"
	syncSharedCommonID  = "shared-common"
	syncWorkOnlyID      = "work-only"
	syncPersonalOnlyID  = "personal-only"
	syncDisabledID      = "disabled-local"
	syncWorkStage       = "state-root/skill-profiles/work"
	syncPersonalStage   = "state-root/skill-profiles/personal"
	syncSharedCommonMD  = "---\nname: shared-common\ndescription: Shared common fixture\n---\n# Shared common\n"
	syncToolMD          = "---\nname: shared-tool\ndescription: Shared tool fixture\n---\n# Shared tool\n"
	syncWorkMD          = "---\nname: work-only\ndescription: Work fixture\n---\n# Work\n"
	syncPersonalMD      = "---\nname: personal-only\ndescription: Personal fixture\n---\n# Personal\n"
	syncDisabledMD      = "---\nname: disabled-local\ndescription: Disabled fixture\n---\n# Disabled\n"
	syncScriptBody      = "#!/bin/sh\necho staged-safe\n"
	syncHiddenNote      = ".hidden/note.txt"
	syncHiddenBody      = "hidden\n"
	syncAliasTarget     = "../SKILL.md"
)

func (f *fixture) syncSkill(profile string, dryRun bool) (change.Report, error) {
	return f.service.Sync(context.Background(), skillapp.SyncRequest{
		Selection: f.selection(), Profile: profile, DryRun: dryRun,
	})
}

func TestSkillSyncStagesSelectedFlatProfilesAndCleansDisabledOutput(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, syncManifest, testManifestMode)
	writeSyncPayloads(t, f)
	lockReport, err := f.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), "sync fixture lock report=%#v", lockReport)
	beforeStage := f.tree()
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	sharedToolSource := snapshotPayload(t, f.root, "team-skills/shared-root/shared-tool")

	dry, err := f.syncSkill(syncWorkProfile, true)
	require.NoError(t, err)
	require.False(t, dry.HasConflicts(), "dry sync report=%#v", dry)
	assert.True(t, dry.DryRun)
	assert.Empty(t, dry.Committed)
	require.NotEmpty(t, dry.Proposed)
	assert.Equal(t, "create "+syncWorkStage+"/skills-owned.json", actionSummaries(dry.Proposed[len(dry.Proposed)-1:])[0])
	assert.Equal(t, beforeStage, f.tree(), "dry sync changed tree")

	work, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, work.HasConflicts(), "work sync report=%#v", work)
	assert.Equal(t, actionSummaries(dry.Proposed), actionSummaries(work.Committed))
	assert.Empty(t, work.Failed)
	assert.Empty(t, work.Remaining)
	assertExistingTreeUnchanged(t, beforeStage, f.tree())
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, os.FileMode(0o755), modeAt(t, f.root, syncStateRoot))
	assert.Equal(t, os.FileMode(0o700), modeAt(t, f.root, syncStateRoot+"/skill-profiles"))
	assert.Equal(t, os.FileMode(0o700), modeAt(t, f.root, syncWorkStage))
	assert.Equal(t, os.FileMode(0o700), modeAt(t, f.root, syncWorkStage+"/skills"))
	assert.Equal(t, os.FileMode(0o700), modeAt(t, f.root, syncWorkStage+"/skills/"+syncSharedCommonID))
	assert.Equal(t, os.FileMode(0o700), modeAt(t, f.root, syncWorkStage+"/skills/"+syncSharedCommonID+"/bin"))

	commonStage := syncWorkStage + "/skills/" + syncSharedCommonID
	assert.Equal(t, syncSharedCommonMD, f.read(commonStage+"/SKILL.md"))
	assert.Equal(t, syncHiddenBody, f.read(commonStage+"/"+syncHiddenNote))
	assert.Equal(t, string([]byte{0, 1, 255, 10}), f.read(commonStage+"/assets/raw.bin"))
	assert.Equal(t, "deep\n", f.read(commonStage+"/nested/deep/data.txt"))
	assert.Equal(t, syncScriptBody, f.read(commonStage+"/bin/tool.sh"))
	assert.Equal(t, os.FileMode(0o755), modeAt(t, f.root, commonStage+"/bin/tool.sh"))
	assert.Equal(t, os.FileMode(0o644), modeAt(t, f.root, commonStage+"/assets/raw.bin"))
	assert.Equal(t, syncSharedCommonMD, f.read(commonStage+"/docs/alias.txt"))
	linkInfo, statErr := os.Lstat(filepath.Join(f.root, filepath.FromSlash(commonStage), testDocsFolder, "alias.txt"))
	require.NoError(t, statErr)
	assert.Zero(t, linkInfo.Mode()&os.ModeSymlink, "staged link must materialize bytes")
	assert.Equal(t, syncToolMD, f.read(syncWorkStage+"/skills/"+syncSharedToolID+"/SKILL.md"))
	assert.Equal(t, syncWorkMD, f.read(syncWorkStage+"/skills/"+syncWorkOnlyID+"/SKILL.md"))
	for _, absent := range []string{
		syncWorkStage + "/skills/" + syncPersonalOnlyID,
		syncWorkStage + "/skills/" + syncDisabledID,
	} {
		_, statErr = os.Lstat(filepath.Join(f.root, filepath.FromSlash(absent)))
		assert.True(t, os.IsNotExist(statErr), "unselected skill staged at %s", absent)
	}
	workReceipt := ownershipEntriesForTest(t, f.read(syncWorkStage+"/skills-owned.json"))
	require.Len(t, workReceipt, 3)
	assert.Equal(t, testSharedScope, workReceipt[0]["scope"])
	assert.Equal(t, syncSharedCommonID, workReceipt[0]["id"])
	assert.Equal(t, syncWorkStage+"/skills/"+syncSharedCommonID, workReceipt[0]["target"])
	assert.Equal(t, []any{syncHiddenNote, fixtureSkillFileName, "assets/raw.bin", fixtureToolPath, testDocsFolder + "/alias.txt", "nested/deep/data.txt"}, workReceipt[0]["files"])
	assert.Equal(t, syncSharedToolID, workReceipt[1]["id"])
	assert.Equal(t, syncWorkOnlyID, workReceipt[2]["id"])
	workStageBefore := snapshotPayload(t, f.root, syncWorkStage)

	personal, err := f.syncSkill(syncPersonalProfile, false)
	require.NoError(t, err)
	require.False(t, personal.HasConflicts(), "personal sync report=%#v", personal)
	assertExistingTreeUnchanged(t, beforeStage, f.tree())
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, workStageBefore, snapshotPayload(t, f.root, syncWorkStage), "personal sync changed work stage")
	assert.Equal(t, syncToolMD, f.read(syncPersonalStage+"/skills/"+syncSharedToolID+"/SKILL.md"))
	assert.Equal(t, syncSharedCommonMD, f.read(syncPersonalStage+"/skills/"+syncSharedCommonID+"/SKILL.md"))
	assert.Equal(t, syncPersonalMD, f.read(syncPersonalStage+"/skills/"+syncPersonalOnlyID+"/SKILL.md"))
	_, statErr = os.Lstat(filepath.Join(f.root, filepath.FromSlash(syncPersonalStage+"/skills/"+syncWorkOnlyID)))
	assert.True(t, os.IsNotExist(statErr), "work-only skill leaked into personal stage")
	personalStageBeforeDisable := snapshotPayload(t, f.root, syncPersonalStage)
	assert.Equal(t, os.FileMode(0o700), modeAt(t, f.root, syncPersonalStage))
	personalReceipt := ownershipEntriesForTest(t, f.read(syncPersonalStage+"/skills-owned.json"))
	require.Len(t, personalReceipt, 3)
	assert.Equal(t, syncPersonalStage+"/skills/"+syncPersonalOnlyID,
		receiptEntryForTest(t, personalReceipt, syncPersonalProfile, syncPersonalOnlyID)["target"])

	disableReport, err := f.setEnabled(testSharedScope+"/"+syncSharedToolID, false, false)
	require.NoError(t, err)
	require.False(t, disableReport.HasConflicts(), "disable report=%#v", disableReport)
	lockAfterDisable := f.read(testLockFile)
	assert.Equal(t, lockBefore, lockAfterDisable, "disable rewrote lock")
	cleanup, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, cleanup.HasConflicts(), "cleanup sync report=%#v", cleanup)
	_, statErr = os.Lstat(filepath.Join(f.root, filepath.FromSlash(syncWorkStage+"/skills/"+syncSharedToolID+"/SKILL.md")))
	assert.True(t, os.IsNotExist(statErr), "disabled staged file remains")
	leftover, readErr := os.ReadDir(filepath.Join(f.root, filepath.FromSlash(syncWorkStage+"/skills/"+syncSharedToolID)))
	require.NoError(t, readErr)
	assert.Empty(t, leftover, "disabled stage cleanup removed owned directory")
	assert.Equal(t, syncSharedCommonMD, f.read(commonStage+"/SKILL.md"))
	assert.Equal(t, personalStageBeforeDisable, snapshotPayload(t, f.root, syncPersonalStage), "work cleanup changed personal stage")
	cleanupReceipt := ownershipEntriesForTest(t, f.read(syncWorkStage+"/skills-owned.json"))
	require.Len(t, cleanupReceipt, 2)
	assert.Equal(t, syncSharedCommonID, receiptEntryForTest(t, cleanupReceipt, testSharedScope, syncSharedCommonID)["id"])
	assert.Equal(t, syncWorkOnlyID, receiptEntryForTest(t, cleanupReceipt, remoteWorkScope, syncWorkOnlyID)["id"])
	_, ok := lockEntryFor(t, lockAfterDisable, testSharedScope, harness.PortableID(syncSharedToolID))
	assert.True(t, ok, "disabled skill lock entry removed")
	assert.Equal(t, sharedToolSource, snapshotPayload(t, f.root, "team-skills/shared-root/shared-tool"))

	workAfterCleanup := snapshotPayload(t, f.root, syncWorkStage)
	repeat, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, repeat.HasConflicts(), "repeat sync report=%#v", repeat)
	assert.Empty(t, repeat.Proposed)
	assert.Empty(t, repeat.Committed)
	assert.Equal(t, workAfterCleanup, snapshotPayload(t, f.root, syncWorkStage))
	assert.Equal(t, syncHiddenBody, f.read(commonStage+"/"+syncHiddenNote))
}

func writeSyncPayloads(t *testing.T, f *fixture) {
	t.Helper()
	f.write("team-skills/shared-root/shared-tool/SKILL.md", syncToolMD)
	common := "team-skills/shared-root/shared-common"
	f.write(common+"/SKILL.md", syncSharedCommonMD)
	f.write(common+"/"+syncHiddenNote, syncHiddenBody)
	f.writeBytes(common+"/assets/raw.bin", []byte{0, 1, 255, 10}, 0o600)
	f.write(common+"/nested/deep/data.txt", "deep\n")
	f.writeMode(common+"/bin/tool.sh", syncScriptBody, testExecMode)
	f.symlink(syncAliasTarget, common+"/docs/alias.txt")
	f.write("team-skills/work-root/work-only/SKILL.md", syncWorkMD)
	f.write("team-skills/personal-root/personal-only/SKILL.md", syncPersonalMD)
	f.write("team-skills/shared-root/disabled-local/SKILL.md", syncDisabledMD)
}

func assertExistingTreeUnchanged(t *testing.T, before, after map[string]string) {
	t.Helper()
	for path, value := range before {
		assert.Equal(t, value, after[path], "existing tree path changed: %s", path)
	}
}
