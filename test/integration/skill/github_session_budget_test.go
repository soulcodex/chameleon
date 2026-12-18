package skill_test

import (
	"context"
	"io"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	githubadapter "github.com/soulcodex/chameleon/internal/adapters/github"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	sessionLargeBundleBytes = 9 * 1024 * 1024
	sessionBlobRequests     = 512
	sessionAfterResolve     = 516
	sessionRequestCeiling   = 1024
)

func sessionRepo(t *testing.T) skilldomain.Repository {
	t.Helper()
	repository, err := skilldomain.ParseRepository(fixtureRepoURL)
	require.NoError(t, err)
	return repository
}

func sessionFiles(prefix string, content []byte, count int) []fixtureFile {
	files := make([]fixtureFile, 0, count)
	for index := 0; index < count; index++ {
		files = append(files, fixtureFile{Path: prefix + "-" + string(rune('a'+index)) + ".bin", Content: content})
	}
	return files
}

func fetchSnapshotBlobs(t *testing.T, session skillapp.Acquisition, repository skilldomain.Repository, snapshot skillapp.ResolvedSnapshot, count int) error {
	t.Helper()
	for index := 0; index < count; index++ {
		entry := snapshot.Entries[index]
		err := session.FetchBlob(context.Background(), skillapp.BlobRequest{
			Repository: repository,
			Commit:     snapshot.Commit,
			TreeID:     snapshot.TreeID,
			Path:       entry.Path,
			BlobID:     entry.BlobID,
			Size:       entry.Size,
		}, io.Discard)
		if err != nil {
			return err
		}
	}
	return nil
}

func TestInvocationSessionBudgetsSpanResolutions(t *testing.T) {
	t.Run("total response bytes", func(t *testing.T) {
		g := newGitHubFixture(t)
		resource := []byte(strings.Repeat("a", sessionLargeBundleBytes))
		g.addCommit(fixtureCommitA, fixtureTreeA, sessionFiles(fixtureAlphaName, resource, 4))
		g.addCommit(fixtureCommitB, fixtureTreeB, sessionFiles(fixtureBetaName, resource, 4))
		session := githubadapter.New(g.baseTransport()).NewSession()
		repository := sessionRepo(t)
		snapshotA, err := session.Resolve(context.Background(), skillapp.ResolveRequest{
			Repository: repository, RequestedRef: fixtureCommitA,
		})
		require.NoError(t, err)
		require.Len(t, snapshotA.Entries, 4)
		require.NoError(t, fetchSnapshotBlobs(t, session, repository, snapshotA, 4))
		snapshotB, err := session.Resolve(context.Background(), skillapp.ResolveRequest{
			Repository: repository, RequestedRef: fixtureCommitB,
		})
		require.NoError(t, err)
		require.Len(t, snapshotB.Entries, 4)
		require.NoError(t, fetchSnapshotBlobs(t, session, repository, snapshotB, 3))
		err = fetchSnapshotBlobs(t, session, repository, snapshotB, 4)
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
	})
	t.Run("request count", func(t *testing.T) {
		g := newGitHubFixture(t)
		resource := []byte("x")
		g.addCommit(fixtureCommitA, fixtureTreeA, sessionFiles(fixtureAlphaName, resource, 1))
		g.addCommit(fixtureCommitB, fixtureTreeB, sessionFiles(fixtureBetaName, resource, 1))
		session := githubadapter.New(g.baseTransport()).NewSession()
		repository := sessionRepo(t)
		snapshotA, err := session.Resolve(context.Background(), skillapp.ResolveRequest{
			Repository: repository, RequestedRef: fixtureCommitA,
		})
		require.NoError(t, err)
		for repeat := 0; repeat < sessionBlobRequests; repeat++ {
			require.NoError(t, fetchSnapshotBlobs(t, session, repository, snapshotA, 1))
		}
		snapshotB, err := session.Resolve(context.Background(), skillapp.ResolveRequest{
			Repository: repository, RequestedRef: fixtureCommitB,
		})
		require.NoError(t, err)
		remaining := sessionRequestCeiling - sessionAfterResolve
		for repeat := 0; repeat < remaining; repeat++ {
			require.NoError(t, fetchSnapshotBlobs(t, session, repository, snapshotB, 1))
		}
		err = fetchSnapshotBlobs(t, session, repository, snapshotB, 1)
		require.ErrorIs(t, err, skillapp.ErrAcquisitionLimits)
	})
}
