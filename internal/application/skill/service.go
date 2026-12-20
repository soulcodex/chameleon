package skill

import (
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Service owns skill scope, profile, declaration, acquisition and lock use cases.
type Service struct {
	store        Store
	installStore InstallStore
	editor       ManifestEditor
	codec        LockCodec
	acquisition  AcquisitionFactory
}

// NewService constructs skill use cases from narrow consumed ports.
func NewService(store Store, installStore InstallStore, editor ManifestEditor, codec LockCodec, acquisition AcquisitionFactory) *Service {
	return &Service{
		store:        store,
		installStore: installStore,
		editor:       editor,
		codec:        codec,
		acquisition:  acquisition,
	}
}

func conflict(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}

func conflictReport(dryRun bool, conflicts []diagnostic.Diagnostic) change.Report {
	return change.Report{DryRun: dryRun, Conflicts: change.SortConflicts(conflicts)}
}

func manifestReadable(manifest change.Snapshot) bool {
	return manifest.Exists && manifest.Regular
}

// manifestAvailabilityFindings applies manifest validity and regularity policy without mutating input findings.
func manifestAvailabilityFindings(
	manifestValid bool,
	manifest change.Snapshot,
	findings []diagnostic.Diagnostic,
) []diagnostic.Diagnostic {
	resolved := append([]diagnostic.Diagnostic(nil), findings...)
	if !manifestValid && !diagnostic.HasErrors(resolved) {
		resolved = append(resolved, conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if manifestValid && !manifestReadable(manifest) {
		resolved = append(resolved, conflict(
			codeManifestNotRegular, manifestName, messageManifestRegular, fixManifestRegular,
		))
	}
	return resolved
}

func intentConflicts(snapshot IntentSnapshot) []diagnostic.Diagnostic {
	return diagnostic.Errors(manifestAvailabilityFindings(
		snapshot.ManifestValid, snapshot.ManifestSnapshot, snapshot.Findings,
	))
}

func skillConflicts(snapshot Snapshot) []diagnostic.Diagnostic {
	conflicts := diagnostic.Errors(manifestAvailabilityFindings(
		snapshot.ManifestValid, snapshot.ManifestSnapshot, snapshot.ManifestFindings,
	))
	conflicts = append(conflicts, diagnostic.Errors(snapshot.ScanFindings)...)
	conflicts = append(conflicts, diagnostic.Errors(snapshot.LockFindings)...)
	return conflicts
}

func parseProfileScopes(raw string) ([]harness.PortableID, error) {
	if raw == "" {
		return nil, ErrProfileScopes
	}
	parts := strings.Split(raw, ",")
	scopes := make([]harness.PortableID, 0, len(parts))
	for _, part := range parts {
		id, err := harness.ParsePortableID(part)
		if err != nil {
			return nil, ErrProfileScopes
		}
		scopes = append(scopes, id)
	}
	return scopes, nil
}

func duplicateScope(scopes []harness.PortableID) bool {
	seen := make(map[harness.PortableID]bool, len(scopes))
	for _, scope := range scopes {
		if seen[scope] {
			return true
		}
		seen[scope] = true
	}
	return false
}
