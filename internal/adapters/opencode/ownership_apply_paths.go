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
	allowedLinks map[string]string,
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
	treeFindings, err := validateManagedTree(ctx, reader, roots, allowedFiles, allowedDirs, allowedLinks)
	if err != nil {
		return nil, err
	}
	findings = append(findings, treeFindings...)
	agentFindings, err := validateManagedAgentLinks(ctx, reader, allowedLinks)
	if err != nil {
		return nil, err
	}
	findings = append(findings, agentFindings...)
	return dedupeFindings(findings), nil
}

func validateCandidatePaths(
	reader source.RootReader,
	files, directories []string,
	ownedFiles, ownedDirs map[string]bool,
) ([]diagnostic.Diagnostic, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	candidates := make([]string, 0, len(files)+len(directories))
	candidates = append(candidates, files...)
	candidates = append(candidates, directories...)
	for _, path := range candidates {
		typeFindings, err := checkPathTypes(reader, path)
		if err != nil {
			return nil, err
		}
		findings = append(findings, typeFindings...)
	}
	caseFindings, err := checkCaseCollisions(reader, candidates)
	if err != nil {
		return nil, err
	}
	findings = append(findings, caseFindings...)
	for _, directory := range directories {
		if ownedDirs[directory] {
			continue
		}
		info, err := reader.Lstat(directory)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(directory))
				continue
			}
			return nil, err
		}
		if !info.Exists {
			continue
		}
		if info.IsSymlink || !info.IsDir {
			findings = append(findings, pathConflictFinding(directory))
			continue
		}
		findings = append(findings, collisionFinding(directory))
	}
	for _, file := range files {
		if ownedFiles[file] {
			continue
		}
		info, err := reader.Lstat(file)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(file))
				continue
			}
			return nil, err
		}
		if !info.Exists {
			continue
		}
		if info.IsSymlink || !info.IsRegular {
			findings = append(findings, pathConflictFinding(file))
			continue
		}
		findings = append(findings, collisionFinding(file))
	}
	return findings, nil
}
