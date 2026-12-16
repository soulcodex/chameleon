package filesystem

import (
	"errors"
	"fmt"

	jsonadapter "github.com/soulcodex/chameleon/internal/adapters/json"
	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	lockFileName        = "chameleon.skills.lock.json"
	agentsRootName      = "AGENTS.md"
	routerRootName      = "ROUTER.md"
	codeLockDuplicate   = "lock.duplicate_key"
	codeLockInvalidJSON = "lock.invalid_json"
	codeLockSchema      = "lock.schema_invalid"
	messageLockDup      = "Skills lock contains a duplicate JSON object key."
	messageLockJSON     = "Skills lock is not valid JSON."
	messageLockSchema   = "Skills lock violates the embedded JSON Schema constraint %s."
	fixLockDuplicate    = "Keep one key for each lock object field."
	fixLockJSON         = "Store chameleon.skills.lock.json as one strict UTF-8 JSON document."
	fixLockSchema       = "Update chameleon.skills.lock.json to satisfy schemas/skills-lock.schema.json."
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
	root, _, err := l.openCategory(l.snapshot.Manifest.Locations.State)
	if err != nil {
		return err
	}
	if root != nil {
		_ = root.Close()
	}
	return nil
}

func (l *loader) loadConceptCategory(kind check.ResourceKind, folder harness.Folder, entries []harness.RelativePath) error {
	root, state, err := l.openCategory(folder)
	if err != nil {
		return err
	}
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
			l.addError(codeResourceMissing, harnessPath, messageMissing, fixMissing)
			continue
		}
		data, outcome, err := readContained(root, string(entry))
		if outcome != outcomeOK {
			if outcome == outcomeFatal {
				return err
			}
			if err := l.recordOutcome(outcome, harnessPath, err); err != nil {
				return err
			}
			continue
		}
		document, findings := markdown.Parse(data, harnessPath)
		l.snapshot.Findings = append(l.snapshot.Findings, findings...)
		l.snapshot.Resources = append(l.snapshot.Resources, check.Resource{
			Kind:     kind,
			Path:     harnessPath,
			Raw:      data,
			Document: &document,
		})
	}
	return nil
}

func (l *loader) loadAdapters() error {
	location := l.snapshot.Manifest.Locations.Adapters
	root, state, err := l.openCategory(location.Folder)
	if err != nil {
		return err
	}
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
			l.addError(codeResourceMissing, harnessPath, messageMissing, fixMissing)
			continue
		}
		data, outcome, err := readContained(root, string(entry.Path))
		if outcome != outcomeOK {
			if outcome == outcomeFatal {
				return err
			}
			if err := l.recordOutcome(outcome, harnessPath, err); err != nil {
				return err
			}
			continue
		}
		l.snapshot.Resources = append(l.snapshot.Resources, check.Resource{
			Kind:      check.ResourceAdapterSettings,
			Path:      harnessPath,
			Raw:       data,
			AdapterID: string(entry.ID),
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
			if outcome == outcomeFatal {
				return err
			}
			if err := l.recordOutcome(outcome, name, err); err != nil {
				return err
			}
			continue
		}
		document, findings := markdown.Parse(data, name)
		l.snapshot.Findings = append(l.snapshot.Findings, findings...)
		l.snapshot.Resources = append(l.snapshot.Resources, check.Resource{
			Kind:     check.ResourceRootMarkdown,
			Path:     name,
			Raw:      data,
			Document: &document,
		})
	}
	return nil
}

func (l *loader) loadLock() error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	data, outcome, err := readContained(l.root, lockFileName)
	if outcome == outcomeMissing {
		return nil
	}
	if outcome != outcomeOK {
		if outcome == outcomeFatal {
			return err
		}
		return l.recordOutcome(outcome, lockFileName, err)
	}
	value, decodeErr := jsonadapter.Decode(data)
	if errors.Is(decodeErr, jsonadapter.ErrDuplicateKey) {
		l.addError(codeLockDuplicate, lockFileName, messageLockDup, fixLockDuplicate)
		return nil
	}
	if decodeErr != nil {
		l.addError(codeLockInvalidJSON, lockFileName, messageLockJSON, fixLockJSON)
		return nil
	}
	issues, err := l.validator.ValidateLock(value)
	if err != nil {
		return safeError("validate skills lock", err)
	}
	for _, issue := range issues {
		l.addFinding(diagnostic.NewError(
			codeLockSchema, lockFileName, diagnostic.Position{},
			fmt.Sprintf(messageLockSchema, issue.Keyword), fixLockSchema,
		))
	}
	return nil
}
