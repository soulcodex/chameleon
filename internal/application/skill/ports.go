// Package skill owns generic scope, profile, local declaration and lock use cases.
package skill

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// ScopeAddRequest is one scope add invocation mapped from CLI input.
type ScopeAddRequest struct {
	Selection source.RootSelection
	ID        string
	Path      string
	DryRun    bool
}

// ScopeDeleteRequest is one scope delete invocation mapped from CLI input.
type ScopeDeleteRequest struct {
	Selection source.RootSelection
	ID        string
	DryRun    bool
}

// ScopeListRequest is one read-only scope list invocation.
type ScopeListRequest struct {
	Selection source.RootSelection
}

// ProfileAddRequest is one skill-profile add invocation mapped from CLI input.
type ProfileAddRequest struct {
	Selection source.RootSelection
	ID        string
	Scopes    string
	DryRun    bool
}

// ProfileDeleteRequest is one skill-profile delete invocation mapped from CLI input.
type ProfileDeleteRequest struct {
	Selection source.RootSelection
	ID        string
	DryRun    bool
}

// ProfileListRequest is one read-only skill-profile list invocation.
type ProfileListRequest struct {
	Selection source.RootSelection
}

// DeclareRequest is one skill declare invocation mapped from CLI input.
type DeclareRequest struct {
	Selection   source.RootSelection
	ID          string
	Scope       string
	Path        string
	Destination string
	DryRun      bool
}

// LockRequest is one skill lock invocation mapped from CLI input.
type LockRequest struct {
	Selection source.RootSelection
	DryRun    bool
}

// ManifestLoadRequest carries selected root intent for manifest-only operations.
type ManifestLoadRequest struct {
	Selection source.RootSelection
}

// IntentSnapshot is the read-only manifest snapshot for scope and profile operations.
type IntentSnapshot struct {
	Root             string
	Manifest         harness.Manifest
	ManifestValid    bool
	ManifestSnapshot change.Snapshot
	Findings         []diagnostic.Diagnostic
}

// LoadRequest carries selected root intent into one confined skill snapshot.
type LoadRequest struct {
	Selection source.RootSelection
}

// Snapshot holds read-only manifest, lock and payload scan state for declaration or lock refresh.
type Snapshot struct {
	Root             string
	Manifest         harness.Manifest
	ManifestValid    bool
	ManifestSnapshot change.Snapshot
	ManifestFindings []diagnostic.Diagnostic
	LockSnapshot     change.Snapshot
	Lock             skilldomain.LockState
	LockFindings     []diagnostic.Diagnostic
	Scans            []skilldomain.EntryScan
	ScanFindings     []diagnostic.Diagnostic
}

// EntryScanRequest selects one explicit local declaration payload scan.
type EntryScanRequest struct {
	Selection source.RootSelection
	Manifest  harness.Manifest
	Entry     harness.SkillEntry
}

// EntryScanResult pairs one payload scan with scope and category findings.
type EntryScanResult struct {
	Scan     skilldomain.EntryScan
	Findings []diagnostic.Diagnostic
}

// Store is the narrow confined skill snapshot, payload scan and commit port.
type Store interface {
	LoadSkillManifest(ctx context.Context, request ManifestLoadRequest) (IntentSnapshot, error)
	LoadSkills(ctx context.Context, request LoadRequest) (Snapshot, error)
	ScanEntry(ctx context.Context, request EntryScanRequest) (EntryScanResult, error)
	Commit(ctx context.Context, root string, plan change.Plan) (change.Outcome, error)
}

// ManifestEdit is one raw skill manifest edit with postvalidated typed output.
type ManifestEdit struct {
	Data     []byte
	Changed  bool
	Manifest harness.Manifest
	Findings []diagnostic.Diagnostic
}

// ManifestEditor edits scope, profile and declaration intent through raw YAML nodes.
type ManifestEditor interface {
	AddScope(data []byte, id harness.PortableID, path harness.RelativePath) (ManifestEdit, error)
	DeleteScope(data []byte, id harness.PortableID) (ManifestEdit, error)
	AddProfile(data []byte, id harness.PortableID, scopes []harness.PortableID) (ManifestEdit, error)
	DeleteProfile(data []byte, id harness.PortableID) (ManifestEdit, error)
	AddEntry(data []byte, entry harness.SkillEntry) (ManifestEdit, error)
	DeleteEntry(data []byte, scope harness.PortableID, id harness.PortableID) (ManifestEdit, error)
	SetEntryEnabled(data []byte, scope harness.PortableID, id harness.PortableID, enabled bool) (ManifestEdit, error)
	MoveEntry(data []byte, scope harness.PortableID, id harness.PortableID, entry harness.SkillEntry) (ManifestEdit, error)
}

// LockCodec renders validated canonical version1 lock bytes.
type LockCodec interface {
	Encode(lock skilldomain.Lock) ([]byte, error)
}

// ScopeListReport carries safe ordered scope summaries or read-only conflicts.
type ScopeListReport struct {
	Scopes    []skilldomain.ScopeSummary
	Conflicts []diagnostic.Diagnostic
}

// ProfileListReport carries safe ordered profile summaries or read-only conflicts.
type ProfileListReport struct {
	Profiles  []skilldomain.ProfileSummary
	Conflicts []diagnostic.Diagnostic
}

// ListRequest is one read-only skill list invocation mapped from CLI input.
type ListRequest struct {
	Selection source.RootSelection
	Scope     string
}

// InspectRequest is one read-only skill inspection invocation mapped from CLI input.
type InspectRequest struct {
	Selection source.RootSelection
	Key       string
}

// SetEnabledRequest is one skill enabled-state mutation invocation mapped from CLI input.
type SetEnabledRequest struct {
	Selection source.RootSelection
	Key       string
	Enabled   bool
	DryRun    bool
}

// MoveRequest is one explicit managed skill relocation invocation mapped from CLI input.
type MoveRequest struct {
	Selection   source.RootSelection
	Key         string
	Scope       string
	Path        string
	Destination string
	DryRun      bool
}

// SyncRequest is one offline selected-profile staging invocation mapped from CLI input.
type SyncRequest struct {
	Selection source.RootSelection
	Profile   string
	DryRun    bool
}

// EntrySourceSummary is the safe declared source view without credential references.
type EntrySourceSummary struct {
	Kind       harness.SkillSourceKind
	Path       harness.RelativePath
	Repository string
	SkillPath  harness.RepositoryPath
	Ref        string
}

// EntrySummary is one declared skill's safe current offline summary.
type EntrySummary struct {
	Scope        harness.PortableID
	ID           harness.PortableID
	Enabled      bool
	Source       EntrySourceSummary
	Destination  harness.RelativePath
	Path         harness.ResourcePath
	Condition    skilldomain.EntryCondition
	Drift        bool
	LockPresent  bool
	LockValid    bool
	HasLockEntry bool
	LockEntry    skilldomain.LockEntry
	Resources    []skilldomain.PayloadResource
}

// ListReport carries safe ordered skill summaries and current findings.
type ListReport struct {
	Entries  []EntrySummary
	Findings []diagnostic.Diagnostic
}

// InspectReport carries one selected skill's detail and current findings.
type InspectReport struct {
	Found    bool
	Entry    EntrySummary
	Findings []diagnostic.Diagnostic
}
