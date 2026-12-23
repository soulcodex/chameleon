package harness

import "github.com/soulcodex/chameleon/internal/domain/diagnostic"

// IntegrationMode selects how explicit apply materializes native payload files.
type IntegrationMode string

// Supported integration modes.
const (
	IntegrationSymlink IntegrationMode = "symlink"
	IntegrationCopy    IntegrationMode = "copy"
)

// IntegrationPolicy is the top-level manifest integration selection.
type IntegrationPolicy struct {
	Mode IntegrationMode
}

// Valid reports whether mode is one of the supported integration modes.
func (m IntegrationMode) Valid() bool {
	return m == IntegrationSymlink || m == IntegrationCopy
}

const (
	codeIntegrationMode = "integration.invalid_mode"
	messageIntegration  = "Manifest integration mode must be symlink or copy."
	fixIntegration      = "Set integration.mode to symlink or copy."
)

func validateIntegration(policy IntegrationPolicy) []diagnostic.Diagnostic {
	if policy.Mode.Valid() {
		return nil
	}
	return []diagnostic.Diagnostic{diagnostic.NewError(
		codeIntegrationMode, ManifestFileName, diagnostic.Position{}, messageIntegration, fixIntegration,
	)}
}
