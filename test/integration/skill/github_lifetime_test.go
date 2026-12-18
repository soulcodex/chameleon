package skill_test

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	githubadapter "github.com/soulcodex/chameleon/internal/adapters/github"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/application/change"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	lifetimeAlphaRepo  = fixtureAlphaName
	lifetimeBetaRepo   = fixtureBetaName
	lifetimeAlphaEnv   = "SYNTHETIC_ALPHA_TOKEN"
	lifetimeBetaEnv    = "SYNTHETIC_BETA_TOKEN"
	lifetimeAlphaToken = "synthetic-alpha-token-value"
	lifetimeBetaToken  = "synthetic-beta-token-value"
)

type fixtureGate struct {
	reached chan struct{}
	release chan struct{}
	once    sync.Once
}

func newFixtureGate() *fixtureGate {
	return &fixtureGate{reached: make(chan struct{}), release: make(chan struct{})}
}

func addLifetimeRepo(g *githubFixture, repoName, commitID, treeID string, files []fixtureFile, gatePath string, gate *fixtureGate) {
	prefix := "/repos/" + fixtureOwner + "/" + repoName
	g.setJSON(prefix, http.StatusOK, map[string]any{fixtureKeyDefaultBranch: fixtureDefaultBranch})
	g.setJSON(prefix+"/git/ref/heads/main", http.StatusOK, map[string]any{
		fixtureKeyRef: fixtureDefaultRef,
		fixtureKeyObject: map[string]any{
			fixtureKeyType: fixtureKeyCommit,
			fixtureKeySHA:  commitID,
		},
	})
	entries := make([]map[string]any, 0, len(files))
	for _, file := range files {
		mode := "100644"
		if file.Executable {
			mode = "100755"
		}
		entries = append(entries, map[string]any{
			fixtureKeyPath: file.Path,
			fixtureKeyMode: mode,
			fixtureKeyType: fixtureBlobKind,
			fixtureKeySHA:  fixtureBlobID(file.Content),
			fixtureKeySize: len(file.Content),
		})
	}
	g.setJSON(prefix+"/git/trees/"+treeID, http.StatusOK, map[string]any{
		fixtureKeySHA: treeID, fixtureKeyTree: entries, fixtureKeyTruncated: false,
	})
	g.setJSON(prefix+"/git/commits/"+commitID, http.StatusOK, map[string]any{
		fixtureKeySHA: commitID, fixtureKeyTree: map[string]any{fixtureKeySHA: treeID},
	})
	for _, file := range files {
		route := fixtureRoute{body: file.Content, contentType: fixtureOctetContentType}
		if file.Path == gatePath {
			route.gate = gate
		}
		g.setRoute(prefix+"/git/blobs/"+fixtureBlobID(file.Content), route)
	}
}

func newSharedLifetimeHarness(t *testing.T, acquisition *githubadapter.Adapter) *fixture {
	t.Helper()
	f := newFixture(t)
	scopes, profiles := defaultScopesProfiles()
	writeBaseManifest(f, scopes, profiles, emptyEntriesBlock())
	f.service = skillapp.NewService(
		f.mutator, f.mutator,
		manifestadapter.NewSkillEditor(f.validator), manifestadapter.NewLockCodec(f.validator),
		acquisition,
	)
	return f
}

func lifetimeSkillFiles(name string) []fixtureFile {
	return []fixtureFile{
		{Path: fixtureSkillFileName, Content: []byte(validSkillContent(name, name+" fixture", "# "+name))},
		{Path: fixtureToolPath, Content: []byte("#!/bin/sh\necho " + name + "\n"), Executable: true},
	}
}

func waitForFixtureGate(t *testing.T, gate *fixtureGate, label string) {
	t.Helper()
	select {
	case <-gate.reached:
	case <-time.After(5 * time.Second):
		t.Fatalf("fixture gate %s was not reached", label)
	}
}

