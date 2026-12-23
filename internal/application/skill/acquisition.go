package skill

import (
	"context"
	"errors"
	"io"

	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// EntryKind classifies one repository tree file entry.
type EntryKind string

// Supported repository tree file kinds.
const (
	EntryRegular    EntryKind = "regular"
	EntryExecutable EntryKind = "executable"
	EntrySymlink    EntryKind = "symlink"
	EntryGitlink    EntryKind = "gitlink"
	EntrySpecial    EntryKind = "special"
)

var (
	// ErrAcquisitionInvalid reports an invalid acquisition request identity.
	ErrAcquisitionInvalid = errors.New("skill acquisition request is invalid")
	// ErrAcquisitionTokenMissing reports an absent or empty declared token environment value.
	ErrAcquisitionTokenMissing = errors.New("skill acquisition token environment is missing or empty")
	// ErrAcquisitionNotFound reports a missing repository, ref or object.
	ErrAcquisitionNotFound = errors.New("skill acquisition target was not found")
	// ErrAcquisitionUnauthorized reports refused repository authentication or authorization.
	ErrAcquisitionUnauthorized = errors.New("skill acquisition authorization failed")
	// ErrAcquisitionRateLimited reports an exhausted provider rate limit.
	ErrAcquisitionRateLimited = errors.New("skill acquisition rate limit exceeded")
	// ErrAcquisitionLimits reports an exceeded transfer, size, entry, depth or time ceiling.
	ErrAcquisitionLimits = errors.New("skill acquisition limit exceeded")
	// ErrAcquisitionRedirect reports a refused HTTP redirect.
	ErrAcquisitionRedirect = errors.New("skill acquisition redirect was refused")
	// ErrAcquisitionTransport reports a failed private HTTPS transport exchange.
	ErrAcquisitionTransport = errors.New("skill acquisition transport failed")
	// ErrAcquisitionMalformed reports a malformed provider response or object.
	ErrAcquisitionMalformed = errors.New("skill acquisition response was malformed")
	// ErrAcquisitionBlobMismatch reports streamed blob identity or size disagreement.
	ErrAcquisitionBlobMismatch = errors.New("skill acquisition blob identity did not match")
	// ErrAcquisitionScratch reports a failure writing or closing operation scratch.
	ErrAcquisitionScratch = errors.New("skill acquisition scratch I/O failed")
)

// ResolveRequest asks for an immutable snapshot of one validated repository selector.
type ResolveRequest struct {
	Repository   skilldomain.Repository
	RequestedRef string
	TokenEnv     string
}

// SnapshotEntry is one bounded repository tree file metadata record.
type SnapshotEntry struct {
	Path   string
	Kind   EntryKind
	Size   int64
	BlobID string
}

// ResolvedSnapshot is an immutable commit and complete bounded file metadata set.
type ResolvedSnapshot struct {
	Commit      string
	TreeID      string
	ResolvedRef string
	Entries     []SnapshotEntry
}

// BlobRequest names one immutable blob from a resolved snapshot.
type BlobRequest struct {
	Repository skilldomain.Repository
	Commit     string
	TreeID     string
	Path       string
	BlobID     string
	Size       int64
}

// Acquisition resolves immutable GitHub snapshots and streams bounded raw blobs.
type Acquisition interface {
	Resolve(ctx context.Context, request ResolveRequest) (ResolvedSnapshot, error)
	FetchBlob(ctx context.Context, request BlobRequest, writer io.Writer) error
}

// AcquisitionFactory creates one invocation-owned acquisition session.
type AcquisitionFactory interface {
	NewSession() Acquisition
}
