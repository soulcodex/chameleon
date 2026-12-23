package skill_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

func TestInstallResolvesDefaultBranchBareTagAndExactCommit(t *testing.T) {
	t.Run("repository default branch", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		files := installedPayloadFiles()
		g.setJSON(fixtureRepoPrefix, http.StatusOK, map[string]any{fixtureKeyDefaultBranch: "release"})
		g.setJSON(fixtureRefPrefix+"heads/release", http.StatusOK, map[string]any{
			fixtureKeyRef: "refs/heads/release", fixtureKeyObject: map[string]any{fixtureKeyType: fixtureKeyCommit, fixtureKeySHA: fixtureCommitA},
		})
		g.addCommit(fixtureCommitA, fixtureTreeA, files)
		report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "default branch report=%#v", report)
		assert.Contains(t, f.read(testManifestFile), "ref: refs/heads/release")
		assert.Contains(t, f.read(testLockFile), `"requested_ref":"refs/heads/release"`)
		assert.Contains(t, f.read(testLockFile), `"resolved_commit":"`+fixtureCommitA+`"`)
		assert.Zero(t, g.hitCount(fixtureRefPrefix+"heads/main"))
		assertScratchClean(t)
	})

	t.Run("bare tag fallback after missing branch", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		files := installedPayloadFiles()
		g.setRoute(fixtureRefPrefix+"tags/v1.0", fixtureRoute{
			body:        []byte(`{"ref":"refs/tags/v1.0","object":{"type":"tag","sha":"` + fixtureTagObject + `"}}`),
			contentType: fixtureJSONContentType,
		})
		g.setJSON(fixtureTagPrefix+fixtureTagObject, http.StatusOK, map[string]any{
			fixtureKeyObject: map[string]any{fixtureKeyType: fixtureKeyCommit, fixtureKeySHA: fixtureCommitA},
		})
		g.addCommit(fixtureCommitA, fixtureTreeA, files)
		report, err := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Ref: "v1.0",
		})
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "bare tag report=%#v", report)
		assert.Contains(t, f.read(testManifestFile), "ref: refs/tags/v1.0")
		assert.Contains(t, f.read(testLockFile), `"requested_ref":"refs/tags/v1.0"`)
		assert.Contains(t, f.read(testLockFile), `"resolved_commit":"`+fixtureCommitA+`"`)
		assert.Equal(t, 1, g.hitCount(fixtureRefPrefix+"heads/v1.0"))
		assert.Equal(t, 1, g.hitCount(fixtureRefPrefix+"tags/v1.0"))
		assert.Equal(t, 1, g.hitCount(fixtureTagPrefix+fixtureTagObject))
		assertScratchClean(t)
	})

	t.Run("exact commit selector", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		files := installedPayloadFiles()
		g.addCommit(fixtureCommitA, fixtureTreeA, files)
		report, err := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Ref: fixtureCommitA,
		})
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "commit selector report=%#v", report)
		assert.Contains(t, f.read(testManifestFile), "ref: '"+fixtureCommitA+"'")
		assert.Contains(t, f.read(testLockFile), `"requested_ref":"`+fixtureCommitA+`"`)
		assert.Equal(t, 0, g.hitCount(fixtureRepoPrefix))
		assert.Equal(t, 0, g.hitCount(fixtureRefPrefix+"heads/main"))
		assertScratchClean(t)
	})

	t.Run("branch server error does not fall through to tag", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		files := installedPayloadFiles()
		g.setRoute(fixtureRefPrefix+"heads/v1.0", fixtureRoute{
			status: 500, contentType: fixtureJSONContentType, body: []byte(`{"message":"` + fixtureSecret + `"}`),
		})
		g.setJSON(fixtureRefPrefix+"tags/v1.0", http.StatusOK, map[string]any{
			fixtureKeyRef: "refs/tags/v1.0", fixtureKeyObject: map[string]any{fixtureKeyType: fixtureKeyCommit, fixtureKeySHA: fixtureCommitA},
		})
		g.addCommit(fixtureCommitA, fixtureTreeA, files)
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Ref: "v1.0",
		})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionTransport)
		assert.NotContains(t, err.Error(), fixtureSecret)
		assert.Equal(t, 0, g.hitCount(fixtureRefPrefix+"tags/v1.0"), "branch error fell through to tag")
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
}
