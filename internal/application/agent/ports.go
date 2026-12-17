// Package agent owns canonical agent source management and path membership reconciliation.
package agent

import (
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Report is the shared content-free mutation report type.
type Report = initialize.Report

// AddRequest is one agent add invocation mapped from CLI input.
type AddRequest struct {
	Selection source.RootSelection
	ID        string
	DryRun    bool
}

// DeleteRequest is one agent delete invocation mapped from CLI input.
type DeleteRequest struct {
	Selection source.RootSelection
	ID        string
	DryRun    bool
}

// SyncRequest is one agent sync invocation mapped from CLI input.
type SyncRequest struct {
	Selection source.RootSelection
	DryRun    bool
}

// Markdown parses source metadata and renders the minimal Agent draft source.
type Markdown interface {
	Parse(data []byte, path string) (guidance.Document, []diagnostic.Diagnostic)
	AgentDraft(id harness.PortableID) []byte
}
