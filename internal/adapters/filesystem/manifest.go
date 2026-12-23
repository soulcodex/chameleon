package filesystem

import (
	"github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func (l *loader) loadManifest() error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	data, outcome, err := readContained(l.root, manifestName)
	if outcome != outcomeOK {
		if outcome == outcomeMissing {
			return errRootManifest
		}
		return l.recordOutcome(outcome, manifestName, err)
	}
	domainManifest, findings, err := manifest.ParseManifest(data, manifestName, l.validator)
	if err != nil {
		return safeError(messageValidateManifest, err)
	}
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	if diagnostic.HasErrors(findings) {
		return nil
	}
	states, err := mcpDirectoryStates(l.ctx, l.root, domainManifest)
	if err != nil {
		return err
	}
	l.snapshot.Manifest = domainManifest
	l.snapshot.MCPDirectoryStates = states
	l.snapshot.ManifestValid = true
	return nil
}
