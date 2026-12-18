package skill_test

import (
	"context"
	"crypto/sha1"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	githubadapter "github.com/soulcodex/chameleon/internal/adapters/github"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/application/change"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	fixtureOwner      = "acme"
	fixtureRepoName   = "skills"
	fixtureRepoURL    = "https://github.com/acme/skills.git"
	fixtureTokenEnv   = "SYNTHETIC_SKILLS_TOKEN"
	fixtureToken      = "synthetic-fixture-token-value"
	fixtureSecret     = "HOSTILE_SECRET_MARKER"
	fixtureCommitA    = "1111111111111111111111111111111111111111"
	fixtureCommitB    = "2222222222222222222222222222222222222222"
	fixtureTreeA      = "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	fixtureTreeB      = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	fixtureTagObject  = "cccccccccccccccccccccccccccccccccccccccc"
	fixtureCommitC    = "3333333333333333333333333333333333333333"
	fixtureTreeC      = "dddddddddddddddddddddddddddddddddddddddd"
	fixtureRepoPrefix = "/repos/" + fixtureOwner + "/" + fixtureRepoName
	fixtureBlobPrefix = fixtureRepoPrefix + "/git/blobs/"
	fixtureTreePrefix = fixtureRepoPrefix + "/git/trees/"
	fixtureCommitPath = fixtureRepoPrefix + "/git/commits/"
	fixtureRefPrefix  = fixtureRepoPrefix + "/git/ref/"
	fixtureTagPrefix  = fixtureRepoPrefix + "/git/tags/"
)

type fixtureFile struct {
	Path       string
	Content    []byte
	Executable bool
}

type fixtureRoute struct {
	status      int
	body        []byte
	contentType string
	headers     map[string]string
	location    string
	block       bool
	blockBody   []byte
	gate        *fixtureGate
}

type fixtureRequest struct {
	path string
	auth string
	host string
}

type githubFixture struct {
	t         *testing.T
	server    *http.Server
	addr      string
	roots     *x509.CertPool
	stop      chan struct{}
	blocked   chan struct{}
	blockOnce sync.Once
	mu        sync.Mutex
	routes    map[string]fixtureRoute
	requests  []fixtureRequest
}

func newGitHubFixture(t *testing.T) *githubFixture {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	certificate, roots := fixtureCertificate(t)
	g := &githubFixture{
		t:       t,
		addr:    listener.Addr().String(),
		roots:   roots,
		stop:    make(chan struct{}),
		blocked: make(chan struct{}),
		routes:  make(map[string]fixtureRoute),
	}
	server := &http.Server{Handler: http.HandlerFunc(g.serveHTTP), ErrorLog: log.New(io.Discard, "", 0)}
	g.server = server
	tlsListener := tls.NewListener(listener, &tls.Config{Certificates: []tls.Certificate{certificate}, MinVersion: tls.VersionTLS12})
	go func() { _ = server.Serve(tlsListener) }()
	t.Cleanup(func() {
		close(g.stop)
		_ = server.Close()
		_ = listener.Close()
	})
	return g
}

func (g *githubFixture) baseTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: 5 * time.Second}
	return &http.Transport{
		DialContext: func(ctx context.Context, network, _ string) (net.Conn, error) {
			return dialer.DialContext(ctx, network, g.addr)
		},
		TLSClientConfig: &tls.Config{RootCAs: g.roots},
	}
}

func (g *githubFixture) untrustedTransport() *http.Transport {
	transport := g.baseTransport()
	transport.TLSClientConfig = &tls.Config{RootCAs: x509.NewCertPool()}
	return transport
}

func (g *githubFixture) adapter() *githubadapter.Adapter {
	return githubadapter.New(g.baseTransport())
}

func (g *githubFixture) setRoute(path string, route fixtureRoute) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.routes[path] = route
}

func (g *githubFixture) setJSON(path string, status int, value any) {
	data, err := json.Marshal(value)
	require.NoError(g.t, err)
	g.setRoute(path, fixtureRoute{status: status, body: data, contentType: fixtureJSONContentType})
}

func (g *githubFixture) deleteRoute(path string) {
	g.mu.Lock()
	defer g.mu.Unlock()
	delete(g.routes, path)
}

