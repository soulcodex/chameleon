package skill_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/application/change"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	localMoveManifest = `# keep local move comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
      work: {path: work-root}
    profiles:
      default: {scopes: [shared]}
    entries: []
mcp:
  servers: []
`
	localMoveKey        = "shared/review"
	localMoveWorkKey    = "work/review"
	localMoveOtherID    = "other"
	localMoveNested     = "nested/review"
	localMoveReviewDest = "installed/review"
	localMoveOldTree    = "skills/shared/review"
	localMoveNewTree    = "skills/work-root/nested/review"
	localMoveScript     = "#!/bin/sh\necho safe\n"
	localMoveBody       = "---\nname: review\ndescription: Local move fixture\nx-custom: keep-exact\n---\n# Review body\n"
	localMoveOtherMD    = "---\nname: other\ndescription: Other fixture\n---\n# Other body\n"
	localMoveGuide      = "# Guide\n"
	localMoveOtherPath  = "skills/shared/other/SKILL.md"
	localMoveAltDest    = "alternate/review"
	localMoveExternal   = "external-original"
	localMoveSharedRoot = "shared"
	localMoveSource     = "review"
)

func (f *fixture) moveSkill(request skillapp.MoveRequest) (change.Report, error) {
	request.Selection = f.selection()
	return f.service.Move(context.Background(), request)
}

func TestManagedLocalMovePreservesTreeProvenanceAndUpdatesOneLockIdentity(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, localMoveManifest, testManifestMode)
	createLocalMovePayload(t, f, localMoveOldTree)
	f.write(localMoveOtherPath, localMoveOtherMD)
	reviewReport, err := f.declare(testReviewID, testSharedScope, localMoveSource, localMoveReviewDest, false)
	require.NoError(t, err)
	require.False(t, reviewReport.HasConflicts(), "declare review report=%#v", reviewReport)
	otherReport, err := f.declare(localMoveOtherID, testSharedScope, localMoveOtherID, "", false)
	require.NoError(t, err)
	require.False(t, otherReport.HasConflicts(), "declare other report=%#v", otherReport)
	beforeTree := f.tree()
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	reviewBefore, ok := lockEntryFor(t, lockBefore, testSharedScope, testReviewID)
	require.True(t, ok)
	otherBefore, ok := lockEntryFor(t, lockBefore, testSharedScope, localMoveOtherID)
	require.True(t, ok)

	noop, err := f.moveSkill(skillapp.MoveRequest{Key: localMoveKey, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, noop.HasConflicts(), "no-op move report=%#v", noop)
	assert.Empty(t, noop.Proposed)
	assert.Empty(t, noop.Committed)
	assert.Equal(t, beforeTree, f.tree(), "no-op move changed tree")
	assert.Equal(t, manifestBefore, f.read(testManifestFile))

	dry, err := f.moveSkill(skillapp.MoveRequest{
		Key: localMoveKey, Scope: remoteWorkScope, Path: localMoveNested, DryRun: true,
	})
	require.NoError(t, err)
	require.False(t, dry.HasConflicts(), "dry move report=%#v", dry)
	assert.True(t, dry.DryRun)
	assert.Empty(t, dry.Committed)
	assert.Equal(t, beforeTree, f.tree(), "dry move changed tree")
	assert.Equal(t, []string{
		"directory skills/work-root",
		"directory skills/work-root/nested",
		"rename " + localMoveOldTree + " -> " + localMoveNewTree,
		"replace " + testManifestFile,
		"replace " + testLockFile,
	}, actionSummaries(dry.Proposed))

	moved, err := f.moveSkill(skillapp.MoveRequest{
		Key: localMoveKey, Scope: remoteWorkScope, Path: localMoveNested,
	})
	require.NoError(t, err)
	require.False(t, moved.HasConflicts(), "move report=%#v", moved)
	assert.Equal(t, actionSummaries(dry.Proposed), actionSummaries(moved.Committed))
	_, statErr := os.Lstat(filepath.Join(f.root, filepath.FromSlash(localMoveOldTree)))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "old source tree remains: %v", statErr)
	_, statErr = os.Lstat(filepath.Join(f.root, fixtureRepoName, localMoveSharedRoot, "other", fixtureSkillFileName))
	assert.NoError(t, statErr, "unrelated source tree moved")
	assert.Equal(t, os.FileMode(0o750), modeAt(t, f.root, localMoveNewTree))
	assert.Equal(t, os.FileMode(0o710), modeAt(t, f.root, localMoveNewTree+"/docs"))
	assert.Equal(t, os.FileMode(0o600), modeAt(t, f.root, localMoveNewTree+"/SKILL.md"))
	assert.Equal(t, os.FileMode(0o751), modeAt(t, f.root, localMoveNewTree+"/bin/run.sh"))
	assert.Equal(t, localMoveBody, f.read(localMoveNewTree+"/SKILL.md"))
	assert.Equal(t, string([]byte{0, 1, 255, 10}), f.read(localMoveNewTree+"/data/raw.bin"))
	linkTarget, readErr := os.Readlink(filepath.Join(f.root, filepath.FromSlash(localMoveNewTree), testDocsFolder, "alias.txt"))
	require.NoError(t, readErr)
	assert.Equal(t, syncAliasTarget, linkTarget)
	assert.Equal(t, os.FileMode(testManifestMode), modeAt(t, f.root, testManifestFile))

	manifest := parseTestSkillManifest(t, f)
	movedEntry, ok := findMoveEntry(manifest, harness.PortableID(remoteWorkScope), harness.PortableID(testReviewID))
	require.True(t, ok)
	assert.Equal(t, harness.RelativePath(localMoveNested), movedEntry.Source.Path)
	require.NotNil(t, movedEntry.Destination)
	assert.Equal(t, harness.RelativePath(localMoveReviewDest), *movedEntry.Destination)
	assert.Equal(t, harness.SkillSourceLocal, movedEntry.Source.Kind)
	_, ok = findMoveEntry(manifest, harness.PortableID(testSharedScope), harness.PortableID(localMoveOtherID))
	assert.True(t, ok, "unrelated manifest declaration changed")

	declaration, err := skilldomain.DeclarationSHA256(movedEntry)
	require.NoError(t, err)
	lockAfter := f.read(testLockFile)
	_, ok = lockEntryFor(t, lockAfter, testSharedScope, testReviewID)
	assert.False(t, ok, "old lock identity remains")
	reviewAfter, ok := lockEntryFor(t, lockAfter, harness.PortableID(remoteWorkScope), harness.PortableID(testReviewID))
	require.True(t, ok)
	assert.Equal(t, declaration, reviewAfter["declaration_sha256"])
	assert.Equal(t, reviewBefore["content_sha256"], reviewAfter["content_sha256"])
	assert.Equal(t, map[string]any{"type": "local", "path": localMoveNested}, reviewAfter["source"])
	assert.Equal(t, localMoveReviewDest, reviewAfter["destination"])
	otherAfter, ok := lockEntryFor(t, lockAfter, testSharedScope, localMoveOtherID)
	require.True(t, ok)
	assert.Equal(t, otherBefore, otherAfter, "unselected lock record changed")

	afterMove := f.tree()
	repeat, err := f.moveSkill(skillapp.MoveRequest{Key: localMoveWorkKey, Scope: remoteWorkScope, Path: localMoveNested})
	require.NoError(t, err)
	require.False(t, repeat.HasConflicts(), "repeat move report=%#v", repeat)
	assert.Empty(t, repeat.Proposed)
	assert.Empty(t, repeat.Committed)
	assert.Equal(t, afterMove, f.tree(), "repeat move changed tree")

	sourceBefore := snapshotPayload(t, f.root, localMoveNewTree)
	destinationOnly, err := f.moveSkill(skillapp.MoveRequest{
		Key: localMoveWorkKey, Scope: remoteWorkScope, Destination: localMoveAltDest,
	})
	require.NoError(t, err)
	require.False(t, destinationOnly.HasConflicts(), "destination move report=%#v", destinationOnly)
	assert.Equal(t, []string{
		"replace " + testManifestFile,
		"replace " + testLockFile,
	}, actionSummaries(destinationOnly.Committed))
	assert.Equal(t, sourceBefore, snapshotPayload(t, f.root, localMoveNewTree))
	manifest = parseTestSkillManifest(t, f)
	movedEntry, ok = findMoveEntry(manifest, harness.PortableID(remoteWorkScope), harness.PortableID(testReviewID))
	require.True(t, ok)
	require.NotNil(t, movedEntry.Destination)
	assert.Equal(t, harness.RelativePath(localMoveAltDest), *movedEntry.Destination)
	reviewAfter, ok = lockEntryFor(t, f.read(testLockFile), harness.PortableID(remoteWorkScope), harness.PortableID(testReviewID))
	require.True(t, ok)
	assert.Equal(t, localMoveAltDest, reviewAfter["destination"])
	assert.Equal(t, harness.RelativePath(localMoveNested), movedEntry.Source.Path)
}

func TestLocalMoveRelocatesImportedTreeWithoutTouchingExternalOriginal(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, localMoveManifest, testManifestMode)
	external := filepath.Join(f.base, localMoveExternal)
	require.NoError(t, os.MkdirAll(filepath.Join(external, testDocsFolder), 0o755))
	body := validSkillContent(localMoveExternal, "Imported fixture", "# Imported")
	require.NoError(t, os.WriteFile(filepath.Join(external, fixtureSkillFileName), []byte(body), 0o640))
	require.NoError(t, os.WriteFile(filepath.Join(external, testDocsFolder, "guide.md"), []byte("external guide\n"), 0o600))
	beforeExternal := snapshotPayload(t, f.base, localMoveExternal)
	imported, err := f.importDirectory(skillapp.ImportRequest{
		Path: external, Scope: testSharedScope,
	})
	require.NoError(t, err)
	require.False(t, imported.HasConflicts(), "import report=%#v", imported)
	moved, err := f.moveSkill(skillapp.MoveRequest{
		Key: "shared/external-original", Scope: remoteWorkScope, Path: "imported/moved",
	})
	require.NoError(t, err)
	require.False(t, moved.HasConflicts(), "moved import report=%#v", moved)
	assert.Equal(t, beforeExternal, snapshotPayload(t, f.base, localMoveExternal))
	assert.Equal(t, body, f.read("skills/work-root/imported/moved/SKILL.md"))
	_, statErr := os.Lstat(filepath.Join(f.root, fixtureRepoName, localMoveSharedRoot, localMoveExternal))
	assert.True(t, os.IsNotExist(statErr), "in-harness imported copy remains: %v", statErr)
	_, ok := lockEntryFor(t, f.read(testLockFile), harness.PortableID(remoteWorkScope), harness.PortableID(localMoveExternal))
	assert.True(t, ok, "imported move did not update lock identity")
}

func createLocalMovePayload(t *testing.T, f *fixture, base string) {
	t.Helper()
	f.writeMode(base+"/SKILL.md", localMoveBody, 0o600)
	f.write(base+"/docs/guide.md", localMoveGuide)
	f.write(base+"/.hidden/note.txt", syncHiddenBody)
	f.writeBytes(base+"/data/raw.bin", []byte{0, 1, 255, 10}, 0o600)
	f.writeMode(base+"/bin/run.sh", localMoveScript, 0o751)
	f.symlink(syncAliasTarget, base+"/docs/alias.txt")
	require.NoError(t, os.Chmod(filepath.Join(f.root, filepath.FromSlash(base)), 0o750))
	require.NoError(t, os.Chmod(filepath.Join(f.root, filepath.FromSlash(base), testDocsFolder), 0o710))
}

func parseTestSkillManifest(t *testing.T, f *fixture) harness.Manifest {
	t.Helper()
	manifest, findings, err := manifestadapter.ParseManifest(
		[]byte(f.read(testManifestFile)), testManifestFile, f.validator,
	)
	require.NoError(t, err)
	require.Empty(t, findings)
	return manifest
}

func findMoveEntry(manifest harness.Manifest, scope, id harness.PortableID) (harness.SkillEntry, bool) {
	for _, entry := range manifest.Locations.Skills.Entries {
		if entry.Scope == scope && entry.ID == id {
			return entry, true
		}
	}
	return harness.SkillEntry{}, false
}

func lockEntryFor(t *testing.T, content string, scope, id harness.PortableID) (map[string]any, bool) {
	t.Helper()
	for _, entry := range lockEntries(t, content) {
		if entry["scope"] == string(scope) && entry["id"] == string(id) {
			return entry, true
		}
	}
	return nil, false
}

func actionSummaries(actions []change.Summary) []string {
	result := make([]string, 0, len(actions))
	for _, action := range actions {
		line := string(action.Kind) + " " + action.Path
		if action.Target != "" {
			line += " -> " + action.Target
		}
		result = append(result, line)
	}
	return result
}

func modeAt(t *testing.T, root, rel string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(rel)))
	require.NoError(t, err)
	return info.Mode().Perm()
}
