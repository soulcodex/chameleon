package opencode

import (
	"context"
	"path/filepath"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Inspector owns read-only selected-root ownership and collision checks shared by check and doctor.
type Inspector struct {
	store      ReadStore
	reconciler *configReconciler
	cwd        string
}

// NewInspector constructs the read-only selected-root inspector from finite read capabilities.
func NewInspector(store ReadStore, cwd string) *Inspector {
	return &Inspector{store: store, reconciler: newConfigReconciler(), cwd: cwd}
}

// Inspect compares the selected receipt and selected configuration root without writing.
func (i *Inspector) Inspect(
	ctx context.Context,
	snapshot check.Snapshot,
	target source.TargetSelection,
) ([]diagnostic.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !snapshot.ManifestValid {
		return nil, nil
	}
	targetRoot, err := resolveTarget(i.cwd, target)
	if err != nil {
		return nil, err
	}
	state, err := i.store.InspectSelectedTarget(ctx, targetRoot)
	if err != nil {
		return nil, err
	}
	findings := make([]diagnostic.Diagnostic, 0)
	if overlap := overlapFindings(snapshot.Root, targetRoot); len(overlap) > 0 {
		return append(findings, overlap...), nil
	}
	if state.Symlink || state.Exists && !state.Directory || state.ParentConflict {
		findings = append(findings, newError(codePathConflict, logicalPath(""), messagePathConflict, fixPathConflict))
		return findings, nil
	}
	sourceRoot := filepath.Clean(snapshot.Root)
	stateFolder := snapshot.Manifest.Locations.State
	identity := identitySHA256(sourceRoot, filepath.Clean(targetRoot))
	receiptRead, err := readReceipt(ctx, i.store, sourceRoot, stateFolder, identity)
	if err != nil {
		return nil, err
	}
	if receiptRead.InvalidPath {
		findings = append(findings, newError(
			codeReceiptInvalid, receiptRead.Path, messagePathConflict, fixPathConflict,
		))
	}
	if receiptRead.snapshot.Exists {
		return i.inspectReceipt(ctx, findings, state, targetRoot, sourceRoot, stateFolder, receiptRead, identity)
	}
	if !state.Exists {
		return findings, nil
	}
	reader, err := i.store.OpenConfinedRoot(ctx, targetRoot)
	if err != nil {
		return nil, err
	}
	defer func() { _ = reader.Close() }()
	desired, ok := desiredFromSnapshot(snapshot)
	if !ok {
		return findings, nil
	}
	return i.inspectDesired(ctx, findings, reader, targetRoot, &desired)
}

func (i *Inspector) inspectReceipt(
	ctx context.Context,
	findings []diagnostic.Diagnostic,
	state source.TargetRootState,
	targetRoot string,
	sourceRoot string,
	stateFolder harness.Folder,
	receiptRead receiptState,
	identity string,
) ([]diagnostic.Diagnostic, error) {
	receiptPath := receiptRead.Path
	if receiptPath == "" {
		receiptPath = logicalPath("")
	}
	if receiptRead.InvalidPath || !receiptRead.snapshot.Regular {
		findings = append(findings, newError(
			codeReceiptInvalid, receiptPath, messageReceiptInvalid, fixReceiptInspect,
		))
		return findings, nil
	}
	receipt, decodeFindings := decodeReceipt(receiptRead.snapshot.Data, receiptPath)
	if len(decodeFindings) > 0 {
		return append(findings, decodeFindings...), nil
	}
	if receipt.IdentitySHA256 != identity {
		findings = append(findings, newError(
			codeReceiptMismatch, receiptPath, messageReceiptMismatch, fixReceiptInspect,
		))
		return findings, nil
	}
	if !state.Exists {
		return append(findings, missingTargetFindings(receipt)...), nil
	}
	reader, err := i.store.OpenConfinedRoot(ctx, targetRoot)
	if err != nil {
		return nil, err
	}
	defer func() { _ = reader.Close() }()
	sourceReader, err := i.store.OpenConfinedRoot(ctx, sourceRoot)
	if err != nil {
		return nil, err
	}
	defer func() { _ = sourceReader.Close() }()
	verified, err := verifyReceiptOwnership(ctx, reader, sourceReader, sourceRoot,
		stateFolder, identity, receipt)
	if err != nil {
		return nil, err
	}
	findings = append(findings, verified.Findings...)
	allowedFiles := make(map[string]bool, len(receipt.Files))
	for _, file := range receipt.Files {
		allowedFiles[file.Path] = true
	}
	allowedDirs := make(map[string]bool, len(receipt.Directories))
	for _, directory := range receipt.Directories {
		allowedDirs[directory.Path] = true
	}
	allowedLinks := expectedReceiptLinks(&receipt, sourceRoot, stateFolder, identity)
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
	skipFiles, skipDirs := receiptPaths(receipt)
	adapterFindings, err := i.reconciler.inspect(ctx, inspectInput{
		TargetRoot:       targetRoot,
		Reader:           reader,
		ownershipReceipt: &receipt,
		SkipFiles:        skipFiles,
		SkipDirs:         skipDirs,
	})
	if err != nil {
		return nil, err
	}
	return append(findings, adapterFindings...), nil
}

func (i *Inspector) inspectDesired(
	ctx context.Context,
	findings []diagnostic.Diagnostic,
	reader source.RootReader,
	targetRoot string,
	desired *desiredRefs,
) ([]diagnostic.Diagnostic, error) {
	desiredFindings, err := validateCandidatePaths(
		reader, desired.ManagedFiles, desired.ManagedDirs, nil, nil,
	)
	if err != nil {
		return nil, err
	}
	findings = append(findings, desiredFindings...)
	agentFindings, err := validateManagedAgentLinks(ctx, reader, nil)
	if err != nil {
		return nil, err
	}
	findings = append(findings, agentFindings...)
	adapterFindings, err := i.reconciler.inspect(ctx, inspectInput{
		TargetRoot: targetRoot,
		Reader:     reader,
		Desired:    desired,
		SkipFiles:  desired.ManagedFiles,
		SkipDirs:   desired.ManagedDirs,
	})
	if err != nil {
		return nil, err
	}
	return append(findings, adapterFindings...), nil
}

func receiptPaths(receipt ownershipReceipt) ([]string, []string) {
	files := make([]string, 0, len(receipt.Files))
	for _, file := range receipt.Files {
		files = append(files, file.Path)
	}
	dirs := make([]string, 0, len(receipt.Directories))
	for _, directory := range receipt.Directories {
		dirs = append(dirs, directory.Path)
	}
	return files, dirs
}

func managedRoots(files, dirs map[string]bool) []string {
	roots := make(map[string]bool)
	if dirs[ownedHarnessRoot] {
		roots[ownedHarnessRoot] = true
	}
	for path := range files {
		if strings.HasPrefix(path, ownedSkillsRoot+"/") {
			roots[skillRoot(path)] = true
		}
		if strings.HasPrefix(path, ownedHarnessRoot+"/") {
			roots[ownedHarnessRoot] = true
		}
	}
	for path := range dirs {
		if strings.HasPrefix(path, ownedSkillsRoot+"/") {
			roots[skillRoot(path)] = true
		}
		if strings.HasPrefix(path, ownedHarnessRoot+"/") {
			roots[ownedHarnessRoot] = true
		}
	}
	result := make([]string, 0, len(roots))
	for root := range roots {
		result = append(result, root)
	}
	sort.Strings(result)
	return result
}

func skillRoot(path string) string {
	rest := strings.TrimPrefix(path, ownedSkillsRoot+"/")
	id, _, _ := strings.Cut(rest, "/")
	return ownedSkillsRoot + "/" + id
}
