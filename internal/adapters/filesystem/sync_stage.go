package filesystem

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"strings"
	"syscall"

	"github.com/soulcodex/chameleon/internal/application/change"
	syncapp "github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeSyncStageCase    = "sync.stage_case_collision"
	codeSyncStageSymlink = "sync.stage_symlink"
	codeSyncStageDir     = "sync.stage_not_directory"

	messageSyncStageCase    = "Staging path collides with an existing path differing only by case."
	messageSyncStageSymlink = "Staging path component must be a real directory, not a symbolic link."
	messageSyncStageDir     = "Staging path component must be a directory."
	fixSyncStageCase        = "Use a distinct lower-case staging path without case collisions."
	fixSyncStageSymlink     = "Replace the linked staging path component with a real directory inside the harness."
	fixSyncStageDir         = "Replace the conflicting staging path component with a directory or remove it explicitly."
)

var syncStagePathPolicy = categoryPathPolicy{
	collisionCode:    codeSyncStageCase,
	collisionMessage: messageSyncStageCase,
	collisionFix:     fixSyncStageCase,
}

func inspectSyncStage(ctx context.Context, root *os.Root, state harness.Folder) (syncapp.StageSnapshot, error) {
	stagePath := syncapp.StagePath(state)
	receiptPath := syncapp.StageReceiptPath(state)
	result := syncapp.StageSnapshot{
		Path:               stagePath,
		ReceiptPath:        receiptPath,
		MissingDirectories: make([]string, 0),
		Findings:           make([]diagnostic.Diagnostic, 0),
	}
	segments := strings.Split(string(stagePath), "/")
	current := ""
	for index, segment := range segments {
		if err := ctx.Err(); err != nil {
			return syncapp.StageSnapshot{}, err
		}
		parent := current
		next := joinCategoryPath(parent, segment)
		if err := checkCategoryCaseCollision(
			root, parent, segment, next, syncStagePathPolicy, &result.Findings,
		); err != nil {
			return syncapp.StageSnapshot{}, err
		}
		info, err := root.Lstat(next)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
				return appendMissingStageDirectories(result, segments, index), nil
			}
			return syncapp.StageSnapshot{}, safeError("inspect sync stage component", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			result.Findings = append(result.Findings, diagnostic.NewError(
				codeSyncStageSymlink, next, diagnostic.Position{}, messageSyncStageSymlink, fixSyncStageSymlink,
			))
			return result, nil
		}
		if !info.IsDir() {
			result.Findings = append(result.Findings, diagnostic.NewError(
				codeSyncStageDir, next, diagnostic.Position{}, messageSyncStageDir, fixSyncStageDir,
			))
			return result, nil
		}
		current = next
	}
	tree, err := readTreeSnapshot(root, string(stagePath))
	if err != nil {
		return syncapp.StageSnapshot{}, err
	}
	receipt, err := readMutationSnapshot(root, string(receiptPath))
	if err != nil {
		return syncapp.StageSnapshot{}, err
	}
	result.Tree = tree
	result.Receipt = receipt
	return result, nil
}

func appendMissingStageDirectories(
	result syncapp.StageSnapshot,
	segments []string,
	index int,
) syncapp.StageSnapshot {
	current := ""
	for position := 0; position < index; position++ {
		current = joinCategoryPath(current, segments[position])
	}
	for position := index; position < len(segments); position++ {
		current = joinCategoryPath(current, segments[position])
		result.MissingDirectories = append(result.MissingDirectories, current)
	}
	result.Tree = change.TreeSnapshot{}
	result.Receipt = change.Snapshot{}
	return result
}
