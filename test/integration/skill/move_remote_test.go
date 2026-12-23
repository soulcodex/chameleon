package skill_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	remoteOtherDir      = "skills/other-review"
	remoteOtherID       = "other-review"
	remoteMoveOldTree   = fixtureInstalledDir
	remoteMoveNewTree   = "skills/work-root/remote-review"
	remoteMoveKey       = "shared/remote-review"
	remoteMoveWorkKey   = "work/remote-review"
	remoteMoveCustom    = "custom/remote"
	remoteMoveCustomDir = "skills/work-root/custom/remote"
)

func TestManagedRemoteMovePreservesProvenanceReceiptAndUnselectedRecords(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	scopeReport, err := f.addScope(remoteWorkScope, testWorkRootPath, false)
	require.NoError(t, err)
	require.False(t, scopeReport.HasConflicts(), "add work scope report=%#v", scopeReport)
	files := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/bin/tool.sh", Content: []byte(remoteScriptBody), Executable: true},
		{Path: remoteSkillDir + "/docs/guide.md", Content: []byte(remoteGuideBody)},
		{Path: remoteSkillDir + "/assets/data.bin", Content: []byte{0, 1, 255, 10}},
		{Path: remoteSkillDir + "/.hidden/note.txt", Content: []byte(remoteHiddenBody)},
		{Path: remoteOtherDir + "/SKILL.md", Content: []byte(remoteNestedBody)},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	for _, directory := range []string{remoteSkillDir, remoteOtherDir} {
		report, installErr := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Skills: []string{directory},
		})
		require.NoError(t, installErr)
		require.False(t, report.HasConflicts(), "install %s report=%#v", directory, report)
	}
	assertScratchClean(t)
	requestsBefore := len(g.requestSnapshot())
	beforeTree := f.tree()
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	receiptModeBefore := fileMode(t, filepath.Join(f.root, filepath.FromSlash(fixtureOwnershipPath)))
	manifestModeBefore := modeAt(t, f.root, testManifestFile)
	payloadBefore := snapshotPayload(t, f.root, remoteMoveOldTree)
	reviewLockBefore, ok := lockEntryFor(t, lockBefore, testSharedScope, harness.PortableID(remoteID))
	require.True(t, ok)
	otherLockBefore, ok := lockEntryFor(t, lockBefore, testSharedScope, harness.PortableID(remoteOtherID))
	require.True(t, ok)
	receiptEntries := ownershipEntriesForTest(t, receiptBefore)
	olderReceipt := receiptEntryForTest(t, receiptEntries, testSharedScope, remoteID)
	otherReceipt := receiptEntryForTest(t, receiptEntries, testSharedScope, remoteOtherID)
	otherPayloadBefore := snapshotPayload(t, f.root, "skills/shared/"+remoteOtherID)

	noop, err := f.moveSkill(skillapp.MoveRequest{Key: remoteMoveKey, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, noop.HasConflicts(), "remote no-op report=%#v", noop)
	assert.Empty(t, noop.Proposed)
	assert.Empty(t, noop.Committed)
	assert.Equal(t, beforeTree, f.tree(), "remote no-op changed tree")

	pathConflict, err := f.moveSkill(skillapp.MoveRequest{
		Key: remoteMoveKey, Scope: remoteWorkScope, Path: "nested",
	})
	require.NoError(t, err)
	require.True(t, pathConflict.HasConflicts(), "remote path move report=%#v", pathConflict)
	assert.True(t, hasConflictCode(pathConflict.Conflicts, "skill.move_remote_path"), testConflictFormat, pathConflict.Conflicts)
	assert.Equal(t, beforeTree, f.tree(), "remote path refusal changed tree")
	assert.Equal(t, requestsBefore, len(g.requestSnapshot()), "remote path refusal used network")

	dry, err := f.moveSkill(skillapp.MoveRequest{Key: remoteMoveKey, Scope: remoteWorkScope, DryRun: true})
	require.NoError(t, err)
	require.False(t, dry.HasConflicts(), "remote dry move report=%#v", dry)
	expectedActions := []string{
		"directory skills/work-root",
		"rename " + remoteMoveOldTree + " -> " + remoteMoveNewTree,
		"replace " + testManifestFile,
		"replace " + testLockFile,
		"replace " + fixtureOwnershipPath,
	}
	assert.Equal(t, expectedActions, actionSummaries(dry.Proposed))
	assert.Empty(t, dry.Committed)
	assert.Equal(t, beforeTree, f.tree(), "remote dry move changed tree")
	assert.Equal(t, requestsBefore, len(g.requestSnapshot()), "dry remote move used network")

	moved, err := f.moveSkill(skillapp.MoveRequest{Key: remoteMoveKey, Scope: remoteWorkScope})
	require.NoError(t, err)
	require.False(t, moved.HasConflicts(), "remote move report=%#v", moved)
	assert.Equal(t, expectedActions, actionSummaries(moved.Committed))
	assert.Equal(t, requestsBefore, len(g.requestSnapshot()), "remote move used network")
	_, statErr := os.Lstat(filepath.Join(f.root, filepath.FromSlash(remoteMoveOldTree)))
	assert.True(t, os.IsNotExist(statErr), "old remote target remains: %v", statErr)
	assert.Equal(t, payloadBefore, snapshotPayload(t, f.root, remoteMoveNewTree))
	assert.Equal(t, otherPayloadBefore, snapshotPayload(t, f.root, "skills/shared/"+remoteOtherID))
	assert.Equal(t, manifestModeBefore, modeAt(t, f.root, testManifestFile))
	assert.Equal(t, receiptModeBefore, fileMode(t, filepath.Join(f.root, filepath.FromSlash(fixtureOwnershipPath))))

	manifest := parseTestSkillManifest(t, f)
	movedEntry, ok := findMoveEntry(manifest, harness.PortableID(remoteWorkScope), harness.PortableID(remoteID))
	require.True(t, ok)
	assert.Equal(t, harness.SkillSourceGit, movedEntry.Source.Kind)
	assert.Equal(t, fixtureRepoURL, movedEntry.Source.Repository)
	assert.Equal(t, harness.RepositoryPath(remoteSkillDir), movedEntry.Source.SkillPath)
	assert.Equal(t, fixtureDefaultRef, movedEntry.Source.Ref)
	assert.Nil(t, movedEntry.Destination)
	declaration, err := skilldomain.DeclarationSHA256(movedEntry)
	require.NoError(t, err)

	lockAfter := f.read(testLockFile)
	_, ok = lockEntryFor(t, lockAfter, testSharedScope, harness.PortableID(remoteID))
	assert.False(t, ok, "old remote lock identity remains")
	reviewLockAfter, ok := lockEntryFor(t, lockAfter, harness.PortableID(remoteWorkScope), harness.PortableID(remoteID))
	require.True(t, ok)
	assert.Equal(t, declaration, reviewLockAfter["declaration_sha256"])
	assert.Equal(t, reviewLockBefore["content_sha256"], reviewLockAfter["content_sha256"])
	assert.Equal(t, reviewLockBefore["source"], reviewLockAfter["source"])
	assert.Equal(t, remoteID, reviewLockAfter["destination"])
	otherLockAfter, ok := lockEntryFor(t, lockAfter, testSharedScope, harness.PortableID(remoteOtherID))
	require.True(t, ok)
	assert.Equal(t, otherLockBefore, otherLockAfter, "unselected remote lock record changed")

	receiptAfter := f.read(fixtureOwnershipPath)
	receiptEntries = ownershipEntriesForTest(t, receiptAfter)
	newReceipt := receiptEntryForTest(t, receiptEntries, remoteWorkScope, remoteID)
	assert.Equal(t, remoteMoveNewTree, newReceipt["target"])
	assert.Equal(t, declaration, newReceipt["declaration_sha256"])
	assert.Equal(t, olderReceipt["content_sha256"], newReceipt["content_sha256"])
	assert.Equal(t, olderReceipt["files"], newReceipt["files"])
	assert.Equal(t, otherReceipt, receiptEntryForTest(t, receiptEntries, testSharedScope, remoteOtherID))
	_ = olderReceipt

	afterMove := f.tree()
	repeat, err := f.moveSkill(skillapp.MoveRequest{Key: remoteMoveWorkKey, Scope: remoteWorkScope})
	require.NoError(t, err)
	require.False(t, repeat.HasConflicts(), "repeat remote move report=%#v", repeat)
	assert.Empty(t, repeat.Proposed)
	assert.Empty(t, repeat.Committed)
	assert.Equal(t, afterMove, f.tree(), "repeat remote move changed tree")

	customMove, err := f.moveSkill(skillapp.MoveRequest{
		Key: remoteMoveWorkKey, Scope: remoteWorkScope, Destination: remoteMoveCustom,
	})
	require.NoError(t, err)
	require.False(t, customMove.HasConflicts(), "remote destination move report=%#v", customMove)
	assert.Equal(t, []string{
		"directory skills/work-root/custom",
		"rename " + remoteMoveNewTree + " -> " + remoteMoveCustomDir,
		"replace " + testManifestFile,
		"replace " + testLockFile,
		"replace " + fixtureOwnershipPath,
	}, actionSummaries(customMove.Committed))
	assert.Equal(t, payloadBefore, snapshotPayload(t, f.root, remoteMoveCustomDir))
	_, statErr = os.Lstat(filepath.Join(f.root, filepath.FromSlash(remoteMoveNewTree)))
	assert.True(t, os.IsNotExist(statErr), "previous remote target remains: %v", statErr)
	manifest = parseTestSkillManifest(t, f)
	movedEntry, ok = findMoveEntry(manifest, harness.PortableID(remoteWorkScope), harness.PortableID(remoteID))
	require.True(t, ok)
	require.NotNil(t, movedEntry.Destination)
	assert.Equal(t, harness.RelativePath(remoteMoveCustom), *movedEntry.Destination)
	reviewLockAfter, ok = lockEntryFor(t, f.read(testLockFile), harness.PortableID(remoteWorkScope), harness.PortableID(remoteID))
	require.True(t, ok)
	assert.Equal(t, reviewLockBefore["source"], reviewLockAfter["source"])
	assert.Equal(t, remoteMoveCustom, reviewLockAfter["destination"])
	newReceipt = receiptEntryForTest(t, ownershipEntriesForTest(t, f.read(fixtureOwnershipPath)), remoteWorkScope, remoteID)
	assert.Equal(t, remoteMoveCustomDir, newReceipt["target"])
	assert.Equal(t, olderReceipt["content_sha256"], newReceipt["content_sha256"])
	assert.Equal(t, requestsBefore, len(g.requestSnapshot()), "remote destination move used network")
}

func ownershipEntriesForTest(t *testing.T, content string) []map[string]any {
	t.Helper()
	var document struct {
		SchemaVersion int              `json:"schema_version"`
		Root          string           `json:"root"`
		Entries       []map[string]any `json:"entries"`
	}
	require.NoError(t, json.Unmarshal([]byte(content), &document), "ownership json=%q", content)
	require.Equal(t, 1, document.SchemaVersion)
	return document.Entries
}

func receiptEntryForTest(t *testing.T, entries []map[string]any, scope, id string) map[string]any {
	t.Helper()
	for _, entry := range entries {
		if entry["scope"] == scope && entry["id"] == id {
			return entry
		}
	}
	t.Fatalf("receipt entry %s/%s not found in %#v", scope, id, entries)
	return nil
}
