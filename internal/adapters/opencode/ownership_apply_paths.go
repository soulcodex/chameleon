package opencode

import (
	"context"
	"github.com/soulcodex/chameleon/internal/application/source"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// validateApplyPaths preflights desired managed paths, receipt-owned paths and managed-tree collisions before apply.
func validateApplyPaths(
	ctx context.Context,
	reader source.RootReader,
	receipt *ownershipReceipt,
	desiredFiles []string,
	desiredDirs []string,
) ([]diagnostic.Diagnostic, error) {
	ownedFiles := make(map[string]bool)
	ownedDirs := make(map[string]bool)
	if receipt != nil {
		for _, file := range receipt.Files {
			ownedFiles[file.Path] = true
		}
		for _, directory := range receipt.Directories {
			ownedDirs[directory.Path] = true
		}
	}
	findings, err := validateCandidatePaths(reader, desiredFiles, desiredDirs, ownedFiles, ownedDirs)
	if err != nil {
		return nil, err
	}
	allowedFiles := make(map[string]bool, len(desiredFiles)+len(ownedFiles))
	for _, file := range desiredFiles {
		allowedFiles[file] = true
	}
	for file := range ownedFiles {
		allowedFiles[file] = true
	}
	allowedDirs := make(map[string]bool, len(desiredDirs)+len(ownedDirs))
	for _, directory := range desiredDirs {
		allowedDirs[directory] = true
	}
	for directory := range ownedDirs {
		allowedDirs[directory] = true
	}
	roots := managedRoots(allowedFiles, allowedDirs)
	treeFindings, err := validateManagedTree(ctx, reader, roots, allowedFiles, allowedDirs)
	if err != nil {
		return nil, err
	}
	findings = append(findings, treeFindings...)
	return findings, nil
}
