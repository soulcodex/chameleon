package skill_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	syncUpdatedCommonMD = "---\nname: shared-common\ndescription: Updated common fixture\n---\n# Updated common\n"
	syncNewResource     = "new resource\n"
)

func TestSkillSyncNoOpPreservesFormattedReceiptBytesAndModes(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, syncManifest, testManifestMode)
	writeSyncPayloads(t, f)
	lockReport, err := f.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), testLockReportFmt, lockReport)
	first, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, first.HasConflicts(), "first sync report=%#v", first)

	receiptRel := syncWorkStage + "/skills-owned.json"
	raw := f.read(receiptRel)
	var formatted bytes.Buffer
	require.NoError(t, json.Indent(&formatted, []byte(raw), "", "  "))
	formatted.WriteByte('\n')
	require.NotEqual(t, raw, formatted.String())
	receiptPath := filepath.Join(f.root, filepath.FromSlash(receiptRel))
	require.NoError(t, os.WriteFile(receiptPath, formatted.Bytes(), testFileMode))
	require.NoError(t, os.Chmod(receiptPath, 0o640))
	before := f.tree()
	dry, err := f.syncSkill(syncWorkProfile, true)
	require.NoError(t, err)
	require.False(t, dry.HasConflicts(), "dry no-op sync report=%#v", dry)
	assert.True(t, dry.DryRun)
	assert.Empty(t, dry.Proposed)
	assert.Equal(t, before, f.tree(), "dry no-op sync changed tree")

	repeat, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, repeat.HasConflicts(), "repeat sync report=%#v", repeat)
	assert.Empty(t, repeat.Proposed)
	assert.Empty(t, repeat.Committed)
	assert.Equal(t, before, f.tree(), "no-op sync changed formatted receipt or modes")
	assert.Equal(t, formatted.String(), f.read(receiptRel))
	assert.Equal(t, os.FileMode(0o640), modeAt(t, f.root, receiptRel))
	assert.Equal(t, syncSharedCommonMD, f.read(syncWorkStage+"/skills/"+syncSharedCommonID+"/SKILL.md"))
	assert.Equal(t, os.FileMode(0o755), modeAt(t, f.root, syncWorkStage+"/skills/"+syncSharedCommonID+"/bin/tool.sh"))
}

func TestSkillSyncReplacesCreationalStaleFilesAndRefusesEditedStage(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, syncManifest, testManifestMode)
	writeSyncPayloads(t, f)
	lockReport, err := f.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), testLockReportFmt, lockReport)
	first, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, first.HasConflicts(), "first sync report=%#v", first)

	commonSource := "team-skills/shared-root/shared-common"
	f.write(commonSource+"/SKILL.md", syncUpdatedCommonMD)
	f.remove(commonSource + "/nested/deep/data.txt")
	f.write(commonSource+"/new.txt", syncNewResource)
	require.NoError(t, os.Chmod(filepath.Join(f.root, filepath.FromSlash(commonSource), "bin", "tool.sh"), 0o644))
	lockReport, err = f.lock(false)
	require.NoError(t, err)
	require.False(t, lockReport.HasConflicts(), "relock report=%#v", lockReport)
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	sourceBefore := snapshotPayload(t, f.root, commonSource)

	updated, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.False(t, updated.HasConflicts(), "updated sync report=%#v", updated)
	commonStage := syncWorkStage + "/skills/" + syncSharedCommonID
	assert.Equal(t, syncUpdatedCommonMD, f.read(commonStage+"/SKILL.md"))
	assert.Equal(t, syncUpdatedCommonMD, f.read(commonStage+"/docs/alias.txt"))
	assert.Equal(t, syncNewResource, f.read(commonStage+"/new.txt"))
	assert.Equal(t, os.FileMode(0o644), modeAt(t, f.root, commonStage+"/bin/tool.sh"))
	_, statErr := os.Lstat(filepath.Join(f.root, filepath.FromSlash(commonStage+"/nested/deep/data.txt")))
	assert.True(t, os.IsNotExist(statErr), "stale staged resource remains")
	_, statErr = os.Lstat(filepath.Join(f.root, filepath.FromSlash(commonStage+"/nested/deep")))
	assert.NoError(t, statErr, "stale output cleanup removed empty directory")
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, sourceBefore, snapshotPayload(t, f.root, commonSource))
	updatedReceipt := ownershipEntriesForTest(t, f.read(syncWorkStage+"/skills-owned.json"))
	entry := receiptEntryForTest(t, updatedReceipt, testSharedScope, syncSharedCommonID)
	assert.Equal(t, []any{syncHiddenNote, fixtureSkillFileName, "assets/raw.bin", fixtureToolPath, testDocsFolder + "/alias.txt", "new.txt"}, entry["files"])
	assert.Equal(t, syncUpdatedCommonMD, f.read(commonStage+"/SKILL.md"))

	f.write(commonStage+"/new.txt", "edited staged bytes\n")
	beforeEditRefusal := f.tree()
	edited, err := f.syncSkill(syncWorkProfile, false)
	require.NoError(t, err)
	require.True(t, edited.HasConflicts(), "edited stage sync report=%#v", edited)
	assert.True(t, hasFindingCode(edited.Conflicts, "skill.sync_stage_changed"), testConflictFormat, edited.Conflicts)
	assert.Equal(t, beforeEditRefusal, f.tree(), "edited stage refusal changed tree")
	assert.Equal(t, "edited staged bytes\n", f.read(commonStage+"/new.txt"))
}
