package filesystem

import (
	"os"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type manifestSnapshot struct {
	Snapshot change.Snapshot
	Manifest harness.Manifest
	Valid    bool
	Findings []diagnostic.Diagnostic
}

func readManifestSnapshot(root *os.Root, validator *schema.Validator) (manifestSnapshot, error) {
	snapshot, err := readMutationSnapshot(root, manifestName)
	if err != nil {
		return manifestSnapshot{}, err
	}
	if !snapshot.Exists {
		return manifestSnapshot{}, errRootManifest
	}
	result := manifestSnapshot{Snapshot: snapshot}
	data := snapshot.Data
	if !snapshot.Regular {
		var outcome pathOutcome
		data, outcome, err = readContained(root, manifestName)
		if err != nil {
			return manifestSnapshot{}, err
		}
		if outcome != outcomeOK {
			appendOutcomeFinding(&result.Findings, outcome, manifestName)
			return result, nil
		}
	}
	manifest, findings, err := manifestadapter.ParseManifest(data, manifestName, validator)
	if err != nil {
		return manifestSnapshot{}, safeError(messageValidateManifest, err)
	}
	result.Findings = append(result.Findings, findings...)
	if diagnostic.HasErrors(findings) {
		return result, nil
	}
	result.Manifest = manifest
	result.Valid = true
	return result, nil
}
