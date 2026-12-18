// Package github adapts bounded go-github API acquisition behind application ports.
package github

import (
	"context"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"hash"
	"io"
	"net/http"
	"os"
	"time"

	gogithub "github.com/google/go-github/v93/github"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	defaultGitHubAPI    = "https://api.github.com/"
	rawBlobMediaType    = "application/vnd.github.v3.raw"
	blobRequestPathFmt  = "repos/%s/%s/git/blobs/%s"
	gitBlobHeaderFormat = "blob %d\x00"
	sha1HexLength       = 40
	sha256HexLength     = 64
	lowerAzStart        = 'a'
	lowerAzEnd          = 'z'
	upperAzStart        = 'A'
	upperAzEnd          = 'Z'
	digitStart          = '0'
	digitEnd            = '9'
)

// Adapter is the reusable GitHub acquisition factory with immutable configuration.
type Adapter struct {
	base *http.Transport
}

// NewSession creates one invocation-owned acquisition session.
func (a *Adapter) NewSession() skillapp.Acquisition {
	session := &operation{transport: privateTransport(a.base), start: time.Now()}
	session.httpClient = &http.Client{
		Transport: &boundedTransport{base: session.transport, op: session},
		Jar:       nil,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return errRedirectRefused
		},
		Timeout: requestTimeout,
	}
	return session
}

// Resolve resolves one validated selector to an immutable commit and bounded tree metadata.
func (o *operation) Resolve(ctx context.Context, request skillapp.ResolveRequest) (skillapp.ResolvedSnapshot, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.ResolvedSnapshot{}, err
	}
	if !validRepositoryPart(request.Repository.Owner) || !validRepositoryPart(request.Repository.Name) ||
		request.TokenEnv != "" && !harness.ValidEnvironmentName(request.TokenEnv) ||
		request.RequestedRef != "" && !skilldomain.ValidRefSelector(request.RequestedRef) {
		return skillapp.ResolvedSnapshot{}, skillapp.ErrAcquisitionInvalid
	}
	token, err := readToken(request.TokenEnv)
	if err != nil {
		return skillapp.ResolvedSnapshot{}, err
	}
	options := []gogithub.ClientOptionsFunc{
		gogithub.WithHTTPClient(o.httpClient),
		gogithub.WithDisableRateLimitCheck(),
	}
	if token != "" {
		options = append(options, gogithub.WithAuthToken(token))
	}
	client, err := gogithub.NewClient(options...)
	if err != nil {
		return skillapp.ResolvedSnapshot{}, skillapp.ErrAcquisitionTransport
	}
	if client.BaseURL() != defaultGitHubAPI {
		return skillapp.ResolvedSnapshot{}, skillapp.ErrAcquisitionInvalid
	}
	o.repository = request.Repository
	o.commit = ""
	o.treeID = ""
	o.client = client
	snapshot, err := o.resolve(ctx, request.RequestedRef)
	if err != nil {
		return skillapp.ResolvedSnapshot{}, err
	}
	o.commit = snapshot.Commit
	o.treeID = snapshot.TreeID
	return snapshot, nil
}

func readToken(name string) (string, error) {
	if name == "" {
		return "", nil
	}
	value, ok := os.LookupEnv(name)
	if !ok || value == "" {
		return "", skillapp.ErrAcquisitionTokenMissing
	}
	return value, nil
}

func validRepositoryPart(part string) bool {
	if part == "" {
		return false
	}
	for index := 0; index < len(part); index++ {
		character := part[index]
		if character >= lowerAzStart && character <= lowerAzEnd ||
			character >= upperAzStart && character <= upperAzEnd ||
			character >= digitStart && character <= digitEnd ||
			character == '.' || character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}

// FetchBlob streams one immutable Git blob and verifies exact size and identity.
func (o *operation) FetchBlob(ctx context.Context, request skillapp.BlobRequest, writer io.Writer) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if writer == nil || o == nil || o.client == nil {
		return skillapp.ErrAcquisitionInvalid
	}
	if request.Repository.Owner != o.repository.Owner || request.Repository.Name != o.repository.Name ||
		request.Commit != o.commit || request.TreeID != o.treeID {
		return skillapp.ErrAcquisitionInvalid
	}
	if !validRepositoryPart(request.Repository.Owner) || !validRepositoryPart(request.Repository.Name) ||
		request.Path == "" || !skilldomain.ValidResourcePath(request.Path) {
		return skillapp.ErrAcquisitionInvalid
	}
	if request.Size < 0 || request.Size > maxBlobResponseBytes {
		return skillapp.ErrAcquisitionLimits
	}
	if !skilldomain.CommitID(request.BlobID) {
		return skillapp.ErrAcquisitionMalformed
	}
	hasher, err := newBlobHasher(request.BlobID)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintf(hasher, gitBlobHeaderFormat, request.Size)
	verifier := &blobVerifier{
		writer:       writer,
		expectedSize: request.Size,
		expectedID:   request.BlobID,
		hasher:       hasher,
	}
	relative := fmt.Sprintf(blobRequestPathFmt, request.Repository.Owner, request.Repository.Name, request.BlobID)
	err = o.call(ctx, func(requestCtx context.Context) error {
		request, requestErr := o.client.NewRequest(withRawResponseLimit(requestCtx), http.MethodGet, relative, nil)
		if requestErr != nil {
			return requestErr
		}
		request.Header.Set("Accept", rawBlobMediaType)
		_, doErr := o.client.Do(request, verifier)
		return doErr
	})
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	return verifier.verify()
}

func newBlobHasher(identifier string) (hash.Hash, error) {
	switch len(identifier) {
	case sha1HexLength:
		return sha1.New(), nil
	case sha256HexLength:
		return sha256.New(), nil
	default:
		return nil, skillapp.ErrAcquisitionMalformed
	}
}

type blobVerifier struct {
	writer       io.Writer
	expectedSize int64
	expectedID   string
	hasher       hash.Hash
	written      int64
}

func (v *blobVerifier) Write(data []byte) (int, error) {
	if v.written+int64(len(data)) > v.expectedSize {
		return 0, errBlobSize
	}
	written, err := v.writer.Write(data)
	if written > 0 {
		_, _ = v.hasher.Write(data[:written])
		v.written += int64(written)
	}
	if err != nil {
		return written, skillapp.ErrAcquisitionScratch
	}
	if written != len(data) {
		return written, errBlobWrite
	}
	return written, nil
}

func (v *blobVerifier) verify() error {
	if v.written != v.expectedSize || hex.EncodeToString(v.hasher.Sum(nil)) != v.expectedID {
		return skillapp.ErrAcquisitionBlobMismatch
	}
	return nil
}
