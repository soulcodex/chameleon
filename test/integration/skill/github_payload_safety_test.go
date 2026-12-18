package skill_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

func blobTreeEntry(path string, content []byte, executable bool) map[string]any {
	mode := "100644"
	if executable {
		mode = "100755"
	}
	return map[string]any{
		fixtureKeyPath: path, fixtureKeyMode: mode, fixtureKeyType: fixtureBlobKind,
		fixtureKeySHA: fixtureBlobID(content), fixtureKeySize: len(content),
	}
}

func kindTreeEntry(path, mode, entryType string) map[string]any {
	return map[string]any{
		fixtureKeyPath: path, fixtureKeyMode: mode, fixtureKeyType: entryType,
		fixtureKeySHA: "eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee",
	}
}

func addCustomRepo(g *githubFixture, commitID, treeID string, entries []map[string]any, blobs map[string][]byte) {
	g.setJSON(fixtureRepoPrefix, http.StatusOK, map[string]any{fixtureKeyDefaultBranch: fixtureDefaultBranch})
	g.setJSON(fixtureRefPrefix+"heads/main", http.StatusOK, map[string]any{
		fixtureKeyRef: fixtureDefaultRef, fixtureKeyObject: map[string]any{fixtureKeyType: fixtureKeyCommit, fixtureKeySHA: commitID},
	})
	g.setJSON(fixtureTreePrefix+treeID, http.StatusOK, map[string]any{
		fixtureKeySHA: treeID, fixtureKeyTree: entries, fixtureKeyTruncated: false,
	})
	g.setJSON(fixtureCommitPath+commitID, http.StatusOK, map[string]any{
		fixtureKeySHA: commitID, fixtureKeyTree: map[string]any{fixtureKeySHA: treeID},
	})
	for path, content := range blobs {
		g.setRoute(fixtureBlobPrefix+fixtureBlobID(content), fixtureRoute{
			body: content, contentType: fixtureOctetContentType,
		})
		_ = path
	}
}

func TestInstallRefusesSelectedLinksAndGitlinksButIgnoresUnselectedLinks(t *testing.T) {
	skillContent := []byte(remoteSkillBody)
	cases := []struct {
		name string
		mode string
		kind string
	}{
		{name: "symlink", mode: "120000", kind: fixtureBlobKind},
		{name: "gitlink", mode: "160000", kind: fixtureKeyCommit},
		{name: "special", mode: "100600", kind: fixtureBlobKind},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f, g := newGitHubManifestFixture(t)
			entries := []map[string]any{
				blobTreeEntry(fixtureSkillSourcePath, skillContent, false),
				kindTreeEntry("skill-src/unsupported", testCase.mode, testCase.kind),
			}
			addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, map[string][]byte{fixtureSkillMapKey: skillContent})
			before := f.tree()
			report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "unsupported kind report=%#v", report)
			assert.True(t, hasConflictCode(report.Conflicts, testCodeResourceSpecial))
			assert.Equal(t, before, f.tree(), "unsupported kind changed tree")
			assert.Zero(t, g.hitCount(fixtureBlobPrefix+fixtureBlobID(skillContent)))
			assertScratchClean(t)
		})
	}

	f, g := newGitHubManifestFixture(t)
	entries := []map[string]any{
		blobTreeEntry(fixtureSkillSourcePath, skillContent, false),
		kindTreeEntry("unrelated-link", "120000", fixtureBlobKind),
	}
	addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, map[string][]byte{fixtureSkillMapKey: skillContent})
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "unselected link report=%#v", report)
	assert.Equal(t, remoteSkillBody, f.read("skills/shared/skill-src/SKILL.md"))
	assertScratchClean(t)
}

func TestInstallRejectsCaseCollisionUnsafePathAndBadMetadataOrMarkdown(t *testing.T) {
	t.Run("case collision", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		files := map[string][]byte{
			fixtureSkillMapKey: []byte(remoteSkillBody),
			"upper":            []byte("upper\n"),
			"lower":            []byte("lower\n"),
		}
		entries := []map[string]any{
			blobTreeEntry(fixtureSkillSourcePath, files[fixtureSkillMapKey], false),
			blobTreeEntry("skill-src/Docs/a.txt", files["upper"], false),
			blobTreeEntry("skill-src/docs/b.txt", files["lower"], false),
		}
		addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, files)
		before := f.tree()
		report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "case collision report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.resource_case_collision"))
		assert.Equal(t, before, f.tree(), "case collision changed tree")
		assertScratchClean(t)
	})
	t.Run("unsafe repository path", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		entries := []map[string]any{
			blobTreeEntry(fixtureSkillSourcePath, []byte(remoteSkillBody), false),
			blobTreeEntry("skill-src/../escape", []byte("escape"), false),
		}
		addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, map[string][]byte{fixtureSkillMapKey: []byte(remoteSkillBody)})
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionMalformed)
		assert.Equal(t, before, f.tree(), "unsafe path changed tree")
		assertScratchClean(t)
	})
	t.Run("invalid skill metadata", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		invalid := []byte("---\nname: invalid\n---\n# Missing description\n")
		entries := []map[string]any{blobTreeEntry(fixtureSkillSourcePath, invalid, false)}
		addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, map[string][]byte{fixtureSkillMapKey: invalid})
		before := f.tree()
		report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "invalid metadata report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeMetadataDescription))
		assert.Equal(t, before, f.tree(), "invalid metadata changed tree")
		assertScratchClean(t)
	})
	t.Run("hidden markdown over budget", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		over := []byte(strings.Repeat(testOverLimitLine, 301))
		files := map[string][]byte{fixtureSkillMapKey: []byte(remoteSkillBody), "over": over}
		entries := []map[string]any{
			blobTreeEntry(fixtureSkillSourcePath, files[fixtureSkillMapKey], false),
			blobTreeEntry("skill-src/.hidden/over.md", over, false),
		}
		addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, files)
		before := f.tree()
		report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.NoError(t, err)
		require.True(t, report.HasConflicts(), "over-budget markdown report=%#v", report)
		assert.True(t, hasConflictCode(report.Conflicts, testCodeMarkdownOverLimit))
		assert.Equal(t, before, f.tree(), "over-budget markdown changed tree")
		assertScratchClean(t)
	})
}