func (g *githubFixture) serveHTTP(writer http.ResponseWriter, request *http.Request) {
	g.record(request)
	g.mu.Lock()
	route, ok := g.routes[request.URL.Path]
	g.mu.Unlock()
	if !ok {
		writer.Header().Set("Content-Type", fixtureJSONContentType)
		writer.WriteHeader(http.StatusNotFound)
		_, _ = writer.Write([]byte(`{"message":"fixture route missing"}`))
		return
	}
	for key, value := range route.headers {
		writer.Header().Set(key, value)
	}
	if route.contentType != "" {
		writer.Header().Set("Content-Type", route.contentType)
	}
	if route.location != "" {
		writer.Header().Set("Location", route.location)
	}
	status := route.status
	if status == 0 {
		status = http.StatusOK
	}
	if route.gate != nil {
		writer.WriteHeader(status)
		route.gate.once.Do(func() { close(route.gate.reached) })
		select {
		case <-route.gate.release:
		case <-request.Context().Done():
		case <-g.stop:
		}
		_, _ = writer.Write(route.body)
		return
	}
	if route.block {
		writer.WriteHeader(status)
		if len(route.blockBody) > 0 {
			_, _ = writer.Write(route.blockBody)
		}
		if flusher, ok := writer.(http.Flusher); ok {
			flusher.Flush()
		}
		g.blockOnce.Do(func() { close(g.blocked) })
		select {
		case <-request.Context().Done():
		case <-g.stop:
		}
		return
	}
	writer.WriteHeader(status)
	_, _ = writer.Write(route.body)
}

func (g *githubFixture) record(request *http.Request) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, fixtureRequest{
		path: request.URL.Path,
		auth: request.Header.Get("Authorization"),
		host: request.Host,
	})
}

func (g *githubFixture) requestSnapshot() []fixtureRequest {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]fixtureRequest(nil), g.requests...)
}

func (g *githubFixture) hitCount(path string) int {
	count := 0
	for _, request := range g.requestSnapshot() {
		if request.path == path {
			count++
		}
	}
	return count
}

func fixtureBlobID(content []byte) string {
	hasher := sha1.New()
	_, _ = fmt.Fprintf(hasher, "blob %d\x00", len(content))
	_, _ = hasher.Write(content)
	return hex.EncodeToString(hasher.Sum(nil))
}

func (g *githubFixture) addFiles(files []fixtureFile) {
	for _, file := range files {
		g.setRoute(fixtureBlobPrefix+fixtureBlobID(file.Content), fixtureRoute{
			body: file.Content, contentType: fixtureOctetContentType,
		})
	}
}

func (g *githubFixture) addCommit(commitID, treeID string, files []fixtureFile) {
	entries := make([]map[string]any, 0, len(files))
	for _, file := range files {
		mode := "100644"
		if file.Executable {
			mode = "100755"
		}
		entries = append(entries, map[string]any{
			fixtureKeyPath: file.Path, fixtureKeyMode: mode, fixtureKeyType: fixtureBlobKind,
			fixtureKeySHA: fixtureBlobID(file.Content), fixtureKeySize: len(file.Content),
		})
	}
	g.addFiles(files)
	g.setJSON(fixtureTreePrefix+treeID, http.StatusOK, map[string]any{
		fixtureKeySHA: treeID, fixtureKeyTree: entries, fixtureKeyTruncated: false,
	})
	g.setJSON(fixtureCommitPath+commitID, http.StatusOK, map[string]any{
		fixtureKeySHA: commitID, fixtureKeyTree: map[string]any{fixtureKeySHA: treeID},
	})
}

func (g *githubFixture) addCommitRef(commitID, treeID string, files []fixtureFile) {
	g.setJSON(fixtureRepoPrefix, http.StatusOK, map[string]any{fixtureKeyDefaultBranch: fixtureDefaultBranch})
	g.setJSON(fixtureRefPrefix+"heads/main", http.StatusOK, map[string]any{
		fixtureKeyRef: fixtureDefaultRef, fixtureKeyObject: map[string]any{fixtureKeyType: fixtureKeyCommit, fixtureKeySHA: commitID},
	})
	g.addCommit(commitID, treeID, files)
}

func newGitHubSkillFixture(t *testing.T) (*fixture, *githubFixture) {
	t.Helper()
	f := newFixture(t)
	g := newGitHubFixture(t)
	scratch := filepath.Join(t.TempDir(), "scratch")
	require.NoError(t, os.Mkdir(scratch, 0o700))
	t.Setenv(fixtureTempDirEnv, scratch)
	editor := manifestadapter.NewSkillEditor(f.validator)
	codec := manifestadapter.NewLockCodec(f.validator)
	f.service = skillapp.NewService(f.mutator, f.mutator, editor, codec, g.adapter())
	return f, g
}

func newGitHubManifestFixture(t *testing.T) (*fixture, *githubFixture) {
	t.Helper()
	f, g := newGitHubSkillFixture(t)
	scopes, profiles := defaultScopesProfiles()
	writeBaseManifest(f, scopes, profiles, emptyEntriesBlock())
	return f, g
}

func (f *fixture) installRemote(request skillapp.InstallRequest) (change.Report, error) {
	request.Selection = f.selection()
	return f.service.Install(context.Background(), request)
}

func (f *fixture) restoreLocked(request skillapp.RestoreRequest) (change.Report, error) {
	request.Selection = f.selection()
	return f.service.Restore(context.Background(), request)
}
