package skill

import (
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// CheckUpdatesRequest is one explicit remote metadata inspection invocation.
type CheckUpdatesRequest struct {
	Selection source.RootSelection
	Key       string
	Scope     string
	All       bool
}

// UpdateRequest is one explicit tracked-branch update invocation.
type UpdateRequest struct {
	Selection source.RootSelection
	Key       string
	Scope     string
	All       bool
	DryRun    bool
}

// ImportRequest copies one explicitly opened external directory into a declared scope.
type ImportRequest struct {
	Selection   source.RootSelection
	Path        string
	Scope       string
	ID          string
	Destination string
	DryRun      bool
}

// RemoveRequest unregisters one selected skill declaration and its derived records.
type RemoveRequest struct {
	Selection source.RootSelection
	Key       string
	DryRun    bool
}

// RecoverRequest verifies one declared remote installation against an explicit candidate.
type RecoverRequest struct {
	Selection source.RootSelection
	Key       string
	Source    string
	Ref       string
	DryRun    bool
}

// ImportInspectRequest binds one explicit external source directory to bounded payload validation.
type ImportInspectRequest struct {
	Path        string
	HarnessBase string
	Policy      harness.MarkdownPolicy
	MaxBytes    int64
	MaxFiles    int
	MaxDepth    int
}

// ImportInspection carries the validated source payload and bounded off-source findings.
type ImportInspection struct {
	Files           []skilldomain.PayloadFile
	Digest          string
	DigestAvailable bool
	Findings        []diagnostic.Diagnostic
	LimitExceeded   bool
}

// Update item status values reported by check-updates and update.
const (
	UpdateStatusLocal     = "local"
	UpdateStatusPinned    = "pinned"
	UpdateStatusCurrent   = "current"
	UpdateStatusAvailable = "available"
	UpdateStatusBlocked   = "blocked"
)

// UpdateItem reports one selected declaration's source and revision status.
type UpdateItem struct {
	Scope     string
	ID        string
	Source    string
	Current   string
	Candidate string
	Status    string
}

// UpdateReport combines per-entry update statuses with mutation or conflict results.
type UpdateReport struct {
	DryRun    bool
	Items     []UpdateItem
	Conflicts []diagnostic.Diagnostic
	Proposed  []change.Summary
	Committed []change.Summary
	Failed    []change.Summary
	Remaining []change.Summary
}

// Renderable reports whether an update report carries user-visible outcome state.
func (r UpdateReport) Renderable() bool {
	return r.DryRun || len(r.Items) > 0 || len(r.Conflicts) > 0 ||
		len(r.Proposed) > 0 || len(r.Committed) > 0 || len(r.Failed) > 0 || len(r.Remaining) > 0
}
