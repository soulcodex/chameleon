// Package rule owns rule source management and derived membership/routing planning.
package rule

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// SourceFormatMarkdown is the only accepted rule source format for add.
const SourceFormatMarkdown = "markdown"

// SourceStatus classifies one declared rule source snapshot.
type SourceStatus string

const (
	// SourcePresent means the source bytes were read through the confined category root.
	SourcePresent SourceStatus = "present"
	// SourceMissing means the declared source path is absent under the configured container.
	SourceMissing SourceStatus = "missing"
	// SourceEscape means the source path escapes the confined category root.
	SourceEscape SourceStatus = "escape"
	// SourceNotRegular means the source target is not a regular file or contained regular link.
	SourceNotRegular SourceStatus = "not_regular"
)

// Report is the shared content-free mutation report type.
type Report = initialize.Report

// AddRequest is one rules add invocation mapped from CLI input.
type AddRequest struct {
	Selection check.RootSelection
	Name      string
	Path      string
	Format    string
	DryRun    bool
}

// DeleteRequest is one rules delete invocation mapped from CLI input.
type DeleteRequest struct {
	Selection check.RootSelection
	Name      string
	Path      string
	DryRun    bool
}

// SyncRequest is one rules sync invocation mapped from CLI input.
type SyncRequest struct {
	Selection check.RootSelection
	Path      string
	DryRun    bool
}

// LoadRequest carries validated target or scan intent into the confined rule snapshot.
type LoadRequest struct {
	Selection     check.RootSelection
	InspectTarget bool
	Target        harness.RelativePath
	Scan          bool
	ScanPrefix    harness.RelativePath
}

// EntrySnapshot is one declared rule membership and its read-only source state.
type EntrySnapshot struct {
	Path     harness.RelativePath
	Status   SourceStatus
	Snapshot change.Snapshot
	Document check.Document
	Raw      []byte
	Findings []diagnostic.Diagnostic
}

// TargetSnapshot is the confined preflight state for one add or delete target.
type TargetSnapshot struct {
	Exists             bool
	Regular            bool
	Snapshot           change.Snapshot
	MissingDirectories []string
	Findings           []diagnostic.Diagnostic
}

// ScannedSource is one Markdown source discovered in the selected container subtree.
type ScannedSource struct {
	Path     harness.RelativePath
	Document check.Document
	Raw      []byte
	Findings []diagnostic.Diagnostic
}

// ScanSnapshot is the selected subtree discovery result for sync.
type ScanSnapshot struct {
	Sources  []ScannedSource
	Findings []diagnostic.Diagnostic
}

// Snapshot holds all read-only state needed to preflight one rule mutation.
type Snapshot struct {
	Root             string
	Manifest         harness.Manifest
	ManifestValid    bool
	ManifestSnapshot change.Snapshot
	Findings         []diagnostic.Diagnostic
	Entries          []EntrySnapshot
	Target           TargetSnapshot
	Scan             ScanSnapshot
	Agents           change.Snapshot
	Router           change.Snapshot
}

// MembershipEdit is the requested raw manifest rule-membership change.
type MembershipEdit struct {
	Add    []harness.RelativePath
	Remove []harness.RelativePath
}

// MembershipResult carries validated manifest bytes or preflight findings.
type MembershipResult struct {
	Data     []byte
	Changed  bool
	Findings []diagnostic.Diagnostic
}

// Store is the narrow confined rule snapshot and commit port.
type Store interface {
	LoadRules(ctx context.Context, request LoadRequest) (Snapshot, error)
	Commit(ctx context.Context, root string, plan change.Plan) (change.Outcome, error)
}

// MembershipEditor edits only locations.rules.entries through pinned YAML nodes and validates the result.
type MembershipEditor interface {
	EditRulesMembership(data []byte, edit MembershipEdit) (MembershipResult, error)
}

// Markdown parses source metadata and renders the minimal Guidance draft source.
type Markdown interface {
	Parse(data []byte, path string) (check.Document, []diagnostic.Diagnostic)
	GuidanceDraft() []byte
}
