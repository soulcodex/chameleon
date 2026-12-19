package skill_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	toggleKeyMissing    = "shared/absent"
	toggleCodeAlias     = "skill.manifest_alias"
	toggleCodeMissing   = "skill.entry_missing"
	toggleManifestName  = "chameleon.yaml"
	toggleAliasManifest = `# keep toggle comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
    profiles:
      default: {scopes: [shared]}
    entries:
      - id: first
        scope: shared
        enabled: &shared_flag false
        source: {type: local, path: first}
      - id: second
        scope: shared
        enabled: *shared_flag
        source: {type: local, path: second}
      - id: third
        scope: shared
        enabled: true
        source: {type: local, path: third}
      - id: defaulted
        scope: shared
        source: {type: local, path: defaulted}
mcp:
  servers: []
`
)

func TestSkillToggleRefusesAliasesAndMissingEntriesAndPreservesNoOpBytes(t *testing.T) {
	f := newFixture(t)
	f.writeMode(toggleManifestName, toggleAliasManifest, testManifestMode)
	before := f.tree()

	report, err := f.setEnabled("shared/first", true, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "aliased enabled toggle report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, toggleCodeAlias))
	assert.Equal(t, before, f.tree(), "aliased enabled toggle changed tree")

	report, err = f.setEnabled(toggleKeyMissing, true, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing toggle report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, toggleCodeMissing))
	assert.Equal(t, before, f.tree(), "missing toggle changed tree")

	_, err = f.setEnabled("malformed", true, false)
	assert.ErrorIs(t, err, skillapp.ErrSkillKey)
	assert.Equal(t, before, f.tree(), "invalid toggle key changed tree")

	report, err = f.setEnabled("shared/defaulted", true, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "same-state defaulted toggle report=%#v", report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, before, f.tree(), "same-state toggle rewrote manifest bytes")

	report, err = f.setEnabled("shared/third", false, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "third toggle report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.Equal(t, "replace "+toggleManifestName, string(report.Committed[0].Kind)+" "+report.Committed[0].Path)
	manifest := f.read(toggleManifestName)
	for _, want := range []string{
		"# keep toggle comment", "&shared_flag", "*shared_flag", "id: third", "enabled: false",
	} {
		assert.Contains(t, manifest, want)
	}
	afterThird := f.tree()
	report, err = f.setEnabled("shared/third", false, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat toggle report=%#v", report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, afterThird, f.tree(), "repeat toggle rewrote manifest bytes")
}

func TestRemoteSkillTogglePreservesLockReceiptPayloadAndBytes(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/bin/tool.sh", Content: []byte(remoteScriptBody), Executable: true},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	report, err := f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, Skills: []string{remoteSkillDir},
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), testReportInstall, report)
	assertScratchClean(t)

	key := testSharedScope + "/" + remoteID
	requestsBefore := len(g.requestSnapshot())
	treeBefore := f.tree()
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	manifestModeBefore := fileMode(t, filepath.Join(f.root, toggleManifestName))
	receiptModeBefore := fileMode(t, filepath.Join(f.root, filepath.FromSlash(fixtureOwnershipPath)))

	list, err := f.listEntries("")
	require.NoError(t, err)
	require.Empty(t, list.Findings)
	require.Len(t, list.Entries, 1)
	entry := list.Entries[0]
	assert.Equal(t, skilldomain.EntryCurrent, entry.Condition, "remote condition=%s", entry.Condition)
	assert.True(t, entry.Enabled)
	assert.Equal(t, fixtureRepoURL, entry.Source.Repository)
	assert.Equal(t, remoteSkillDir, string(entry.Source.SkillPath))
	assert.Equal(t, fixtureDefaultRef, entry.Source.Ref)
	assert.Equal(t, fixtureInstalledDir, string(entry.Path))
	assert.True(t, entry.HasLockEntry)
	assert.Equal(t, fixtureCommitA, entry.LockEntry.Source.ResolvedCommit)
	contentDigest := expectedPayloadDigest(relativePayloadFiles(remoteSkillDir+"/", files))
	assert.Equal(t, contentDigest, entry.LockEntry.ContentSHA256)
	assert.ElementsMatch(t, []skilldomain.PayloadResource{
		{Path: fixtureSkillFileName},
		{Path: "bin/tool.sh", Executable: true},
	}, entry.Resources)
	inspect, err := f.inspectEntry(key)
	require.NoError(t, err)
	require.True(t, inspect.Found)
	assert.Empty(t, inspect.Findings)
	assert.Equal(t, skilldomain.EntryCurrent, inspect.Entry.Condition)
	assert.Equal(t, contentDigest, inspect.Entry.LockEntry.ContentSHA256)
	assert.Equal(t, treeBefore, f.tree(), "remote query changed tree")
	assert.Equal(t, requestsBefore, len(g.requestSnapshot()), "remote query used network")

	dry, err := f.setEnabled(key, false, true)
	require.NoError(t, err)
	require.False(t, dry.HasConflicts(), "dry toggle report=%#v", dry)
	assert.True(t, dry.DryRun)
	require.Len(t, dry.Proposed, 1)
	assert.Equal(t, "replace "+testManifestFile, string(dry.Proposed[0].Kind)+" "+dry.Proposed[0].Path)
	assert.Empty(t, dry.Committed)
	assert.Equal(t, treeBefore, f.tree(), "dry toggle changed tree")

	noop, err := f.setEnabled(key, true, false)
	require.NoError(t, err)
	require.False(t, noop.HasConflicts(), "same-state remote toggle report=%#v", noop)
	assert.Empty(t, noop.Proposed)
	assert.Empty(t, noop.Committed)
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, treeBefore, f.tree(), "same-state remote toggle changed tree")

	disabled, err := f.setEnabled(key, false, false)
	require.NoError(t, err)
	require.False(t, disabled.HasConflicts(), "disable remote report=%#v", disabled)
	require.Len(t, disabled.Committed, 1)
	assert.Equal(t, "replace "+testManifestFile, string(disabled.Committed[0].Kind)+" "+disabled.Committed[0].Path)
	afterDisable := f.tree()
	assertSameTreeExcept(t, treeBefore, afterDisable, testManifestFile)
	manifestAfter := f.read(testManifestFile)
	assert.Contains(t, manifestAfter, "enabled: false")
	assert.Equal(t, manifestBefore == manifestAfter, false)
	assert.Equal(t, lockBefore, f.read(testLockFile), "toggle rewrote lock bytes")
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath), "toggle rewrote ownership receipt")
	assert.Equal(t, manifestModeBefore, fileMode(t, filepath.Join(f.root, toggleManifestName)))
	assert.Equal(t, receiptModeBefore, fileMode(t, filepath.Join(f.root, filepath.FromSlash(fixtureOwnershipPath))))
	assert.Equal(t, remoteSkillBody, f.read(fixtureInstalledDir+"/SKILL.md"))
	assert.Equal(t, remoteScriptBody, f.read(fixtureInstalledDir+"/bin/tool.sh"))
	assert.Equal(t, os.FileMode(testExecMode), fileMode(t, filepath.Join(f.root, fixtureInstalledDir, "bin", "tool.sh")))
	assert.Equal(t, requestsBefore, len(g.requestSnapshot()), "disable used network")

	listed, err := f.listEntries("")
	require.NoError(t, err)
	require.Empty(t, listed.Findings)
	require.Len(t, listed.Entries, 1)
	assert.False(t, listed.Entries[0].Enabled)
	assert.Equal(t, skilldomain.EntryCurrent, listed.Entries[0].Condition)
	inspected, err := f.inspectEntry(key)
	require.NoError(t, err)
	assert.True(t, inspected.Found)
	assert.Empty(t, inspected.Findings)
	assert.False(t, inspected.Entry.Enabled)
	assert.Equal(t, skilldomain.EntryCurrent, inspected.Entry.Condition)
	assert.Equal(t, lockBefore, f.read(testLockFile), "query rewrote lock bytes")
	assert.Equal(t, afterDisable, f.tree(), "post-disable query changed tree")

	repeat, err := f.setEnabled(key, false, false)
	require.NoError(t, err)
	require.False(t, repeat.HasConflicts(), "repeat remote toggle report=%#v", repeat)
	assert.Empty(t, repeat.Proposed)
	assert.Empty(t, repeat.Committed)
	assert.Equal(t, afterDisable, f.tree(), "repeat remote disable changed tree")
	assert.False(t, f.check().HasErrors(), "disabled remote skill left offline check errors")
}

func assertSameTreeExcept(t *testing.T, before, after map[string]string, excluded ...string) {
	t.Helper()
	skip := make(map[string]bool, len(excluded))
	for _, path := range excluded {
		skip[path] = true
	}
	require.Len(t, after, len(before))
	for path, value := range before {
		if skip[path] {
			continue
		}
		assert.Equal(t, value, after[path], "toggle changed tree path %s", path)
	}
}
