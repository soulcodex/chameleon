package opencode

import (
	"context"
	"errors"
	"github.com/soulcodex/chameleon/internal/application/source"
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// verifyOwned checks all receipt-owned files, directories, modes, digests and case identity read-only.
func verifyOwned(ctx context.Context, reader source.RootReader, receipt ownershipReceipt) ([]diagnostic.Diagnostic, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	for _, file := range receipt.Files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		info, err := reader.Lstat(file.Path)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(file.Path))
				continue
			}
			return nil, err
		}
		if !info.Exists {
			findings = append(findings, ownedMissingFinding(file.Path))
			continue
		}
		if info.IsSymlink || !info.IsRegular {
			findings = append(findings, pathConflictFinding(file.Path))
			continue
		}
		modified := info.Mode.Perm() != file.Mode
		data, err := reader.ReadFile(file.Path)
		if err != nil {
			if errors.Is(err, source.ErrNotFound) {
				findings = append(findings, ownedMissingFinding(file.Path))
				continue
			}
			if isEscape(err) || errors.Is(err, source.ErrNotRegular) {
				findings = append(findings, pathConflictFinding(file.Path))
				continue
			}
			return nil, err
		}
		if sha256Hex(data) != file.SHA256 {
			modified = true
		}
		if modified {
			findings = append(findings, ownedModifiedFinding(file.Path))
		}
	}
	for _, directory := range receipt.Directories {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		info, err := reader.Lstat(directory.Path)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(directory.Path))
				continue
			}
			return nil, err
		}
		if !info.Exists {
			findings = append(findings, ownedMissingFinding(directory.Path))
			continue
		}
		if info.IsSymlink || !info.IsDir {
			findings = append(findings, pathConflictFinding(directory.Path))
			continue
		}
		if info.Mode.Perm() != directory.Mode {
			findings = append(findings, ownedModifiedFinding(directory.Path))
		}
	}
	casePaths := make([]string, 0, len(receipt.Files)+len(receipt.Directories))
	for _, file := range receipt.Files {
		casePaths = append(casePaths, file.Path)
	}
	for _, directory := range receipt.Directories {
		casePaths = append(casePaths, directory.Path)
	}
	caseFindings, err := checkCaseCollisions(reader, casePaths)
	if err != nil {
		return nil, err
	}
	findings = append(findings, caseFindings...)
	return findings, nil
}

// validateManagedTree reports unknown entries inside fully managed guidance and skill payload trees.
func validateManagedTree(
	ctx context.Context,
	reader source.RootReader,
	roots []string,
	allowedFiles map[string]bool,
	allowedDirs map[string]bool,
) ([]diagnostic.Diagnostic, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	seenRoots := make(map[string]bool)
	for _, root := range roots {
		if root == "" || seenRoots[root] {
			continue
		}
		seenRoots[root] = true
		info, err := reader.Lstat(root)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(root))
				continue
			}
			return nil, err
		}
		if !info.Exists {
			continue
		}
		if info.IsSymlink || !info.IsDir {
			findings = append(findings, pathConflictFinding(root))
			continue
		}
		childFindings, err := validateManagedDir(ctx, reader, root, allowedFiles, allowedDirs)
		if err != nil {
			return nil, err
		}
		findings = append(findings, childFindings...)
	}
	return findings, nil
}

func validateManagedDir(
	ctx context.Context,
	reader source.RootReader,
	rel string,
	allowedFiles map[string]bool,
	allowedDirs map[string]bool,
) ([]diagnostic.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	names, err := reader.ReadDir(rel)
	if err != nil {
		if isEscape(err) {
			return []diagnostic.Diagnostic{pathConflictFinding(rel)}, nil
		}
		if errors.Is(err, source.ErrNotFound) || errors.Is(err, source.ErrNotDirectory) {
			return nil, nil
		}
		return nil, err
	}
	sort.Strings(names)
	findings := make([]diagnostic.Diagnostic, 0)
	for _, name := range names {
		child := joinOpenCodePath(rel, name)
		info, err := reader.Lstat(child)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(child))
				continue
			}
			return nil, err
		}
		if !info.Exists {
			continue
		}
		switch {
		case info.IsSymlink:
			findings = append(findings, pathConflictFinding(child))
		case info.IsDir:
			if !allowedDirs[child] {
				findings = append(findings, collisionFinding(child))
				continue
			}
			childFindings, err := validateManagedDir(ctx, reader, child, allowedFiles, allowedDirs)
			if err != nil {
				return nil, err
			}
			findings = append(findings, childFindings...)
		case info.IsRegular:
			if !allowedFiles[child] {
				findings = append(findings, collisionFinding(child))
			}
		default:
			findings = append(findings, pathConflictFinding(child))
		}
	}
	return findings, nil
}

// validateDesiredCollisions reports existing unmanaged output in intended managed paths before first apply.
func validateDesiredCollisions(reader source.RootReader, files, directories []string) ([]diagnostic.Diagnostic, error) {
	return validateCandidatePaths(reader, files, directories, nil, nil)
}

// validateCandidatePaths classifies candidate path type, case and unowned collisions while skipping receipt-owned paths.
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

// missingTargetFindings reports all receipt-owned output and configuration as missing when the target root is absent.
func missingTargetFindings(receipt ownershipReceipt) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0, len(receipt.Files)+len(receipt.Directories)+1)
	for _, file := range receipt.Files {
		findings = append(findings, ownedMissingFinding(file.Path))
	}
	for _, directory := range receipt.Directories {
		findings = append(findings, ownedMissingFinding(directory.Path))
	}
	findings = append(findings, ownedMissingFinding(receipt.ConfigFilename))
	return findings
}
