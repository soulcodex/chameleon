package filesystem

import (
	"context"
	"os"
	"path/filepath"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// InspectStage reads one selected profile staging tree and derived receipt without writes.
func (m *Mutator) InspectStage(ctx context.Context, request skillapp.StageInspectRequest) (skillapp.StageInspection, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.StageInspection{}, err
	}
	rootPath, err := resolveRoot(request.Selection, m.cwd)
	if err != nil {
		return skillapp.StageInspection{}, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return skillapp.StageInspection{}, safeError(messageOpenHarnessRoot, err)
	}
	defer func() { _ = root.Close() }()
	normalized, err := filepath.Abs(rootPath)
	if err != nil {
		return skillapp.StageInspection{}, safeError(messageNormalizeRoot, err)
	}
	target, err := inspectInstallTarget(ctx, root, request.Paths.ProfileRoot)
	if err != nil {
		return skillapp.StageInspection{}, err
	}
	result := skillapp.StageInspection{
		Root:               filepath.Clean(normalized),
		MissingDirectories: append([]string(nil), target.MissingDirectories...),
		Findings:           append([]diagnostic.Diagnostic(nil), target.Findings...),
		Tree:               target.Tree,
		Receipt: skillapp.OwnershipInspection{
			Path:     string(request.Paths.ReceiptPath),
			Findings: make([]diagnostic.Diagnostic, 0),
		},
	}
	if !target.Tree.Exists || !target.Tree.Directory {
		return result, nil
	}
	receipt, err := inspectOwnershipReceipt(
		root, string(request.Paths.ReceiptPath), m.validator, result.Receipt,
	)
	if err != nil {
		return skillapp.StageInspection{}, err
	}
	result.Receipt = receipt
	return result, nil
}
