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

func intentConflicts(snapshot IntentSnapshot) []diagnostic.Diagnostic {
	conflicts := diagnostic.Errors(snapshot.Findings)
	if !snapshot.ManifestValid && len(conflicts) == 0 {
		conflicts = append(conflicts, conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if snapshot.ManifestValid && (!snapshot.ManifestSnapshot.Exists || !snapshot.ManifestSnapshot.Regular) {
		conflicts = append(conflicts, conflict(
			codeManifestNotRegular, manifestName, messageManifestRegular, fixManifestRegular,
		))
	}
	return conflicts
}

func skillConflicts(snapshot Snapshot) []diagnostic.Diagnostic {
	conflicts := diagnostic.Errors(snapshot.ManifestFindings)
	if !snapshot.ManifestValid && len(conflicts) == 0 {
		conflicts = append(conflicts, conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if snapshot.ManifestValid && (!snapshot.ManifestSnapshot.Exists || !snapshot.ManifestSnapshot.Regular) {
		conflicts = append(conflicts, conflict(
			codeManifestNotRegular, manifestName, messageManifestRegular, fixManifestRegular,
		))
	}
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
