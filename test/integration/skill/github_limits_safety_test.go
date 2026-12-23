package skill_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

func TestInstallEnforcesTreeDepthTruncationAndTagDereferenceLimits(t *testing.T) {
	t.Run("truncated tree", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		g.setRoute(fixtureRepoPrefix, fixtureRoute{body: []byte(fixtureDefaultBranchJSON), contentType: fixtureJSONContentType})
		g.setJSON(fixtureRefPrefix+"heads/main", http.StatusOK, map[string]any{
			fixtureKeyRef: fixtureDefaultRef, fixtureKeyObject: map[string]any{fixtureKeyType: fixtureKeyCommit, fixtureKeySHA: fixtureCommitA},
		})
		g.setJSON(fixtureCommitPath+fixtureCommitA, http.StatusOK, map[string]any{
			fixtureKeySHA: fixtureCommitA, fixtureKeyTree: map[string]any{fixtureKeySHA: fixtureTreeA},
		})
		g.setRoute(fixtureTreePrefix+fixtureTreeA, fixtureRoute{
			body: []byte(`{"sha":"` + fixtureTreeA + `","tree":[],"truncated":true}`), contentType: fixtureJSONContentType,
		})
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
	t.Run("path depth", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		deep := strings.Repeat("a/", 32) + fixtureSkillFileName
		entries := []map[string]any{blobTreeEntry(deep, []byte(remoteSkillBody), false)}
		addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, map[string][]byte{"deep": []byte(remoteSkillBody)})
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
	t.Run("tag dereference chain", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		tagSHA := func(index int) string { return fmt.Sprintf("%040x", index+1) }
		g.setJSON(fixtureRefPrefix+"tags/v1", http.StatusOK, map[string]any{
			fixtureKeyRef: "refs/tags/v1", fixtureKeyObject: map[string]any{fixtureKeyType: "tag", fixtureKeySHA: tagSHA(0)},
		})
		for index := 0; index < 16; index++ {
			g.setJSON(fixtureTagPrefix+tagSHA(index), http.StatusOK, map[string]any{
				fixtureKeyObject: map[string]any{fixtureKeyType: "tag", fixtureKeySHA: tagSHA(index + 1)},
			})
		}
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Ref: "refs/tags/v1",
		})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
}

func TestInstallEnforcesResponseAndBlobLimits(t *testing.T) {
	t.Run("oversize raw blob metadata", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		entries := []map[string]any{{
			fixtureKeyPath: fixtureSkillSourcePath, fixtureKeyMode: "100644", fixtureKeyType: fixtureBlobKind,
			fixtureKeySHA: "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", fixtureKeySize: 11 * 1024 * 1024,
		}}
		addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, nil)
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
	t.Run("oversize JSON response", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		body := strings.Repeat("a", 8*1024*1024+1024)
		g.setRoute(fixtureRepoPrefix, fixtureRoute{body: []byte(body), contentType: fixtureJSONContentType})
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
	t.Run("oversize response headers", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		g.setRoute(fixtureRepoPrefix, fixtureRoute{
			body: []byte(fixtureDefaultBranchJSON), contentType: fixtureJSONContentType,
			headers: map[string]string{"X-Huge": strings.Repeat("h", 17*1024)},
		})
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
	t.Run("wrong blob size stream", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		content := []byte(remoteSkillBody)
		entries := []map[string]any{blobTreeEntry(fixtureSkillSourcePath, content, false)}
		addCustomRepo(g, fixtureCommitA, fixtureTreeA, entries, nil)
		g.setRoute(fixtureBlobPrefix+fixtureBlobID(content), fixtureRoute{
			body: append(append([]byte(nil), content...), []byte("EXTRA")...), contentType: fixtureOctetContentType,
		})
		before := f.tree()
		_, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
		require.ErrorIs(t, err, skillapp.ErrAcquisitionBlobMismatch)
		assert.Equal(t, before, f.tree())
		assertScratchClean(t)
	})
}
