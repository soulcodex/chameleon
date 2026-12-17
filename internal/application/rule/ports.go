// Package rule owns rule source management and derived membership/routing planning.
package rule

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// SourceFormatMarkdown is the only accepted rule source format for add.
const SourceFormatMarkdown = "markdown"

// Report is the shared content-free mutation report type.
type Report = initialize.Report

// AddRequest is one rules add invocation mapped from CLI input.
type AddRequest struct {
	Selection source.RootSelection
	Name      string
	Path      string
	Format    string
	DryRun    bool
}

// DeleteRequest is one rules delete invocation mapped from CLI input.
type DeleteRequest struct {
	Selection source.RootSelection
	Name      string
	Path      string
	DryRun    bool
}

// SyncRequest is one rules sync invocation mapped from CLI input.
type SyncRequest struct {
	Selection source.RootSelection
	Path      string
	DryRun    bool
}

// LoadRequest carries validated target or scan intent into the confined rule snapshot.
type LoadRequest struct {
	Selection     source.RootSelection
	InspectTarget bool
	Target        harness.RelativePath
	Scan          bool
	ScanPrefix    harness.RelativePath
}

// Snapshot holds rule source preflight state plus rule-specific routing targets.
type Snapshot struct {
	source.Snapshot
	Agents change.Snapshot
	Router change.Snapshot
}

// Store is the narrow confined rule snapshot and commit port.
type Store interface {
	LoadRules(ctx context.Context, request LoadRequest) (Snapshot, error)
	Commit(ctx context.Context, root string, plan change.Plan) (change.Outcome, error)
}

// Markdown parses source metadata and renders the minimal Guidance draft source.
type Markdown interface {
	Parse(data []byte, path string) (guidance.Document, []diagnostic.Diagnostic)
	GuidanceDraft() []byte
}
