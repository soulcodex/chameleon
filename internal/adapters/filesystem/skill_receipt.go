package filesystem

import (
	"os"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func inspectOwnershipReceipt(
	root *os.Root,
	readPath string,
	validator *schema.Validator,
	result skillapp.OwnershipInspection,
) (skillapp.OwnershipInspection, error) {
	snapshot, err := readMutationSnapshot(root, readPath)
	if err != nil {
		return skillapp.OwnershipInspection{}, err
	}
	result.Snapshot = snapshot
	if !snapshot.Exists {
		return result, nil
	}
	result.Present = true
	if !snapshot.Regular {
		result.Findings = append(result.Findings, diagnostic.NewError(
			codeOwnershipNotRegular, result.Path, diagnostic.Position{},
			messageOwnershipNotRegular, fixOwnershipNotRegular,
		))
		return result, nil
	}
	receipt, valid, findings, decodeErr := decodeOwnership(validator, snapshot.Data, result.Path)
	if decodeErr != nil {
		return skillapp.OwnershipInspection{}, safeError("validate skills ownership receipt", decodeErr)
	}
	result.Receipt = receipt
	result.Valid = valid
	result.Findings = append(result.Findings, findings...)
	return result, nil
}
