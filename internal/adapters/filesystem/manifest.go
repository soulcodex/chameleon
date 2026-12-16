package filesystem

import (
	"github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func (l *loader) loadManifest() error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	data, outcome, err := readContained(l.root, manifestName)
	if outcome != outcomeOK {
		if outcome == outcomeFatal {
			return err
		}
		if outcome == outcomeMissing {
			return errRootManifest
		}
		return l.recordOutcome(outcome, manifestName, err)
	}
	node, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		l.snapshot.Findings = append(l.snapshot.Findings, parseFindings...)
		return nil
	}
	projection, projectionFindings := yaml.ProjectJSON(node, manifestName)
	if len(projectionFindings) > 0 {
		l.snapshot.Findings = append(l.snapshot.Findings, projectionFindings...)
		return nil
	}
	domainManifest, findings, err := manifest.Parse(projection, manifestName, l.validator)
	if err != nil {
		return safeError("validate manifest", err)
	}
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	if hasError(findings) {
		return nil
	}
	l.snapshot.Manifest = domainManifest
	l.snapshot.ManifestValid = true
	return nil
}

func hasError(findings []diagnostic.Diagnostic) bool {
	for _, finding := range findings {
		if finding.Severity == diagnostic.Error {
			return true
		}
	}
	return false
}
