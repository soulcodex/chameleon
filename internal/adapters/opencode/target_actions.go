package opencode

import (
	"bytes"
	"context"
	"errors"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var errUnexpectedTargetState = errors.New("selected OpenCode configuration path changed during planning")

func buildTargetActions(
	ctx context.Context,
	layout desiredLayout,
	state source.TargetRootState,
	reader source.RootReader,
	mode harness.IntegrationMode,
	receipt *ownershipReceipt,
	targetFiles map[string]change.Snapshot,
	sourceRoot string,
	stateFolder harness.Folder,
	identity string,
	configResult reconcileResult,
) ([]change.Action, []diagnostic.Diagnostic, error) {
	dirActions, dirFindings, err := buildTargetDirectoryActions(ctx, layout, state, reader)
	if err != nil || len(dirFindings) > 0 {
		return nil, dirFindings, err
	}
	owned := make(map[string]bool)
	if receipt != nil {
		for _, file := range receipt.Files {
			owned[file.Path] = true
		}
	}
	desiredSet := make(map[string]bool, len(layout.Files))
	fileActions := make([]change.Action, 0)
	for _, file := range layout.Files {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		desiredSet[file.Path] = true
		actions, err := buildTargetFileActions(
			file, mode, receipt, owned, targetFiles, sourceRoot, stateFolder, identity,
		)
		if err != nil {
			return nil, nil, err
		}
		fileActions = append(fileActions, actions...)
	}
	if receipt != nil {
		removals, err := buildTargetRemovals(receipt, desiredSet, targetFiles)
		if err != nil {
			return nil, nil, err
		}
		fileActions = append(fileActions, removals...)
	}
	configActions := buildConfigActions(configResult)
	fileActions = append(fileActions, configActions...)
	sort.SliceStable(fileActions, func(i, j int) bool { return fileActions[i].Path < fileActions[j].Path })
	return append(dirActions, fileActions...), nil, nil
}

func buildTargetDirectoryActions(
	ctx context.Context,
	layout desiredLayout,
	state source.TargetRootState,
	reader source.RootReader,
) ([]change.Action, []diagnostic.Diagnostic, error) {
	actions := make([]change.Action, 0, len(layout.RequiredDirs))
	for _, directory := range layout.RequiredDirs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		missing := !state.Exists
		if state.Exists {
			info, err := reader.Lstat(directory)
			if err != nil {
				if isEscape(err) {
					return nil, []diagnostic.Diagnostic{pathConflictFinding(directory)}, nil
				}
				return nil, nil, err
			}
			if info.Exists && (info.IsSymlink || !info.IsDir) {
				return nil, []diagnostic.Diagnostic{pathConflictFinding(directory)}, nil
			}
			missing = !info.Exists
		}
		if !missing {
			continue
		}
		action := change.DirectoryAction(directory)
		action.Scope = change.ScopeTarget
		actions = append(actions, action)
	}
	return actions, nil, nil
}

func buildTargetFileActions(
	file desiredFile,
	mode harness.IntegrationMode,
	receipt *ownershipReceipt,
	owned map[string]bool,
	targetFiles map[string]change.Snapshot,
	sourceRoot string,
	stateFolder harness.Folder,
	identity string,
) ([]change.Action, error) {
	if receipt != nil && owned[file.Path] {
		existing, ok := targetFiles[file.Path]
		if !ok {
			return nil, errUnexpectedTargetState
		}
		switch mode {
		case harness.IntegrationSymlink:
			target := backingAbsolutePath(sourceRoot, stateFolder, identity, file.Path)
			if receipt.IntegrationMode == harness.IntegrationSymlink {
				if !existing.Symlink || existing.LinkTarget != target {
					return nil, errUnexpectedTargetState
				}
				return nil, nil
			}
			if receipt.IntegrationMode != harness.IntegrationCopy || !existing.Regular {
				return nil, errUnexpectedTargetState
			}
			action := change.SymlinkAction(file.Path, target, existing)
			action.Scope = change.ScopeTarget
			return []change.Action{action}, nil
		case harness.IntegrationCopy:
			return buildCopyFileAction(file, receipt.IntegrationMode, existing)
		default:
			return nil, errUnexpectedTargetState
		}
	}
	if mode == harness.IntegrationSymlink {
		target := backingAbsolutePath(sourceRoot, stateFolder, identity, file.Path)
		action := change.SymlinkAction(file.Path, target, change.Snapshot{})
		action.Scope = change.ScopeTarget
		return []change.Action{action}, nil
	}
	action := change.CreateAction(file.Path, file.Data)
	action.Scope = change.ScopeTarget
	action.Mode = file.Mode
	return []change.Action{action}, nil
}

func buildCopyFileAction(
	file desiredFile,
	receiptMode harness.IntegrationMode,
	existing change.Snapshot,
) ([]change.Action, error) {
	switch receiptMode {
	case harness.IntegrationSymlink:
		if !existing.Symlink {
			return nil, errUnexpectedTargetState
		}
		action := change.ReplaceAction(file.Path, file.Data, existing)
		action.Scope = change.ScopeTarget
		action.Mode = file.Mode
		return []change.Action{action}, nil
	case harness.IntegrationCopy:
		if !existing.Regular {
			return nil, errUnexpectedTargetState
		}
		if bytes.Equal(existing.Data, file.Data) && existing.Mode.Perm() == file.Mode.Perm() {
			return nil, nil
		}
		action := change.ReplaceAction(file.Path, file.Data, existing)
		action.Scope = change.ScopeTarget
		action.Mode = file.Mode
		return []change.Action{action}, nil
	default:
		return nil, errUnexpectedTargetState
	}
}

func buildTargetRemovals(
	receipt *ownershipReceipt,
	desiredSet map[string]bool,
	targetFiles map[string]change.Snapshot,
) ([]change.Action, error) {
	actions := make([]change.Action, 0)
	for _, file := range receipt.Files {
		if desiredSet[file.Path] {
			continue
		}
		snapshot, ok := targetFiles[file.Path]
		if !ok {
			return nil, errUnexpectedTargetState
		}
		action := change.RemoveAction(file.Path, snapshot)
		action.Scope = change.ScopeTarget
		actions = append(actions, action)
	}
	return actions, nil
}

func buildConfigActions(config reconcileResult) []change.Action {
	configFile := config.Config
	if configFile.Create {
		action := change.CreateAction(configFile.Filename, configFile.NewData)
		action.Scope = change.ScopeTarget
		return []change.Action{action}
	}
	if !configFile.Changed {
		return nil
	}
	expected := change.Snapshot{
		Exists:  true,
		Regular: true,
		Mode:    configFile.OldMode,
		Data:    configFile.OldData,
	}
	action := change.ReplaceAction(configFile.Filename, configFile.NewData, expected)
	action.Scope = change.ScopeTarget
	return []change.Action{action}
}
