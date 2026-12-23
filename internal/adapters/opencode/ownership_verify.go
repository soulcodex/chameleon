package opencode

import (
	"context"
	"errors"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// verifyOwned checks all receipt-owned copy files, directories, modes, digests and case identity read-only.
func verifyOwned(ctx context.Context, reader source.RootReader, receipt ownershipReceipt) (map[string]change.Snapshot, []diagnostic.Diagnostic, error) {
	snapshots := make(map[string]change.Snapshot, len(receipt.Files))
	findings := make([]diagnostic.Diagnostic, 0)
	for _, file := range receipt.Files {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		conflict, err := parentPathConflict(reader, file.Path)
		if err != nil {
			return nil, nil, err
		}
		if conflict {
			findings = append(findings, pathConflictFinding(file.Path))
			continue
		}
		info, err := reader.Lstat(file.Path)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(file.Path))
				continue
			}
			return nil, nil, err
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
			return nil, nil, err
		}
		snapshots[file.Path] = change.Snapshot{
			Exists: true, Regular: true, Mode: info.Mode.Perm(), Data: data,
		}
		if sha256Hex(data) != file.SHA256 {
			modified = true
		}
		if modified {
			findings = append(findings, ownedModifiedFinding(file.Path))
		}
	}
	directoryFindings, err := verifyReceiptDirectoriesAndCase(ctx, reader, receipt)
	if err != nil {
		return nil, nil, err
	}
	findings = append(findings, directoryFindings...)
	return snapshots, findings, nil
}

// verifyReceiptDirectoriesAndCase checks receipt-owned directory types, modes and case identity read-only.
func verifyReceiptDirectoriesAndCase(
	ctx context.Context,
	reader source.RootReader,
	receipt ownershipReceipt,
) ([]diagnostic.Diagnostic, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	for _, directory := range receipt.Directories {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if directory.Path != "" {
			conflict, err := parentPathConflict(reader, directory.Path)
			if err != nil {
				return nil, err
			}
			if conflict {
				findings = append(findings, pathConflictFinding(directory.Path))
				continue
			}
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
	allowedLinks map[string]string,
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
		childFindings, err := validateManagedDir(ctx, reader, root, allowedFiles, allowedDirs, allowedLinks)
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
	allowedLinks map[string]string,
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
			expected, allowed := allowedLinks[child]
			if !allowed {
				findings = append(findings, pathConflictFinding(child))
				continue
			}
			target, readErr := reader.Readlink(child)
			if readErr != nil {
				if isEscape(readErr) {
					findings = append(findings, pathConflictFinding(child))
					continue
				}
				return nil, readErr
			}
			if target != expected {
				findings = append(findings, pathConflictFinding(child))
			}
		case info.IsDir:
			if !allowedDirs[child] {
				findings = append(findings, collisionFinding(child))
				continue
			}
			childFindings, err := validateManagedDir(ctx, reader, child, allowedFiles, allowedDirs, allowedLinks)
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
