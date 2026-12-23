package cli_test

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"log"
	"math/big"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type m1GitHubFixture struct {
	t        *testing.T
	server   *http.Server
	caPEM    []byte
	mu       sync.Mutex
	routes   map[string]m1Route
	requests []m1Request
}

type m1Runtime struct {
	t             *testing.T
	binary        string
	work          string
	home          string
	restricted    string
	root          string
	processScript string
	processMarker string
	env           []string
	outputs       []string
}

func newM1GitHubFixture(t *testing.T) *m1GitHubFixture {
	t.Helper()
	listener, err := net.Listen("tcp", m1FixedAddress)
	require.NoError(t, err, "fixture must bind fixed loopback origin %s", m1FixedAddress)
	require.Equal(t, m1FixedAddress, listener.Addr().String())
	certificate, caPEM := m1FixtureCertificate(t)
	fixture := &m1GitHubFixture{t: t, caPEM: caPEM, routes: make(map[string]m1Route)}
	server := &http.Server{Handler: http.HandlerFunc(fixture.serveHTTP), ErrorLog: log.New(io.Discard, "", 0)}
	fixture.server = server
	tlsListener := tls.NewListener(listener, &tls.Config{
		Certificates: []tls.Certificate{certificate},
		MinVersion:   tls.VersionTLS12,
	})
	go func() { _ = server.Serve(tlsListener) }()
	t.Cleanup(func() {
		_ = server.Close()
		_ = listener.Close()
	})
	return fixture
}

func m1FixtureCertificate(t *testing.T) (tls.Certificate, []byte) {
	t.Helper()
	now := time.Now()
	caKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	caTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "Chameleon M1 Fixture CA"},
		NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		IsCA: true, BasicConstraintsValid: true, KeyUsage: x509.KeyUsageCertSign,
	}
	caDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, &caKey.PublicKey, caKey)
	require.NoError(t, err)
	caCert, err := x509.ParseCertificate(caDER)
	require.NoError(t, err)
	caPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: caDER})
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	require.NoError(t, err)
	leafTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(2), Subject: pkix.Name{CommonName: m1APIHost},
		DNSNames: []string{m1APIHost}, NotBefore: now.Add(-time.Hour), NotAfter: now.Add(time.Hour),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTemplate, caCert, &leafKey.PublicKey, caKey)
	require.NoError(t, err)
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: leafDER})
	keyDER, err := x509.MarshalECPrivateKey(leafKey)
	require.NoError(t, err)
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER})
	certificate, err := tls.X509KeyPair(certPEM, keyPEM)
	require.NoError(t, err)
	return certificate, caPEM
}

func (g *m1GitHubFixture) writeCACertificate(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, g.caPEM, 0o600))
}

func (g *m1GitHubFixture) serveHTTP(writer http.ResponseWriter, request *http.Request) {
	g.record(request)
	if request.Method != http.MethodGet {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	g.mu.Lock()
	route, ok := g.routes[request.URL.Path]
	g.mu.Unlock()
	if !ok {
		writer.Header().Set("Content-Type", m1JSONContentType)
		writer.WriteHeader(http.StatusNotFound)
		_, _ = writer.Write([]byte(`{"message":"fixture route missing"}`))
		return
	}
	if route.contentType != "" {
		writer.Header().Set("Content-Type", route.contentType)
	}
	status := route.status
	if status == 0 {
		status = http.StatusOK
	}
	writer.WriteHeader(status)
	_, _ = writer.Write(route.body)
}

func (g *m1GitHubFixture) record(request *http.Request) {
	recorded := m1Request{
		method: request.Method, path: request.URL.Path, host: request.Host,
		authorized: request.Header.Get(m1Authorization) == m1BearerPrefix+m1TokenValue,
	}
	if request.TLS != nil {
		recorded.secure = true
		recorded.serverName = request.TLS.ServerName
		recorded.tlsVersion = request.TLS.Version
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.requests = append(g.requests, recorded)
}

func (g *m1GitHubFixture) requestSnapshot() []m1Request {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]m1Request(nil), g.requests...)
}

func (g *m1GitHubFixture) requestCount() int {
	return len(g.requestSnapshot())
}

func (g *m1GitHubFixture) hitCount(path string) int {
	count := 0
	for _, request := range g.requestSnapshot() {
		if request.path == path {
			count++
		}
	}
	return count
}

func newM1Runtime(t *testing.T, base string, fixture *m1GitHubFixture) *m1Runtime {
	t.Helper()
	binary := filepath.Join(base, m1BinaryName)
	buildCLI(t, binary)
	work := filepath.Join(base, m1BaseWorkDir)
	restricted := filepath.Join(base, m1RestrictedDir)
	home := filepath.Join(base, m1HomeDir)
	for _, directory := range []string{work, restricted, home} {
		require.NoError(t, os.Mkdir(directory, 0o755))
	}
	processScript := filepath.Join(base, m1ProcessScript)
	processMarker := filepath.Join(base, m1ProcessMarker)
	writeFile(t, processScript, fmt.Sprintf(m1ProcessScriptFmt, processMarker))
	require.NoError(t, os.Chmod(processScript, 0o755))
	caPath := filepath.Join(base, m1CAFileName)
	fixture.writeCACertificate(t, caPath)
	env := []string{
		"PATH=" + restricted,
		"HOME=" + home,
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", m1ShareDir),
		"XDG_CACHE_HOME=" + filepath.Join(home, m1CacheDir),
		"XDG_STATE_HOME=" + filepath.Join(home, ".local", m1StateDir),
		"TMPDIR=" + restricted,
		"SSL_CERT_FILE=" + caPath,
		m1TokenEnv + "=" + m1TokenValue,
	}
	return &m1Runtime{
		t: t, binary: binary, work: work, home: home, restricted: restricted,
		root: filepath.Join(work, testHarnessDir), processScript: processScript,
		processMarker: processMarker, env: env,
	}
}

func (r *m1Runtime) run(args ...string) (int, string, string) {
	r.t.Helper()
	var stdout, stderr bytes.Buffer
	command := exec.Command(r.binary, args...)
	command.Dir = r.work
	command.Env = r.env
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	out, errOut := stdout.String(), stderr.String()
	r.outputs = append(r.outputs, out, errOut)
	if err == nil {
		return 0, out, errOut
	}
	var exitErr *exec.ExitError
	require.True(r.t, errors.As(err, &exitErr), testRunArgsFormat, args, err)
	return exitErr.ExitCode(), out, errOut
}

func (r *m1Runtime) runRoot(args ...string) (int, string, string) {
	r.t.Helper()
	combined := append(append([]string(nil), args...), testRootFlag, testHarnessDir)
	return r.run(combined...)
}
