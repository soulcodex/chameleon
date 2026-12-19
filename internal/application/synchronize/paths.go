package synchronize

import (
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	// AdapterOpenCode is the sole supported M1 native adapter identifier.
	AdapterOpenCode = "opencode"

	stageContainerName   = "staging"
	stageReceiptFileName = ".chameleon-staging.json"
)

// StagePath resolves the owned native staging root once from the configured state folder.
func StagePath(state harness.Folder) harness.ResourcePath {
	return harness.ResolveResource(state, harness.RelativePath(stageContainerName+"/"+AdapterOpenCode))
}

// StageReceiptPath resolves the private stage ownership receipt path.
func StageReceiptPath(state harness.Folder) harness.ResourcePath {
	return harness.ResourcePath(string(StagePath(state)) + "/" + stageReceiptFileName)
}
