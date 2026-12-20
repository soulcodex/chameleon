package opencode

import (
	"bytes"
	"context"
	"errors"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

var errUnexpectedTargetState = errors.New("selected OpenCode configuration path changed during planning")

func buildTargetActions(
	ctx context.Context,
	layout desiredLayout,
	state source.TargetRootState,
	reader source.RootReader,
	receipt *ownershipReceipt,
	configResult reconcileResult,
) ([]change.Action, []diagnostic.Diagnostic, error) {
	dirActions := make([]change.Action, 0)
	for _, directory := range layout.RequiredDirs {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		missing := !state.Exists
		if state.Exists {
			info, err := reader.Lstat(directory)
			if err != nil {
				return nil, nil, err
			}
			if info.Exists && (info.IsSymlink || !info.IsDir) {
				return nil, []diagnostic.Diagnostic{pathConflictFinding(directory)}, nil
			}
			missing = !info.Exists
		}
		if missing {
			action := change.DirectoryAction(directory)
			action.Scope = change.ScopeTarget
			dirActions = append(dirActions, action)
		}
	}
	ownedFiles := make(map[string]bool)
	if receipt != nil {
		for _, file := range receipt.Files {
			ownedFiles[file.Path] = true
		}
	}
	desiredSet := make(map[string]bool, len(layout.Files))
	fileActions := make([]change.Action, 0)
	for _, file := range layout.Files {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		desiredSet[file.Path] = true
		if ownedFiles[file.Path] {
			existing, err := existingSnapshot(reader, file.Path)
			if err != nil {
				return nil, nil, err
			}
			if bytes.Equal(existing.Data, file.Data) && existing.Mode.Perm() == file.Mode {
				continue
			}
			action := change.ReplaceAction(file.Path, file.Data, existing)
			action.Scope = change.ScopeTarget
			action.Mode = file.Mode
			fileActions = append(fileActions, action)
			continue
		}
		action := change.CreateAction(file.Path, file.Data)
		action.Scope = change.ScopeTarget
		action.Mode = file.Mode
		fileActions = append(fileActions, action)
	}
	if receipt != nil {
		for _, file := range receipt.Files {
			if desiredSet[file.Path] {
				continue
			}
			existing, err := existingSnapshot(reader, file.Path)
			if err != nil {
				return nil, nil, err
			}
			action := change.RemoveAction(file.Path, existing)
			action.Scope = change.ScopeTarget
			fileActions = append(fileActions, action)
		}
	}
	config := configResult.Config
	if config.Create {
		action := change.CreateAction(config.Filename, config.NewData)
		action.Scope = change.ScopeTarget
		fileActions = append(fileActions, action)
	} else if config.Changed {
		expected := change.Snapshot{
			Exists:  true,
			Regular: true,
			Mode:    config.OldMode,
			Data:    config.OldData,
		}
		action := change.ReplaceAction(config.Filename, config.NewData, expected)
		action.Scope = change.ScopeTarget
		fileActions = append(fileActions, action)
	}
	sort.SliceStable(fileActions, func(i, j int) bool { return fileActions[i].Path < fileActions[j].Path })
	return append(dirActions, fileActions...), nil, nil
}

func existingSnapshot(reader source.RootReader, path string) (change.Snapshot, error) {
	info, err := reader.Lstat(path)
	if err != nil {
		if errors.Is(err, source.ErrPathEscape) {
			return change.Snapshot{}, errUnexpectedTargetState
		}
		return change.Snapshot{}, err
	}
	if !info.Exists || info.IsSymlink || !info.IsRegular {
		return change.Snapshot{}, errUnexpectedTargetState
	}
	data, err := reader.ReadFile(path)
	if err != nil {
		return change.Snapshot{}, err
	}
	return change.Snapshot{Exists: true, Regular: true, Mode: info.Mode.Perm(), Data: data}, nil
}

func buildReceiptActions(
	snapshot synchronize.Snapshot,
	layout desiredLayout,
	desired desiredApply,
	receipt *ownershipReceipt,
	receiptRead receiptState,
	identity string,
	configResult reconcileResult,
) ([]change.Action, error) {
	newReceipt := ownershipReceipt{
		SchemaVersion:     receiptSchemaVersion,
		IdentitySHA256:    identity,
		ConfigFilename:    configResult.Config.Filename,
		Profile:           desired.Profile,
		InstructionPath:   configResult.InstructionPath,
		InstructionSHA256: configResult.InstructionSHA256,
		Files:             make([]receiptFile, 0, len(layout.Files)),
		Directories:       make([]receiptDirectory, 0),
		AgentIDs:          append([]string(nil), desired.AgentIDs...),
		SkillIDs:          append([]string(nil), desired.SkillIDs...),
		MCPServers:        append([]receiptMCP(nil), configResult.MCPServers...),
	}
	for _, file := range layout.Files {
		newReceipt.Files = append(newReceipt.Files, receiptFile{
			Path: file.Path, SHA256: sha256Hex(file.Data), Mode: file.Mode,
		})
	}
	directories := make(map[string]receiptDirectory)
	if receipt != nil {
		for _, directory := range receipt.Directories {
			directories[directory.Path] = directory
		}
	}
	for _, directory := range layout.OwnedDirs {
		if _, exists := directories[directory]; !exists {
			directories[directory] = receiptDirectory{
				Path: directory, Mode: change.DirectoryModeDefault,
			}
		}
	}
	for _, directory := range directories {
		newReceipt.Directories = append(newReceipt.Directories, directory)
	}
	newReceipt = normalizeReceipt(newReceipt)
	encoded, err := encodeReceipt(newReceipt)
	if err != nil {
		return nil, err
	}
	receiptPath := receiptRead.Path
	if receiptPath == "" {
		receiptPath = string(ownershipReceiptPath(snapshot.Manifest.Locations.State, identity))
	}
	actions := make([]change.Action, 0)
	for _, missing := range receiptRead.MissingDirs {
		var action change.Action
		if missing == string(snapshot.Manifest.Locations.State) {
			action = change.DirectoryAction(missing)
		} else {
			action = change.DirectoryActionWithMode(missing, change.DirectoryModePrivate)
		}
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	if !receiptRead.snapshot.Exists {
		action := change.CreateAction(receiptPath, encoded)
		action.Scope = change.ScopeSource
		actions = append(actions, action)
		return actions, nil
	}
	if receipt != nil && !receiptSemanticEqual(*receipt, newReceipt) {
		action := change.ReplaceAction(receiptPath, encoded, receiptRead.snapshot)
		action.Scope = change.ScopeSource
		actions = append(actions, action)
	}
	return actions, nil
}
