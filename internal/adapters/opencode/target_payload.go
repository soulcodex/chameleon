package opencode

import (
	"bytes"
	"context"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type payloadSourcePlan struct {
	SourceActions []change.Action
	FinalRemovals []change.Action
	BackingDirs   []receiptDirectory
}

const (
	sourceDirMissing = iota
	sourceDirReal
	sourceDirConflict
)

func planSourcePayload(
	ctx context.Context,
	reader source.RootReader,
	state harness.Folder,
	identity string,
	mode harness.IntegrationMode,
	layout desiredLayout,
	receipt *ownershipReceipt,
	observation backingObservation,
) (payloadSourcePlan, []diagnostic.Diagnostic, error) {
	plan := payloadSourcePlan{
		SourceActions: make([]change.Action, 0),
		FinalRemovals: make([]change.Action, 0),
		BackingDirs:   make([]receiptDirectory, 0),
	}
	findings := make([]diagnostic.Diagnostic, 0)
	backingSet := make(map[string]bool)
	if mode == harness.IntegrationSymlink {
		backingSet["."] = true
		for _, directory := range layout.RequiredDirs {
			backingSet[directory] = true
		}
	}
	if receipt != nil {
		for _, directory := range receipt.BackingDirectories {
			backingSet[directory.Path] = true
		}
	}
	for _, file := range layout.Files {
		if backingSet[file.Path] {
			findings = append(findings, pathConflictFinding(file.Path))
		}
	}
	if len(findings) > 0 {
		return plan, dedupeFindings(findings), nil
	}
	pairRel := backingRootRel(state, identity)
	if mode == harness.IntegrationSymlink && len(backingSet) > 0 && !backingRootOwned(receipt) {
		exists, conflict, err := realDirectoryPath(reader, pairRel)
		if err != nil {
			return plan, nil, err
		}
		if conflict {
			findings = append(findings, pathConflictFinding(""))
		}
		if exists {
			findings = append(findings, collisionFinding(""))
		}
		if len(findings) > 0 {
			return plan, dedupeFindings(findings), nil
		}
	}
	dirSet := map[string]bool{
		string(state):                      true,
		string(state) + "/native":          true,
		string(state) + "/native/opencode": true,
	}
	if len(backingSet) > 0 {
		dirSet[string(state)+"/native/opencode/applied"] = true
		dirSet[pairRel] = true
		for directory := range backingSet {
			if directory != "." {
				dirSet[pairRel+"/"+directory] = true
			}
		}
	}
	dirActions := make([]change.Action, 0, len(dirSet))
	for _, relPath := range sortedKeys(dirSet) {
		if err := ctx.Err(); err != nil {
			return plan, nil, err
		}
		classification, err := classifySourceDir(reader, relPath)
		if err != nil {
			return plan, nil, err
		}
		if classification == sourceDirConflict {
			findings = append(findings, pathConflictFinding(sourceDirLogical(pairRel, relPath)))
			continue
		}
		if classification != sourceDirMissing {
			continue
		}
		var action change.Action
		if relPath == string(state) {
			action = change.DirectoryAction(relPath)
		} else {
			action = change.DirectoryActionWithMode(relPath, change.DirectoryModePrivate)
		}
		action.Scope = change.ScopeSource
		dirActions = append(dirActions, action)
	}
	if len(findings) > 0 {
		return plan, dedupeFindings(findings), nil
	}
	fileActions, fileFindings := planBackingFiles(state, identity, mode, layout, observation)
	findings = append(findings, fileFindings...)
	sort.SliceStable(fileActions, func(i, j int) bool { return fileActions[i].Path < fileActions[j].Path })
	plan.SourceActions = append(plan.SourceActions, dirActions...)
	plan.SourceActions = append(plan.SourceActions, fileActions...)
	removals, removalFindings := planBackingRemovals(state, identity, mode, layout, receipt, observation)
	findings = append(findings, removalFindings...)
	plan.FinalRemovals = removals
	for _, directory := range sortedKeys(backingSet) {
		plan.BackingDirs = append(plan.BackingDirs, receiptDirectory{
			Path: directory, Mode: change.DirectoryModePrivate,
		})
	}
	return plan, dedupeFindings(findings), nil
}

func backingRootOwned(receipt *ownershipReceipt) bool {
	if receipt == nil {
		return false
	}
	for _, directory := range receipt.BackingDirectories {
		if directory.Path == "." {
			return true
		}
	}
	return false
}

func classifySourceDir(reader source.RootReader, rel string) (int, error) {
	prefix := ""
	for _, part := range strings.Split(rel, "/") {
		prefix = joinOpenCodePath(prefix, part)
		info, err := reader.Lstat(prefix)
		if err != nil {
			if isEscape(err) {
				return sourceDirConflict, nil
			}
			return 0, err
		}
		if !info.Exists {
			return sourceDirMissing, nil
		}
		if info.IsSymlink || !info.IsDir {
			return sourceDirConflict, nil
		}
	}
	return sourceDirReal, nil
}

func sourceDirLogical(pairRel, rel string) string {
	if rel == pairRel {
		return ""
	}
	if strings.HasPrefix(rel, pairRel+"/") {
		return strings.TrimPrefix(rel, pairRel+"/")
	}
	return ""
}

func planBackingFiles(
	state harness.Folder,
	identity string,
	mode harness.IntegrationMode,
	layout desiredLayout,
	observation backingObservation,
) ([]change.Action, []diagnostic.Diagnostic) {
	actions := make([]change.Action, 0, len(layout.Files))
	findings := make([]diagnostic.Diagnostic, 0)
	if mode != harness.IntegrationSymlink {
		return actions, findings
	}
	for _, file := range layout.Files {
		target := backingEntryRel(state, identity, file.Path)
		existing, owned := observation.Files[file.Path]
		if owned {
			if existing.Regular && bytes.Equal(existing.Data, file.Data) &&
				existing.Mode.Perm() == file.Mode.Perm() {
				continue
			}
			action := change.ReplaceAction(target, file.Data, existing)
			action.Mode = file.Mode
			action.Scope = change.ScopeSource
			actions = append(actions, action)
			continue
		}
		action := change.CreateAction(target, file.Data)
		action.Mode = file.Mode
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	return actions, findings
}

func planBackingRemovals(
	state harness.Folder,
	identity string,
	mode harness.IntegrationMode,
	layout desiredLayout,
	receipt *ownershipReceipt,
	observation backingObservation,
) ([]change.Action, []diagnostic.Diagnostic) {
	actions := make([]change.Action, 0)
	findings := make([]diagnostic.Diagnostic, 0)
	if receipt == nil || receipt.IntegrationMode != harness.IntegrationSymlink {
		return actions, findings
	}
	desired := make(map[string]bool, len(layout.Files))
	for _, file := range layout.Files {
		desired[file.Path] = true
	}
	ordered := append([]receiptFile(nil), receipt.Files...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	for _, file := range ordered {
		if mode == harness.IntegrationSymlink && desired[file.Path] {
			continue
		}
		snapshot, ok := observation.Files[file.Path]
		if !ok {
			findings = append(findings, ownedMissingFinding(file.Path))
			continue
		}
		action := change.RemoveAction(backingEntryRel(state, identity, file.Path), snapshot)
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	return actions, findings
}
