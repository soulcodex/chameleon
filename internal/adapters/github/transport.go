package github

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"net"
	"net/http"
	"sync"
	"time"

	gogithub "github.com/google/go-github/v93/github"

	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	maxResponseHeaderBytes  int64 = 16 * 1024
	maxJSONResponseBytes    int64 = 8 * 1024 * 1024
	maxBlobResponseBytes    int64 = 10 * 1024 * 1024
	maxTotalResponseBytes   int64 = 64 * 1024 * 1024
	maxRequestsPerOperation       = 1024
	requestTimeout                = 30 * time.Second
	operationTimeout              = 5 * time.Minute
	dialTimeout                   = 30 * time.Second
	keepAliveTimeout              = 30 * time.Second
	tlsHandshakeTimeout           = 30 * time.Second
	responseHeaderTimeout         = 30 * time.Second
)

var (
	errRedirectRefused = errors.New("redirect refused")
	errRequestLimit    = errors.New("request limit exceeded")
	errResponseLimit   = errors.New("response byte limit exceeded")
	errTotalLimit      = errors.New("total response byte limit exceeded")
)

type rawResponseKey struct{}

// operation is one invocation-owned acquisition session.
type operation struct {
	transport  *http.Transport
	httpClient *http.Client
	client     *gogithub.Client
	repository skilldomain.Repository
	commit     string
	treeID     string
	start      time.Time
	mu         sync.Mutex
	requests   int
	totalBytes int64
}

type boundedTransport struct {
	base *http.Transport
	op   *operation
}

type boundedResponseBody struct {
	body      io.ReadCloser
	remaining int64
	op        *operation
}

// New constructs a reusable GitHub acquisition factory for the fixed public GitHub API origin.
// A nonnil base transport only supplies controlled TLS roots and dialing; proxy,
// redirect, timeout, header and transfer limits remain adapter-owned per invocation.
func New(base *http.Transport) *Adapter {
	return &Adapter{base: base}
}

func privateTransport(base *http.Transport) *http.Transport {
	if base == nil {
		return defaultTransport()
	}
	transport := base.Clone()
	transport.Proxy = nil
	transport.MaxResponseHeaderBytes = maxResponseHeaderBytes
	transport.ResponseHeaderTimeout = responseHeaderTimeout
	transport.DisableKeepAlives = true
	if transport.TLSClientConfig == nil {
		transport.TLSClientConfig = secureTLSConfig()
		return transport
	}
	tlsConfig := transport.TLSClientConfig.Clone()
	tlsConfig.InsecureSkipVerify = false
	transport.TLSClientConfig = tlsConfig
	return transport
}

func defaultTransport() *http.Transport {
	dialer := &net.Dialer{Timeout: dialTimeout, KeepAlive: keepAliveTimeout}
	return &http.Transport{
		Proxy:                  nil,
		DialContext:            dialer.DialContext,
		ForceAttemptHTTP2:      true,
		DisableKeepAlives:      true,
		TLSHandshakeTimeout:    tlsHandshakeTimeout,
		ResponseHeaderTimeout:  responseHeaderTimeout,
		MaxResponseHeaderBytes: maxResponseHeaderBytes,
		TLSClientConfig:        secureTLSConfig(),
	}
}

func secureTLSConfig() *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS12}
}

func (t *boundedTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if err := req.Context().Err(); err != nil {
		return nil, err
	}
	if !t.op.reserveRequest() {
		return nil, errRequestLimit
	}
	resp, err := t.base.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	limit := maxJSONResponseBytes
	if raw, _ := req.Context().Value(rawResponseKey{}).(bool); raw {
		limit = maxBlobResponseBytes
	}
	resp.Body = &boundedResponseBody{body: resp.Body, remaining: limit, op: t.op}
	return resp, nil
}

func (o *operation) reserveRequest() bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.requests >= maxRequestsPerOperation {
		return false
	}
	o.requests++
	return true
}

func (o *operation) addBytes(count int64) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.totalBytes+count > maxTotalResponseBytes {
		return false
	}
	o.totalBytes += count
	return true
}

func (b *boundedResponseBody) Read(buffer []byte) (int, error) {
	if len(buffer) == 0 {
		return 0, nil
	}
	if b.remaining == 0 {
		var probe [1]byte
		count, err := b.body.Read(probe[:])
		if count > 0 {
			return 0, errResponseLimit
		}
		if err != nil {
			return 0, err
		}
		return 0, errResponseLimit
	}
	if int64(len(buffer)) > b.remaining {
		buffer = buffer[:b.remaining]
	}
	count, err := b.body.Read(buffer)
	b.remaining -= int64(count)
	if count > 0 && !b.op.addBytes(int64(count)) {
		return count, errTotalLimit
	}
	return count, err
}

func (b *boundedResponseBody) Close() error {
	return b.body.Close()
}

func withRawResponseLimit(ctx context.Context) context.Context {
	return context.WithValue(ctx, rawResponseKey{}, true)
}
