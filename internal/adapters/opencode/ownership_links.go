package opencode

import (
	"context"
	"errors"
	"path/filepath"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const agentLinkScanDepth = 64

type verifiedOwnership struct {
	TargetFiles map[string]change.Snapshot
	Backing     backingObservation
	Findings    []diagnostic.Diagnostic
}

func expectedReceiptLinks(
	receipt *ownershipReceipt,
	sourceRoot string,
	state harness.Folder,
	identity string,
) map[string]string {
	if receipt == nil || receipt.IntegrationMode != harness.IntegrationSymlink {
		return nil
	}
	links := make(map[string]string, len(receipt.Files))
	for _, file := range receipt.Files {
		links[file.Path] = backingAbsolutePath(sourceRoot, state, identity, file.Path)
	}
	return links
}

func verifyReceiptOwnership(
	ctx context.Context,
	targetReader source.RootReader,
	sourceReader source.RootReader,
	sourceRoot string,
	state harness.Folder,
	identity string,
	receipt ownershipReceipt,
) (verifiedOwnership, error) {
	verified := verifiedOwnership{
		TargetFiles: make(map[string]change.Snapshot),
		Backing:     newBackingObservation(),
	}
	findings := make([]diagnostic.Diagnostic, 0)
	if receipt.IntegrationMode == harness.IntegrationSymlink {
		links := expectedReceiptLinks(&receipt, sourceRoot, state, identity)
		snapshots, linkedFindings, err := verifyLinkedOwnership(ctx, targetReader, receipt, links)
		if err != nil {
			return verified, err
		}
		verified.TargetFiles = snapshots
		findings = append(findings, linkedFindings...)
	} else {
		snapshots, copyFindings, err := verifyOwned(ctx, targetReader, receipt)
		if err != nil {
			return verified, err
		}
		verified.TargetFiles = snapshots
		findings = append(findings, copyFindings...)
	}
	observation, backingFindings, err := verifyBackingPayload(ctx, sourceReader, state, identity, receipt)
	if err != nil {
		return verified, err
	}
	verified.Backing = observation
	findings = append(findings, backingFindings...)
	verified.Findings = dedupeFindings(findings)
	return verified, nil
}

func verifyLinkedOwnership(
	ctx context.Context,
	reader source.RootReader,
	receipt ownershipReceipt,
	links map[string]string,
) (map[string]change.Snapshot, []diagnostic.Diagnostic, error) {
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
		if !info.IsSymlink {
			findings = append(findings, pathConflictFinding(file.Path))
			continue
		}
		target, err := reader.Readlink(file.Path)
		if err != nil {
			if isEscape(err) {
				findings = append(findings, pathConflictFinding(file.Path))
				continue
			}
			return nil, nil, err
		}
		if target != links[file.Path] {
			findings = append(findings, ownedModifiedFinding(file.Path))
			continue
		}
		snapshots[file.Path] = change.Snapshot{Exists: true, Symlink: true, LinkTarget: target}
	}
	for _, directory := range receipt.Directories {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		if directory.Path != "" {
			conflict, err := parentPathConflict(reader, directory.Path)
			if err != nil {
				return nil, nil, err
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
			return nil, nil, err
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
		return nil, nil, err
	}
	findings = append(findings, caseFindings...)
	return snapshots, findings, nil
}

func parentPathConflict(reader source.RootReader, path string) (bool, error) {
	segments := strings.Split(path, "/")
	prefix := ""
	for index := 0; index < len(segments)-1; index++ {
		prefix = joinOpenCodePath(prefix, segments[index])
		info, err := reader.Lstat(prefix)
		if err != nil {
			if isEscape(err) {
				return true, nil
			}
			return false, err
		}
		if !info.Exists {
			return false, nil
		}
		if info.IsSymlink || !info.IsDir {
			return true, nil
		}
	}
	return false, nil
}

func validateManagedAgentLinks(
	ctx context.Context,
	reader source.RootReader,
	allowedLinks map[string]string,
) ([]diagnostic.Diagnostic, error) {
	info, err := reader.Lstat(ownedAgentsRoot)
	if err != nil {
		if isEscape(err) {
			return []diagnostic.Diagnostic{pathConflictFinding(ownedAgentsRoot)}, nil
		}
		return nil, err
	}
	if !info.Exists {
		return nil, nil
	}
	if info.IsSymlink || !info.IsDir {
		return []diagnostic.Diagnostic{pathConflictFinding(ownedAgentsRoot)}, nil
	}
	findings := make([]diagnostic.Diagnostic, 0)
	if err := walkAgentLinks(ctx, reader, ownedAgentsRoot, allowedLinks, 0, &findings); err != nil {
		return nil, err
	}
	return findings, nil
}

func walkAgentLinks(
	ctx context.Context,
	reader source.RootReader,
	rel string,
	allowedLinks map[string]string,
	depth int,
	findings *[]diagnostic.Diagnostic,
) error {
	if depth > agentLinkScanDepth {
		return nil
	}
	names, err := reader.ReadDir(rel)
	if err != nil {
		if isEscape(err) {
			*findings = append(*findings, pathConflictFinding(rel))
			return nil
		}
		if errors.Is(err, source.ErrNotFound) || errors.Is(err, source.ErrNotDirectory) {
			return nil
		}
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		child := joinOpenCodePath(rel, name)
		info, err := reader.Lstat(child)
		if err != nil {
			if isEscape(err) {
				*findings = append(*findings, pathConflictFinding(child))
				continue
			}
			return err
		}
		if !info.Exists {
			continue
		}
		if info.IsSymlink {
			expected, allowed := allowedLinks[child]
			if !allowed {
				*findings = append(*findings, pathConflictFinding(child))
				continue
			}
			target, err := reader.Readlink(child)
			if err != nil {
				if isEscape(err) {
					*findings = append(*findings, pathConflictFinding(child))
					continue
				}
				return err
			}
			if target != expected {
				*findings = append(*findings, pathConflictFinding(child))
			}
			continue
		}
		if info.IsDir {
			if err := walkAgentLinks(ctx, reader, child, allowedLinks, depth+1, findings); err != nil {
				return err
			}
		}
	}
	return nil
}

func cleanAbsolutePath(base, rel string) string {
	return filepath.Clean(filepath.Join(base, filepath.FromSlash(rel)))
}
