// Package mcp owns portable MCP declaration management use cases.
package mcp

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// Report is the shared content-free mutation report type.
type Report = initialize.Report

// AddRequest is one mcp add invocation mapped from CLI input.
type AddRequest struct {
	Selection source.RootSelection
	ID        string
	File      string
	DryRun    bool
}

// DeleteRequest is one mcp delete invocation mapped from CLI input.
type DeleteRequest struct {
	Selection source.RootSelection
	ID        string
	DryRun    bool
}

// SetEnabledRequest is one mcp enable or disable invocation mapped from CLI input.
type SetEnabledRequest struct {
	Selection source.RootSelection
	ID        string
	Enabled   bool
	DryRun    bool
}

// ListRequest is one read-only mcp list invocation mapped from CLI input.
type ListRequest struct {
	Selection source.RootSelection
	ID        string
}

// Snapshot is the read-only confined manifest snapshot for MCP management.
type Snapshot struct {
	Root             string
	Manifest         harness.Manifest
	ManifestValid    bool
	ManifestSnapshot change.Snapshot
	Findings         []diagnostic.Diagnostic
	CwdStates        map[harness.PortableID]mcpdomain.DirectoryState
}

// LoadRequest carries selected harness root intent into one confined snapshot.
type LoadRequest struct {
	Selection source.RootSelection
}

// Reader is the read-only MCP snapshot capability consumed by list.
type Reader interface {
	LoadMCP(ctx context.Context, request LoadRequest) (Snapshot, error)
}

// ImportFile is one confined harness-relative import file read result.
type ImportFile struct {
	Path     harness.RelativePath
	Data     []byte
	Findings []diagnostic.Diagnostic
}

// Store is the narrow confined MCP snapshot, import, cwd probe and commit port.
type Store interface {
	LoadMCP(ctx context.Context, request LoadRequest) (Snapshot, error)
	ReadImport(ctx context.Context, selection source.RootSelection, path harness.RelativePath) (ImportFile, error)
	DirectoryState(ctx context.Context, selection source.RootSelection, path harness.RelativePath) (mcpdomain.DirectoryState, error)
	Commit(ctx context.Context, root string, plan change.Plan) (change.Outcome, error)
}

// ManifestEdit is one raw MCP manifest edit with postvalidated typed output.
type ManifestEdit struct {
	Data     []byte
	Changed  bool
	Manifest harness.Manifest
	Findings []diagnostic.Diagnostic
}

// ManifestEditor edits root mcp.servers declarations through raw YAML nodes.
type ManifestEditor interface {
	AddServer(data, imported []byte, importPath string, server harness.MCPServer) (ManifestEdit, error)
	RemoveServer(data []byte, id harness.PortableID) (ManifestEdit, error)
	SetServerEnabled(data []byte, id harness.PortableID, enabled bool) (ManifestEdit, error)
}

// DeclarationParser parses one standalone MCP server declaration through the shared schema.
type DeclarationParser interface {
	ParseServer(data []byte, path string) (harness.MCPServer, []diagnostic.Diagnostic, error)
}

// ListReport carries safe ordered summaries or read-only preflight conflicts.
type ListReport struct {
	Summaries []mcpdomain.Summary
	Conflicts []diagnostic.Diagnostic
}
