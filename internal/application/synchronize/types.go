// Package synchronize owns validated offline native-view staging.
package synchronize

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Request is one offline native-view synchronization invocation.
type Request struct {
	Selection      source.RootSelection
	Adapter        string
	Profile        string
	OmitRouterFile bool
	DryRun         bool
}

// LoadRequest selects the confined harness root for one complete sync input.
type LoadRequest struct {
	Selection source.RootSelection
}

// Snapshot is the complete read-only preimage for one sync plan.
type Snapshot struct {
	Root                  string
	ManifestSnapshot      change.Snapshot
	Manifest              harness.Manifest
	ManifestValid         bool
	ManifestFindings      []diagnostic.Diagnostic
	AgentsSnapshot        change.Snapshot
	RouterSnapshot        change.Snapshot
	LockSnapshot          change.Snapshot
	Resources             []check.Resource
	ResourceFindings      []diagnostic.Diagnostic
	Lock                  skilldomain.LockState
	SkillScans            []skilldomain.EntryScan
	SkillCategoryFindings []diagnostic.Diagnostic
	MCPDirectoryStates    map[harness.PortableID]mcpdomain.DirectoryState
	Stage                 StageSnapshot
}

// StageSnapshot is the confined preimage of the owned sync output root.
type StageSnapshot struct {
	Path               harness.ResourcePath
	ReceiptPath        harness.ResourcePath
	Tree               change.TreeSnapshot
	Receipt            change.Snapshot
	MissingDirectories []string
	Findings           []diagnostic.Diagnostic
}

// AgentSource is one active declared agent rendered to a native Markdown file.
type AgentSource struct {
	ID          harness.PortableID
	OriginPath  harness.ResourcePath
	Description string
	Body        []byte
}

// RuleSource is one active declared rule rendered under the copied harness root.
type RuleSource struct {
	Path harness.ResourcePath
	Raw  []byte
}

// SkillFile is one complete selected skill payload resource.
type SkillFile struct {
	Path       string
	OriginPath harness.ResourcePath
	Content    []byte
	Executable bool
}

// SkillView is one selected enabled skill and its complete ordered payload.
type SkillView struct {
	ID    harness.PortableID
	Files []SkillFile
}

// RenderInput is the complete portable state supplied to one adapter renderer.
type RenderInput struct {
	OutputRoot     string
	HarnessRoot    string
	Manifest       harness.Manifest
	DeclaredAgents []harness.PortableID
	Agents         []AgentSource
	Rules          []RuleSource
	Skills         []SkillView
	SettingsPath   harness.ResourcePath
	Settings       []byte
	HasSettings    bool
	AgentsDocument []byte
	RouterDocument []byte
	RouterMode     harness.RouterMode
	MCP            harness.MCPRegistry
}

// RenderedFile is one adapter output file relative to the rendered output root.
type RenderedFile struct {
	Path       string
	Data       []byte
	Executable bool
}

// RenderResult carries complete rendered files and diagnostics before writes.
type RenderResult struct {
	Files    []RenderedFile
	Findings []diagnostic.Diagnostic
}

// Prepared is the shared portable planning result consumed by staging and explicit apply.
type Prepared struct {
	ManifestAction  *change.Action
	RoutingActions  []change.Action
	SelectedProfile string
	RenderInput     RenderInput
}

// Store is the confined sync input and ordered commit port.
type Store interface {
	LoadSync(ctx context.Context, request LoadRequest) (Snapshot, error)
	Commit(ctx context.Context, root string, plan change.Plan) (change.Outcome, error)
}

// ManifestEditor applies the owned router mode change without rewriting no-op bytes.
type ManifestEditor interface {
	SetRouterMode(data []byte, mode harness.RouterMode) (source.MembershipResult, error)
}

// Renderer renders one complete native view from portable sync inputs.
type Renderer interface {
	Render(input RenderInput) (RenderResult, error)
}
