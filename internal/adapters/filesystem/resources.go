package filesystem

import (
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	lockFileName   = harness.LockFileName
	agentsRootName = harness.AgentsFileName
	routerRootName = harness.RouterFileName
)

func (l *loader) loadCategories() error {
	locations := l.snapshot.Manifest.Locations
	if err := l.loadConceptCategory(check.ResourceRule, locations.Rules.Folder, locations.Rules.Entries); err != nil {
		return err
	}
	if err := l.loadConceptCategory(check.ResourceAgent, locations.Agents.Folder, locations.Agents.Entries); err != nil {
		return err
	}
	if err := l.loadAdapters(); err != nil {
		return err
	}
	return l.checkStateLocation()
}

func (l *loader) checkStateLocation() error {
	root, _, findings, err := openCategory(l.root, l.snapshot.Manifest.Locations.State)
	if err != nil {
		return err
	}
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	if root != nil {
		_ = root.Close()
	}
	return nil
}

func (l *loader) loadConceptCategory(kind check.ResourceKind, folder harness.Folder, entries []harness.RelativePath) error {
	root, state, findings, err := openCategory(l.root, folder)
	if err != nil {
		return err
	}
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	if root != nil {
		defer func() { _ = root.Close() }()
	}
	if state == categoryInvalid {
		return nil
	}
	for _, entry := range entries {
		if err := l.ctx.Err(); err != nil {
			return err
		}
		harnessPath := string(harness.ResolveResource(folder, entry))
		if state == categoryAbsent {
			appendOutcomeFinding(&l.snapshot.Findings, outcomeMissing, harnessPath)
			continue
		}
		data, outcome, err := readContained(root, string(entry))
		if outcome != outcomeOK {
			if err := l.recordOutcome(outcome, harnessPath, err); err != nil {
				return err
			}
			continue
		}
		l.addMarkdownResource(kind, harnessPath, data)
	}
	return nil
}

func (l *loader) addMarkdownResource(kind check.ResourceKind, path string, data []byte) {
	document, findings := markdown.Parse(data, path)
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	l.snapshot.Resources = append(l.snapshot.Resources, check.Resource{
		Kind:     kind,
		Path:     path,
		Raw:      data,
		Document: &document,
	})
}

func (l *loader) loadAdapters() error {
	location := l.snapshot.Manifest.Locations.Adapters
	root, state, findings, err := openCategory(l.root, location.Folder)
	if err != nil {
		return err
	}
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	if root != nil {
		defer func() { _ = root.Close() }()
	}
	if state == categoryInvalid {
		return nil
	}
	for _, entry := range location.Entries {
		if err := l.ctx.Err(); err != nil {
			return err
		}
		harnessPath := string(harness.ResolveResource(location.Folder, entry.Path))
		if state == categoryAbsent {
			appendOutcomeFinding(&l.snapshot.Findings, outcomeMissing, harnessPath)
			continue
		}
		data, outcome, err := readContained(root, string(entry.Path))
		if outcome != outcomeOK {
			if err := l.recordOutcome(outcome, harnessPath, err); err != nil {
				return err
			}
			continue
		}
		l.snapshot.Resources = append(l.snapshot.Resources, check.Resource{
			Kind: check.ResourceAdapterSettings,
			Path: harnessPath,
			Raw:  data,
		})
	}
	return nil
}

func (l *loader) loadRootDocuments() error {
	for _, name := range []string{agentsRootName, routerRootName} {
		if err := l.ctx.Err(); err != nil {
			return err
		}
		data, outcome, err := readContained(l.root, name)
		if outcome == outcomeMissing {
			continue
		}
		if outcome != outcomeOK {
			if err := l.recordOutcome(outcome, name, err); err != nil {
				return err
			}
			continue
		}
		l.addMarkdownResource(check.ResourceRootMarkdown, name, data)
	}
	return nil
}

func (l *loader) loadLock() error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	data, outcome, err := readContained(l.root, lockFileName)
	if outcome == outcomeMissing {
		l.snapshot.Lock = skilldomain.LockState{Present: false}
		return nil
	}
	if outcome != outcomeOK {
		l.snapshot.Lock = skilldomain.LockState{Present: true}
		return l.recordOutcome(outcome, lockFileName, err)
	}
	lock, valid, findings, decodeErr := manifestadapter.DecodeLock(l.validator, data, lockFileName)
	if decodeErr != nil {
		return safeError("validate skills lock", decodeErr)
	}
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	l.snapshot.Lock = skilldomain.LockState{Present: true, Valid: valid, Lock: lock}
	return nil
}
