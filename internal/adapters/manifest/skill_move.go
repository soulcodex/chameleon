package manifest

import (
	"errors"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var errSkillMove = errors.New("manifest skill move edit changed immutable declaration fields")

// MoveEntry updates one selected declaration relocation fields through raw YAML nodes.
func (e *SkillEditor) MoveEntry(
	data []byte,
	scope harness.PortableID,
	id harness.PortableID,
	next harness.SkillEntry,
) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	originalEntry, originalIndex, ok := findManifestSkillEntry(original, scope, id)
	if !ok {
		return skillapp.ManifestEdit{}, errSkillMissing
	}
	if err := validateSkillMove(originalEntry, next); err != nil {
		return skillapp.ManifestEdit{}, err
	}
	if !skillMoveChanged(originalEntry, next) {
		return skillapp.ManifestEdit{Manifest: original}, nil
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	entries, refusal, err := navigator.entriesSequence(root, false)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	for _, item := range entries.Content {
		itemScope, itemID, identityOK := skillEntryIdentity(item)
		if !identityOK || itemScope != scope || itemID != id {
			continue
		}
		if refusal := navigator.refusal(item); refusal != nil {
			return skillEditRefusal(refusal), nil
		}
		entryNode := yaml.Resolve(item)
		if entryNode == nil || entryNode.Kind != yamlv4.MappingNode {
			return skillapp.ManifestEdit{}, errSkillManifest
		}
		refusal, err := applySkillMove(navigator, entryNode, originalEntry, next)
		if err != nil || refusal != nil {
			return skillEditRefusal(refusal), err
		}
		expected := cloneSkills(original.Locations.Skills)
		expected.Entries[originalIndex] = desiredMovedEntry(originalEntry, next)
		return e.finalize(document, original, expected)
	}
	return skillapp.ManifestEdit{}, errSkillMissing
}

func findManifestSkillEntry(manifest harness.Manifest, scope, id harness.PortableID) (harness.SkillEntry, int, bool) {
	for index, entry := range manifest.Locations.Skills.Entries {
		if entry.Scope == scope && entry.ID == id {
			return entry, index, true
		}
	}
	return harness.SkillEntry{}, -1, false
}

func validateSkillMove(original, next harness.SkillEntry) error {
	if next.ID != original.ID || next.Enabled != original.Enabled ||
		next.Scope == "" || next.Source.Kind != original.Source.Kind {
		return errSkillMove
	}
	if original.Source.Kind == harness.SkillSourceLocal {
		if next.Source != (harness.SkillSource{
			Kind: harness.SkillSourceLocal,
			Path: next.Source.Path,
		}) {
			return errSkillMove
		}
	} else if next.Source != original.Source {
		return errSkillMove
	}
	if original.Destination != nil && next.Destination == nil {
		return errSkillMove
	}
	return nil
}

func skillMoveChanged(original, next harness.SkillEntry) bool {
	if next.Scope != original.Scope {
		return true
	}
	if next.Source.Kind == harness.SkillSourceLocal && next.Source.Path != original.Source.Path {
		return true
	}
	if next.Destination != nil {
		if original.Destination == nil || *original.Destination != *next.Destination {
			return true
		}
	}
	return false
}

func applySkillMove(
	navigator skillNavigator,
	entryNode *yamlv4.Node,
	original harness.SkillEntry,
	next harness.SkillEntry,
) (*diagnostic.Diagnostic, error) {
	if next.Scope != original.Scope {
		refusal, err := setSkillStringField(navigator, entryNode, keyScope, string(next.Scope))
		if err != nil || refusal != nil {
			return refusal, err
		}
	}
	if next.Source.Kind == harness.SkillSourceLocal && next.Source.Path != original.Source.Path {
		sourceNode, found := rawMappingValue(entryNode, keySource)
		if !found {
			return nil, errSkillManifest
		}
		if refusal := navigator.refusal(sourceNode); refusal != nil {
			return refusal, nil
		}
		sourceMapping := yaml.Resolve(sourceNode)
		if sourceMapping == nil || sourceMapping.Kind != yamlv4.MappingNode {
			return nil, errSkillManifest
		}
		refusal, err := setSkillStringField(navigator, sourceMapping, keyPath, string(next.Source.Path))
		if err != nil || refusal != nil {
			return refusal, err
		}
	}
	if next.Destination != nil && skillDestinationChanged(original.Destination, *next.Destination) {
		if original.Destination == nil {
			appendMappingEntry(entryNode, keyDest, freshScalar(string(*next.Destination)))
			return nil, nil
		}
		refusal, err := setSkillStringField(navigator, entryNode, keyDest, string(*next.Destination))
		if err != nil || refusal != nil {
			return refusal, err
		}
	}
	return nil, nil
}

func skillDestinationChanged(original *harness.RelativePath, next harness.RelativePath) bool {
	return original == nil || *original != next
}

func setSkillStringField(
	navigator skillNavigator,
	mapping *yamlv4.Node,
	key string,
	value string,
) (*diagnostic.Diagnostic, error) {
	node, found := rawMappingValue(mapping, key)
	if !found {
		return nil, errSkillManifest
	}
	if refusal := navigator.refusal(node); refusal != nil {
		return refusal, nil
	}
	updated := *node
	updated.Kind = yamlv4.ScalarNode
	updated.Tag = "!!str"
	updated.Value = value
	updated.Content = nil
	updated.Alias = nil
	setMappingValue(mapping, key, &updated)
	return nil, nil
}

func desiredMovedEntry(original, next harness.SkillEntry) harness.SkillEntry {
	entry := original
	entry.Scope = next.Scope
	if next.Source.Kind == harness.SkillSourceLocal {
		entry.Source.Path = next.Source.Path
	}
	if next.Destination != nil {
		destination := *next.Destination
		entry.Destination = &destination
	}
	return entry
}