func TestConcurrentInvocationsUseOwnedAcquisitionState(t *testing.T) {
	g := newGitHubFixture(t)
	alphaGate := newFixtureGate()
	betaGate := newFixtureGate()
	alphaFiles := lifetimeSkillFiles(lifetimeAlphaRepo)
	betaFiles := lifetimeSkillFiles(lifetimeBetaRepo)
	addLifetimeRepo(g, lifetimeAlphaRepo, fixtureCommitA, fixtureTreeA, alphaFiles, fixtureSkillFileName, alphaGate)
	addLifetimeRepo(g, lifetimeBetaRepo, fixtureCommitB, fixtureTreeB, betaFiles, fixtureSkillFileName, betaGate)
	shared := githubadapter.New(g.baseTransport())
	fA := newSharedLifetimeHarness(t, shared)
	fB := newSharedLifetimeHarness(t, shared)
	scratch := filepath.Join(t.TempDir(), "scratch")
	require.NoError(t, os.Mkdir(scratch, 0o700))
	t.Setenv(fixtureTempDirEnv, scratch)
	t.Setenv(lifetimeAlphaEnv, lifetimeAlphaToken)
	t.Setenv(lifetimeBetaEnv, lifetimeBetaToken)

	type installResult struct {
		report change.Report
		err    error
	}
	alphaResult := make(chan installResult, 1)
	betaResult := make(chan installResult, 1)
	go func() {
		report, err := fA.installRemote(skillapp.InstallRequest{
			Source: fixtureOwner + "/" + lifetimeAlphaRepo, Scope: testSharedScope, TokenEnv: lifetimeAlphaEnv,
		})
		alphaResult <- installResult{report: report, err: err}
	}()
	waitForFixtureGate(t, alphaGate, lifetimeAlphaRepo)
	go func() {
		report, err := fB.installRemote(skillapp.InstallRequest{
			Source: fixtureOwner + "/" + lifetimeBetaRepo, Scope: testSharedScope, TokenEnv: lifetimeBetaEnv,
		})
		betaResult <- installResult{report: report, err: err}
	}()
	waitForFixtureGate(t, betaGate, lifetimeBetaRepo)
	close(alphaGate.release)
	close(betaGate.release)

	alpha := <-alphaResult
	beta := <-betaResult
	require.NoError(t, alpha.err, "alpha install failed")
	require.NoError(t, beta.err, "beta install failed")
	require.False(t, alpha.report.HasConflicts(), "alpha conflicts=%#v", alpha.report.Conflicts)
	require.False(t, beta.report.HasConflicts(), "beta conflicts=%#v", beta.report.Conflicts)

	alphaBody := validSkillContent(lifetimeAlphaRepo, lifetimeAlphaRepo+" fixture", "# "+lifetimeAlphaRepo)
	betaBody := validSkillContent(lifetimeBetaRepo, lifetimeBetaRepo+" fixture", "# "+lifetimeBetaRepo)
	assert.Equal(t, alphaBody, fA.read("skills/shared/alpha/"+fixtureSkillFileName))
	assert.Equal(t, betaBody, fB.read("skills/shared/beta/"+fixtureSkillFileName))
	assert.Equal(t, os.FileMode(0o755), fileMode(t, filepath.Join(fA.root, "skills/shared/alpha/bin/tool.sh")))
	assert.Equal(t, os.FileMode(0o755), fileMode(t, filepath.Join(fB.root, "skills/shared/beta/bin/tool.sh")))
	assert.Contains(t, fA.read(testLockFile), `"resolved_commit":"`+fixtureCommitA+`"`)
	assert.Contains(t, fA.read(testLockFile), `"id":"alpha"`)
	assert.Contains(t, fB.read(testLockFile), `"resolved_commit":"`+fixtureCommitB+`"`)
	assert.Contains(t, fB.read(testLockFile), `"id":"beta"`)
	for _, root := range []*fixture{fA, fB} {
		for _, path := range []string{testManifestFile, testLockFile, fixtureOwnershipPath} {
			content := root.read(path)
			assert.NotContains(t, content, lifetimeAlphaToken)
			assert.NotContains(t, content, lifetimeBetaToken)
		}
	}
	alphaPath := "/repos/" + fixtureOwner + "/" + lifetimeAlphaRepo
	betaPath := "/repos/" + fixtureOwner + "/" + lifetimeBetaRepo
	for _, request := range g.requestSnapshot() {
		isAlpha := request.path == alphaPath || strings.HasPrefix(request.path, alphaPath+"/")
		isBeta := request.path == betaPath || strings.HasPrefix(request.path, betaPath+"/")
		switch {
		case isAlpha:
			assert.Equal(t, "Bearer "+lifetimeAlphaToken, request.auth, "alpha request crossed credentials")
		case isBeta:
			assert.Equal(t, "Bearer "+lifetimeBetaToken, request.auth, "beta request crossed credentials")
		default:
			t.Fatalf("unexpected fixture path %q", request.path)
		}
	}
	assertScratchClean(t)
}
