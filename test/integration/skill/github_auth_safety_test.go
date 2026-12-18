package skill_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	githubadapter "github.com/soulcodex/chameleon/internal/adapters/github"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

func TestInstallUsesExplicitTokenWithoutLeakingAndRejectsMissingToken(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := installedPayloadFiles()
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	t.Setenv(fixtureTokenEnv, fixtureToken)
	report, err := f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, TokenEnv: fixtureTokenEnv,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "token install report=%#v", report)
	requests := g.requestSnapshot()
	require.NotEmpty(t, requests)
	for _, request := range requests {
		assert.Equal(t, "Bearer "+fixtureToken, request.auth)
	}
	for _, path := range []string{testManifestFile, testLockFile, fixtureOwnershipPath} {
		assert.NotContains(t, f.read(path), fixtureToken)
	}
	assert.Contains(t, f.read(testManifestFile), "token_env: "+fixtureTokenEnv)

	fMissing, gMissing := newGitHubManifestFixture(t)
	gMissing.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	t.Setenv(fixtureTokenEnv, "")
	before := fMissing.tree()
	_, err = fMissing.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, TokenEnv: fixtureTokenEnv,
	})
	require.ErrorIs(t, err, skillapp.ErrAcquisitionTokenMissing)
	assert.Empty(t, gMissing.requestSnapshot())
	assert.Equal(t, before, fMissing.tree(), "missing token install changed tree")
	assertScratchClean(t)
}

func TestInstallRejectsRedirectProxyAndUntrustedTLSWithoutForwarding(t *testing.T) {
	var sentinelHits int32
	sentinel := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, _ *http.Request) {
		atomic.AddInt32(&sentinelHits, 1)
		writer.WriteHeader(http.StatusNoContent)
	}))
	defer sentinel.Close()
	t.Setenv("HTTPS_PROXY", sentinel.URL)
	t.Setenv("HTTP_PROXY", sentinel.URL)
	t.Setenv("ALL_PROXY", sentinel.URL)

	redirectFixture, gRedirect := newGitHubManifestFixture(t)
	t.Setenv(fixtureTokenEnv, fixtureToken)
	gRedirect.setRoute(fixtureRepoPrefix, fixtureRoute{
		status: http.StatusFound, location: sentinel.URL + "/steal", contentType: fixtureJSONContentType,
		body: []byte(fixtureDefaultBranchJSON),
	})
	beforeRedirect := redirectFixture.tree()
	_, err := redirectFixture.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, TokenEnv: fixtureTokenEnv,
	})
	require.ErrorIs(t, err, skillapp.ErrAcquisitionRedirect)
	assert.Zero(t, atomic.LoadInt32(&sentinelHits), "redirect reached foreign origin or proxy")
	assert.Equal(t, beforeRedirect, redirectFixture.tree())
	assertScratchClean(t)

	proxyFixture, gProxy := newGitHubManifestFixture(t)
	gProxy.addCommitRef(fixtureCommitA, fixtureTreeA, installedPayloadFiles())
	report, err := proxyFixture.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "proxy environment install report=%#v", report)
	assert.Zero(t, atomic.LoadInt32(&sentinelHits), "adapter used environment proxy")
	assert.Equal(t, fixtureAPIHost, gProxy.requestSnapshot()[0].host)
	assertScratchClean(t)

	tlsFixture, gTLS := newGitHubManifestFixture(t)
	gTLS.addCommitRef(fixtureCommitA, fixtureTreeA, installedPayloadFiles())
	tlsFixture.service = skillapp.NewService(
		tlsFixture.mutator, tlsFixture.mutator,
		manifestadapter.NewSkillEditor(tlsFixture.validator), manifestadapter.NewLockCodec(tlsFixture.validator),
		githubadapter.New(gTLS.untrustedTransport()),
	)
	beforeTLS := tlsFixture.tree()
	_, err = tlsFixture.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.ErrorIs(t, err, skillapp.ErrAcquisitionTransport)
	assert.Equal(t, beforeTLS, tlsFixture.tree(), "untrusted TLS install changed tree")
	assertScratchClean(t)
}

func TestInstallMapsHostileHTTPFailuresWithoutLeakingServerBodies(t *testing.T) {
	cases := []struct {
		name  string
		route fixtureRoute
		want  error
	}{
		{
			name:  "not found body",
			route: fixtureRoute{status: 404, contentType: fixtureJSONContentType, body: []byte(`{"message":"` + fixtureSecret + `"}`)},
			want:  skillapp.ErrAcquisitionNotFound,
		},
		{
			name:  "unauthorized body",
			route: fixtureRoute{status: 401, contentType: fixtureJSONContentType, body: []byte(`{"message":"` + fixtureSecret + `"}`)},
			want:  skillapp.ErrAcquisitionUnauthorized,
		},
		{
			name: "rate limited headers",
			route: fixtureRoute{
				status: 403, contentType: fixtureJSONContentType, body: []byte(`{"message":"` + fixtureSecret + `"}`),
				headers: map[string]string{"X-RateLimit-Remaining": "0"},
			},
			want: skillapp.ErrAcquisitionRateLimited,
		},
		{
			name:  "server error body",
			route: fixtureRoute{status: 500, contentType: fixtureJSONContentType, body: []byte(`{"message":"` + fixtureSecret + `"}`)},
			want:  skillapp.ErrAcquisitionTransport,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f, g := newGitHubManifestFixture(t)
			t.Setenv(fixtureTokenEnv, fixtureToken)
			g.setRoute(fixtureRepoPrefix, testCase.route)
			before := f.tree()
			_, err := f.installRemote(skillapp.InstallRequest{
				Source: fixtureRepoURL, Scope: testSharedScope, TokenEnv: fixtureTokenEnv,
			})
			require.ErrorIs(t, err, testCase.want)
			assert.NotContains(t, err.Error(), fixtureSecret)
			assert.NotContains(t, err.Error(), fixtureToken)
			assert.Equal(t, before, f.tree(), "hostile failure changed tree")
			assertScratchClean(t)
		})
	}
}

func TestInstallCancellationDuringBlockedBlobReadLeavesNoProtectedWrites(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := installedPayloadFiles()
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	content := []byte(remoteSkillBody)
	g.setRoute(fixtureBlobPrefix+fixtureBlobID(content), fixtureRoute{
		contentType: fixtureOctetContentType, block: true, blockBody: content[:5],
	})
	before := f.tree()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	result := make(chan error, 1)
	go func() {
		request := skillapp.InstallRequest{
			Selection: f.selection(), Source: fixtureRepoURL, Scope: testSharedScope,
		}
		_, installErr := f.service.Install(ctx, request)
		result <- installErr
	}()
	select {
	case <-g.blocked:
	case <-time.After(5 * time.Second):
		t.Fatal("fixture blob read was not reached")
	}
	cancel()
	select {
	case err := <-result:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(5 * time.Second):
		t.Fatal("canceled install did not return")
	}
	assert.Equal(t, before, f.tree(), "canceled install changed protected tree")
	assertScratchClean(t)
}
