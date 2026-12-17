package filesystem

import (
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func (l *loader) loadSkills() error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	result, err := scanManifestSkillEntries(l.ctx, l.root, l.snapshot.Manifest)
	if err != nil {
		return err
	}
	l.snapshot.Skills = result.Scans
	seenFindings := make(map[diagnostic.Diagnostic]bool)
	for _, finding := range result.Findings {
		if seenFindings[finding] {
			continue
		}
		seenFindings[finding] = true
		l.snapshot.Findings = append(l.snapshot.Findings, finding)
	}
	for _, scan := range result.Scans {
		for _, finding := range scan.Findings {
			if seenFindings[finding] {
				continue
			}
			seenFindings[finding] = true
			l.snapshot.Findings = append(l.snapshot.Findings, finding)
		}
	}
	seenResources := make(map[string]bool)
	for _, markdown := range result.Generic {
		if seenResources[markdown.Path] {
			continue
		}
		seenResources[markdown.Path] = true
		l.snapshot.Resources = append(l.snapshot.Resources, check.Resource{
			Kind: check.ResourceSkillMarkdown,
			Path: markdown.Path,
			Raw:  markdown.Raw,
		})
	}
	return nil
}
