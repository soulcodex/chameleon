// Package check owns the shared offline read-only check and doctor use case.
package check

import (
	"context"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

// RootSelection carries explicit harness root selection intent.
type RootSelection struct {
	Explicit bool
	Path     string
}

// Request is one offline check invocation.
type Request struct {
	Root RootSelection
}

// ResourceKind classifies one read resource in the current resource set.
type ResourceKind string

const (
	// ResourceRule is a declared rule Markdown source.
	ResourceRule ResourceKind = "rule"
	// ResourceAgent is a declared agent Markdown source.
	ResourceAgent ResourceKind = "agent"
	// ResourceSkillMarkdown is a declared local skill Markdown resource.
	ResourceSkillMarkdown ResourceKind = "skill_markdown"
	// ResourceRootMarkdown is a present harness AGENTS.md or ROUTER.md.
	ResourceRootMarkdown ResourceKind = "root_markdown"
	// ResourceAdapterSettings is a resolved readable adapter settings input.
	ResourceAdapterSettings ResourceKind = "adapter_settings"
)

// Document holds preserved frontmatter bytes, body bytes and parsed metadata.
type Document struct {
	HasFrontmatter bool
	RawFrontmatter []byte
	Body           []byte
	Metadata       guidance.Metadata
	ParseOK        bool
}

// Resource is one read-only source file available to the selected resource set.
type Resource struct {
	Kind      ResourceKind
	Path      string
	Raw       []byte
	Document  *Document
	AdapterID string
}

// Snapshot is the complete parsed read-only input to the check engine.
type Snapshot struct {
	Manifest           harness.Manifest
	ManifestValid      bool
	Resources          []Resource
	Findings           []diagnostic.Diagnostic
	MCPDirectoryStates map[harness.PortableID]mcpdomain.DirectoryState
}

// Report is the stable aggregated result of one check run.
type Report struct {
	Errors   []diagnostic.Diagnostic
	Warnings []diagnostic.Diagnostic
}

// HasErrors reports whether validation findings require exit code 1.
func (r Report) HasErrors() bool {
	return len(r.Errors) > 0
}

// Source is the narrow read-only snapshot port consumed by the check use case.
type Source interface {
	Load(ctx context.Context, request Request) (Snapshot, error)
}

// UseCase runs the single offline check engine shared by check and doctor.
type UseCase struct {
	source   Source
	presence mcpdomain.EnvPresence
}

// New constructs a check use case from injected read-only source and presence ports.
func New(source Source, presence mcpdomain.EnvPresence) UseCase {
	return UseCase{source: source, presence: presence}
}

// Run loads one read-only snapshot, applies domain checks and builds a report.
func (u UseCase) Run(ctx context.Context, request Request) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	snapshot, err := u.source.Load(ctx, request)
	if err != nil {
		return Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	findings := append([]diagnostic.Diagnostic(nil), snapshot.Findings...)
	if snapshot.ManifestValid {
		findings = append(findings, domainFindings(snapshot, u.presence)...)
	}
	return buildReport(findings), nil
}
