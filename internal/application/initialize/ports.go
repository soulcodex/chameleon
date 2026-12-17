// Package initialize owns safe harness initialization and reusable lazy routing updates.
package initialize

import (
	"context"
	"errors"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

// ErrAmbiguousRoot rejects a positional path combined with explicit --root.
var ErrAmbiguousRoot = errors.New("positional path and --root cannot be used together")

// RootSelection carries explicit CLI root selection intent.
type RootSelection struct {
	Explicit   bool
	Path       string
	Positional string
}

// Request is one init invocation.
type Request struct {
	Selection      RootSelection
	OmitRouterFile bool
	DryRun         bool
}

// Snapshot holds read-only preflight state for init.
type Snapshot struct {
	Root           string
	RootExists     bool
	ManifestExists bool
	Agents         change.Snapshot
	Router         change.Snapshot
	Gitignore      change.Snapshot
	Lock           change.Snapshot
}

// Store is the narrow mutation preflight and commit port separate from check reads.
type Store interface {
	Inspect(ctx context.Context, selection RootSelection) (Snapshot, error)
	Commit(ctx context.Context, root string, plan change.Plan) (change.Outcome, error)
}

// Generator renders fresh validated manifest and lock scaffolds.
type Generator interface {
	FreshManifest(mode harness.RouterMode) ([]byte, error)
	FreshLock() ([]byte, error)
}

// AgentsSection describes the owned AGENTS routing section.
type AgentsSection struct {
	Present       bool
	Malformed     bool
	Mode          harness.RouterMode
	Digest        string
	InlinePayload []byte
}

// Renderer owns lazy-router table and owned AGENTS section formatting.
type Renderer interface {
	ParseAgentsSection(data []byte) AgentsSection
	LineEnding(existing []byte) string
	RenderRouterFile(plan routing.Plan, eol string) []byte
	RenderAgents(existing []byte, missing bool, mode harness.RouterMode, plan routing.Plan, eol string) []byte
}
