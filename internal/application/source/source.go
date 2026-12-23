// Package source owns shared confined source snapshots, reconciliation and manifest membership contracts.
package source

import (
	"context"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// RootSelection carries explicit harness root selection intent.
type RootSelection struct {
	Explicit bool
	Path     string
}

// TargetSelection carries explicit selected target root intent for adapter-owned defaults.
type TargetSelection struct {
	Explicit bool
	Path     string
}

// Category identifies one manifest concept category.
type Category string

// Supported manifest concept categories.
const (
	CategoryRules  Category = "rules"
	CategoryAgents Category = "agents"
)

// Location resolves the configured location for a supported category.
func (c Category) Location(manifest harness.Manifest) (harness.CategoryLocation, bool) {
	switch c {
	case CategoryRules:
		return manifest.Locations.Rules, true
	case CategoryAgents:
		return manifest.Locations.Agents, true
	default:
		return harness.CategoryLocation{}, false
	}
}

// Status classifies one declared source snapshot.
type Status string

const (
	// StatusPresent means the source bytes were read through the confined category root.
	StatusPresent Status = "present"
	// StatusMissing means the declared source path is absent under the configured container.
	StatusMissing Status = "missing"
	// StatusEscape means the source path escapes the confined category root.
	StatusEscape Status = "escape"
	// StatusNotRegular means the source target is not a regular file or contained regular link.
	StatusNotRegular Status = "not_regular"
)

// LoadRequest carries validated target or scan intent into one confined category snapshot.
type LoadRequest struct {
	Selection     RootSelection
	Category      Category
	InspectTarget bool
	Target        harness.RelativePath
	Scan          bool
	ScanPrefix    harness.RelativePath
}

// EntrySnapshot is one declared category membership and its read-only source state.
type EntrySnapshot struct {
	Path     harness.RelativePath
	Status   Status
	Snapshot change.Snapshot
	Document guidance.Document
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

// ScannedSource is one Markdown source discovered in the confined category subtree.
type ScannedSource struct {
	Path     harness.RelativePath
	Document guidance.Document
	Raw      []byte
	Findings []diagnostic.Diagnostic
}

// ScanSnapshot is the confined category discovery result for reconciliation.
type ScanSnapshot struct {
	Sources  []ScannedSource
	Findings []diagnostic.Diagnostic
}

// Snapshot holds read-only state for one confined manifest category snapshot.
type Snapshot struct {
	Root             string
	Manifest         harness.Manifest
	ManifestValid    bool
	ManifestSnapshot change.Snapshot
	Findings         []diagnostic.Diagnostic
	Entries          []EntrySnapshot
	Target           TargetSnapshot
	Scan             ScanSnapshot
}

// Document is one parsed source candidate used for category validation.
type Document struct {
	Path     harness.RelativePath
	Raw      []byte
	Document guidance.Document
	Findings []diagnostic.Diagnostic
}

// SourceDocument returns the source document view of one declared entry.
func (e EntrySnapshot) SourceDocument() Document {
	return Document{
		Path:     e.Path,
		Raw:      e.Raw,
		Document: e.Document,
		Findings: e.Findings,
	}
}

// SourceDocument returns the source document view of one scanned source.
func (s ScannedSource) SourceDocument() Document {
	return Document{
		Path:     s.Path,
		Raw:      s.Raw,
		Document: s.Document,
		Findings: s.Findings,
	}
}

// HarnessPath resolves one container-relative path once against its category folder.
func HarnessPath(folder harness.Folder, rel harness.RelativePath) string {
	return string(harness.ResolveResource(folder, rel))
}

// MembershipEdit is the requested raw manifest path-membership change for one category.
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

// MembershipEditor edits one explicitly owned category membership through raw YAML nodes and validates the result.
type MembershipEditor interface {
	EditMembership(data []byte, category Category, edit MembershipEdit) (MembershipResult, error)
}

// Store is the narrow confined source snapshot and commit port.
type Store interface {
	LoadSources(ctx context.Context, request LoadRequest) (Snapshot, error)
	Commit(ctx context.Context, root string, plan change.Plan) (change.Outcome, error)
}
