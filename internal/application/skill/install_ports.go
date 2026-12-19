package skill

import (
	"context"
	"io"
	"io/fs"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// CandidateChooser resolves ambiguous interactive selection from exact discovered paths.
type CandidateChooser func(candidates []string) ([]string, error)

// InstallRequest is one explicit GitHub skill installation invocation.
type InstallRequest struct {
	Selection   source.RootSelection
	Source      string
	Scope       string
	Skills      []string
	All         bool
	Ref         string
	ID          string
	Destination string
	TokenEnv    string
	DryRun      bool
	Choose      CandidateChooser
}

// RestoreRequest is one immutable locked restore invocation.
type RestoreRequest struct {
	Selection source.RootSelection
	Key       string
	Scope     string
	DryRun    bool
}

// PayloadInspectFile binds one scratch blob to its selected payload-relative path.
type PayloadInspectFile struct {
	Path        string
	ScratchName string
	Size        int64
	Executable  bool
}

// PayloadInspectRequest validates one complete selected payload from operation scratch.
type PayloadInspectRequest struct {
	HarnessBase string
	Policy      harness.MarkdownPolicy
	Files       []PayloadInspectFile
}

// PayloadInspection is the validated selected payload digest and file records.
type PayloadInspection struct {
	Digest          string
	DigestAvailable bool
	Files           []skilldomain.PayloadFile
	Findings        []diagnostic.Diagnostic
}

// Scratch is one private operation-owned outside-root blob scratch area.
type Scratch interface {
	CreateWriter(limit int64) (string, io.WriteCloser, error)
	Inspect(ctx context.Context, request PayloadInspectRequest) (PayloadInspection, error)
	Cleanup() error
}

// ExistingEntryKind classifies one existing canonical target entry.
type ExistingEntryKind string

// Supported existing canonical target entry kinds.
const (
	ExistingDirectory ExistingEntryKind = "directory"
	ExistingRegular   ExistingEntryKind = "regular"
	ExistingSymlink   ExistingEntryKind = "symlink"
	ExistingOther     ExistingEntryKind = "other"
)

// ExistingEntry is one observed canonical target subtree entry.
type ExistingEntry struct {
	Path       string
	Kind       ExistingEntryKind
	Executable bool
	Mode       fs.FileMode
	Data       []byte
}

// TargetInspection is the confined state of one canonical selected target.
type TargetInspection struct {
	RealDirectory      bool
	MissingDirectories []string
	Entries            []ExistingEntry
	Tree               change.TreeSnapshot
	Findings           []diagnostic.Diagnostic
}

// OwnershipInspection is the confined derived receipt state under the configured state folder.
type OwnershipInspection struct {
	Path               string
	Snapshot           change.Snapshot
	Present            bool
	Valid              bool
	Receipt            skilldomain.Ownership
	Findings           []diagnostic.Diagnostic
	MissingDirectories []string
}

// InstallInspectRequest requests confined target and ownership inspection without writes.
type InstallInspectRequest struct {
	Selection source.RootSelection
	Manifest  harness.Manifest
	Targets   []harness.ResourcePath
}

// InstallInspectResult returns normalized root binding plus target and receipt state.
type InstallInspectResult struct {
	Root      string
	Targets   []TargetInspection
	Ownership OwnershipInspection
}

// StageInspectRequest binds one selected profile stage to its derived harness-relative paths.
type StageInspectRequest struct {
	Selection source.RootSelection
	Paths     skilldomain.ProfileStagePaths
}

// StageInspection is the confined stage tree and derived receipt state without writes.
type StageInspection struct {
	Root               string
	ProfileDirectory   bool
	MissingDirectories []string
	Findings           []diagnostic.Diagnostic
	Tree               change.TreeSnapshot
	Receipt            OwnershipInspection
}

// InstallStore owns operation scratch, canonical target inspection and ownership codec surfaces.
type InstallStore interface {
	CreateScratch(ctx context.Context, root string) (Scratch, error)
	InspectInstall(ctx context.Context, request InstallInspectRequest) (InstallInspectResult, error)
	InspectStage(ctx context.Context, request StageInspectRequest) (StageInspection, error)
	InspectImport(ctx context.Context, request ImportInspectRequest) (ImportInspection, error)
	EncodeOwnership(receipt skilldomain.Ownership) ([]byte, error)
}
