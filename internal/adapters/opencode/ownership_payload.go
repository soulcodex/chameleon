package opencode

import (
	"context"
	"errors"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// backingObservation captures verified backing files and owned directories for planning.
type backingObservation struct {
	Files map[string]change.Snapshot
	Dirs  map[string]bool
}

func newBackingObservation() backingObservation {
	return backingObservation{
		Files: make(map[string]change.Snapshot),
		Dirs:  make(map[string]bool),
	}
}

func backingRootRel(state harness.Folder, identity string) string {
	return string(harness.ResolveResource(state, harness.RelativePath(backingNamespace+"/"+identity)))
}

func backingEntryRel(state harness.Folder, identity, rel string) string {
	root := backingRootRel(state, identity)
	if rel == "" || rel == "." {
		return root
	}
	return root + "/" + rel
}

func backingAbsolutePath(sourceRoot string, state harness.Folder, identity, rel string) string {
	return cleanAbsolutePath(sourceRoot, backingEntryRel(state, identity, rel))
}

func backingJoin(parent, name string) string {
	if parent == "" || parent == "." {
		return name
	}
	return parent + "/" + name
}

func realDirectoryPath(reader source.RootReader, rel string) (bool, bool, error) {
	parts := strings.Split(rel, "/")
	prefix := ""
	for _, part := range parts {
		prefix = joinOpenCodePath(prefix, part)
		info, err := reader.Lstat(prefix)
		if err != nil {
			if isEscape(err) {
				return false, true, nil
			}
			return false, false, err
		}
		if !info.Exists {
			return false, false, nil
		}
		if info.IsSymlink || !info.IsDir {
			return true, true, nil
		}
	}
	return true, false, nil
}

func verifyBackingPayload(
	ctx context.Context,
	reader source.RootReader,
	state harness.Folder,
	identity string,
	receipt ownershipReceipt,
) (backingObservation, []diagnostic.Diagnostic, error) {
	observation := newBackingObservation()
	findings := make([]diagnostic.Diagnostic, 0)
	if len(receipt.BackingDirectories) == 0 {
		return observation, findings, nil
	}
	rootRel := backingRootRel(state, identity)
	exists, conflict, err := realDirectoryPath(reader, rootRel)
	if err != nil {
		return observation, nil, err
	}
	if !exists || conflict {
		if conflict {
			findings = append(findings, pathConflictFinding(""))
		} else {
			findings = append(findings, missingBackingFindings(receipt)...)
		}
		return observation, dedupeFindings(findings), nil
	}
	allowedDirs := make(map[string]receiptDirectory, len(receipt.BackingDirectories))
	for _, directory := range receipt.BackingDirectories {
		allowedDirs[directory.Path] = directory
	}
	allowedFiles := make(map[string]receiptFile)
	if receipt.IntegrationMode == harness.IntegrationSymlink {
		for _, file := range receipt.Files {
			allowedFiles[file.Path] = file
		}
	}
	seenDirs := map[string]bool{".": true}
	seenFiles := make(map[string]bool)
	observation.Dirs["."] = true
	rootInfo, err := reader.Lstat(rootRel)
	if err != nil {
		if isEscape(err) {
			return observation, []diagnostic.Diagnostic{pathConflictFinding("")}, nil
		}
		return observation, nil, err
	}
	if rootInfo.Mode.Perm() != allowedDirs["."].Mode {
		findings = append(findings, ownedModifiedFinding(""))
	}
	if err := walkBackingDir(ctx, reader, rootRel, ".", allowedDirs, allowedFiles,
		&observation, seenDirs, seenFiles, &findings); err != nil {
		return observation, nil, err
	}
	for _, directory := range receipt.BackingDirectories {
		if !seenDirs[directory.Path] {
			findings = append(findings, ownedMissingFinding(directory.Path))
		}
	}
	if receipt.IntegrationMode == harness.IntegrationSymlink {
		for _, file := range receipt.Files {
			if !seenFiles[file.Path] {
				findings = append(findings, ownedMissingFinding(file.Path))
			}
		}
	}
	return observation, dedupeFindings(findings), nil
}

func missingBackingFindings(receipt ownershipReceipt) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0, len(receipt.Files)+len(receipt.BackingDirectories))
	if receipt.IntegrationMode == harness.IntegrationSymlink {
		for _, file := range receipt.Files {
			findings = append(findings, ownedMissingFinding(file.Path))
		}
	}
	for _, directory := range receipt.BackingDirectories {
		if directory.Path != "." {
			findings = append(findings, ownedMissingFinding(directory.Path))
		}
	}
	if len(findings) == 0 {
		findings = append(findings, ownedMissingFinding(""))
	}
	return findings
}

func walkBackingDir(
	ctx context.Context,
	reader source.RootReader,
	dirFullRel string,
	dirRel string,
	allowedDirs map[string]receiptDirectory,
	allowedFiles map[string]receiptFile,
	observation *backingObservation,
	seenDirs map[string]bool,
	seenFiles map[string]bool,
	findings *[]diagnostic.Diagnostic,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	names, err := reader.ReadDir(dirFullRel)
	if err != nil {
		if isEscape(err) {
			*findings = append(*findings, pathConflictFinding(dirRel))
			return nil
		}
		if errors.Is(err, source.ErrNotFound) || errors.Is(err, source.ErrNotDirectory) {
			return nil
		}
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		childRel := backingJoin(dirRel, name)
		fullRel := joinOpenCodePath(dirFullRel, name)
		info, err := reader.Lstat(fullRel)
		if err != nil {
			if isEscape(err) {
				*findings = append(*findings, pathConflictFinding(childRel))
				continue
			}
			return err
		}
		if !info.Exists {
			continue
		}
		switch {
		case info.IsSymlink:
			*findings = append(*findings, pathConflictFinding(childRel))
		case info.IsDir:
			expected, allowed := allowedDirs[childRel]
			if !allowed {
				*findings = append(*findings, collisionFinding(childRel))
				continue
			}
			seenDirs[childRel] = true
			observation.Dirs[childRel] = true
			if info.Mode.Perm() != expected.Mode {
				*findings = append(*findings, ownedModifiedFinding(childRel))
			}
			if err := walkBackingDir(ctx, reader, fullRel, childRel, allowedDirs, allowedFiles,
				observation, seenDirs, seenFiles, findings); err != nil {
				return err
			}
		case info.IsRegular:
			expected, allowed := allowedFiles[childRel]
			if !allowed {
				*findings = append(*findings, collisionFinding(childRel))
				continue
			}
			data, err := reader.ReadFile(fullRel)
			if err != nil {
				if errors.Is(err, source.ErrNotFound) {
					*findings = append(*findings, ownedMissingFinding(childRel))
					continue
				}
				if isEscape(err) || errors.Is(err, source.ErrNotRegular) {
					*findings = append(*findings, pathConflictFinding(childRel))
					continue
				}
				return err
			}
			seenFiles[childRel] = true
			snapshot := change.Snapshot{
				Exists: true, Regular: true, Mode: info.Mode.Perm(), Data: data,
			}
			observation.Files[childRel] = snapshot
			if info.Mode.Perm() != expected.Mode || sha256Hex(data) != expected.SHA256 {
				*findings = append(*findings, ownedModifiedFinding(childRel))
			}
		default:
			*findings = append(*findings, pathConflictFinding(childRel))
		}
	}
	return nil
}
