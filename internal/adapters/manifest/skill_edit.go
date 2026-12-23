package manifest

import (
	"errors"
	"reflect"
	"strconv"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeSkillManifestAlias    = "skill.manifest_alias"
	messageSkillManifestAlias = "Manifest skill edit would modify or remove a YAML alias or shared anchor target."
	fixSkillManifestAlias     = "Keep skill scope, profile and declaration nodes independent from aliased manifest nodes before retrying."
	keyScopes                 = "scopes"
	keyProfiles               = "profiles"
)

var (
	errSkillValidator = errors.New("manifest skill editor requires a schema validator")
	errSkillManifest  = errors.New("manifest skill edit requires a valid mapping manifest")
	errSkillExists    = errors.New("manifest skill edit target already exists")
	errSkillMissing   = errors.New("manifest skill edit target was not found")
	errSkillInvariant = errors.New("manifest skill edit changed unrelated manifest semantics")
)

// SkillEditor edits scope, profile and declaration intent through raw pinned YAML nodes.
type SkillEditor struct {
	validator *schema.Validator
}

// NewSkillEditor constructs a skill manifest editor bound to the embedded validator.
func NewSkillEditor(validator *schema.Validator) *SkillEditor {
	return &SkillEditor{validator: validator}
}

// AddScope adds one generic scope path without touching directories.
func (e *SkillEditor) AddScope(data []byte, id harness.PortableID, path harness.RelativePath) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	scopes, refusal, err := navigator.mappingField(root, keyScopes, true)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	if _, _, _, exists := findSkillMappingEntry(scopes, string(id)); exists {
		return skillapp.ManifestEdit{}, errSkillExists
	}
	appendMappingEntry(scopes, string(id), scopeNode(path))
	expected := cloneSkills(original.Locations.Skills)
	expected.Scopes[id] = path
	return e.finalize(document, original, expected)
}

// DeleteScope removes one generic scope mapping entry.
func (e *SkillEditor) DeleteScope(data []byte, id harness.PortableID) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	scopes, refusal, err := navigator.mappingField(root, keyScopes, false)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	keyNode, valueNode, index, exists := findSkillMappingEntry(scopes, string(id))
	if !exists {
		return skillapp.ManifestEdit{}, errSkillMissing
	}
	if refusal := navigator.entryRemovalRefusal(keyNode, valueNode); refusal != nil {
		return skillEditRefusal(refusal), nil
	}
	scopes.Content = append(scopes.Content[:index], scopes.Content[index+membershipMappingWidth:]...)
	expected := cloneSkills(original.Locations.Skills)
	delete(expected.Scopes, id)
	return e.finalize(document, original, expected)
}

// AddProfile adds one explicit profile scope composition mapping.
func (e *SkillEditor) AddProfile(data []byte, id harness.PortableID, scopes []harness.PortableID) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	profiles, refusal, err := navigator.mappingField(root, keyProfiles, true)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	if _, _, _, exists := findSkillMappingEntry(profiles, string(id)); exists {
		return skillapp.ManifestEdit{}, errSkillExists
	}
	appendMappingEntry(profiles, string(id), profileNode(scopes))
	expected := cloneSkills(original.Locations.Skills)
	expected.Profiles[id] = append([]harness.PortableID(nil), scopes...)
	return e.finalize(document, original, expected)
}

// DeleteProfile removes one profile mapping entry.
func (e *SkillEditor) DeleteProfile(data []byte, id harness.PortableID) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	profiles, refusal, err := navigator.mappingField(root, keyProfiles, false)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	keyNode, valueNode, index, exists := findSkillMappingEntry(profiles, string(id))
	if !exists {
		return skillapp.ManifestEdit{}, errSkillMissing
	}
	if refusal := navigator.entryRemovalRefusal(keyNode, valueNode); refusal != nil {
		return skillEditRefusal(refusal), nil
	}
	profiles.Content = append(profiles.Content[:index], profiles.Content[index+membershipMappingWidth:]...)
	expected := cloneSkills(original.Locations.Skills)
	delete(expected.Profiles, id)
	return e.finalize(document, original, expected)
}

// DeleteEntry removes one selected skill declaration mapping by scope and id.
func (e *SkillEditor) DeleteEntry(data []byte, scope harness.PortableID, id harness.PortableID) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	entries, refusal, err := navigator.entriesSequence(root, false)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	for index, item := range entries.Content {
		itemScope, itemID, ok := skillEntryIdentity(item)
		if !ok || itemScope != scope || itemID != id {
			continue
		}
		if refusal := subtreeAliasRefusal(item, navigator.referenced, navigator.policy()); refusal != nil {
			return skillEditRefusal(refusal), nil
		}
		entries.Content = append(entries.Content[:index], entries.Content[index+1:]...)
		expected := cloneSkills(original.Locations.Skills)
		filtered := make([]harness.SkillEntry, 0, len(expected.Entries)-1)
		for _, existing := range expected.Entries {
			if existing.Scope == scope && existing.ID == id {
				continue
			}
			filtered = append(filtered, existing)
		}
		if len(filtered) == 0 {
			filtered = nil
		}
		expected.Entries = filtered
		return e.finalize(document, original, expected)
	}
	return skillapp.ManifestEdit{}, errSkillMissing
}

// SetEntryEnabled updates only the selected declaration enabled scalar.
func (e *SkillEditor) SetEntryEnabled(
	data []byte,
	scope harness.PortableID,
	id harness.PortableID,
	enabled bool,
) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	entries, refusal, err := navigator.entriesSequence(root, false)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	for _, item := range entries.Content {
		itemScope, itemID, ok := skillEntryIdentity(item)
		if !ok || itemScope != scope || itemID != id {
			continue
		}
		if refusal := navigator.refusal(item); refusal != nil {
			return skillEditRefusal(refusal), nil
		}
		entry := yaml.Resolve(item)
		if entry == nil || entry.Kind != yamlv4.MappingNode {
			return skillapp.ManifestEdit{}, errSkillManifest
		}
		if enabledNode, found := rawMappingValue(entry, keyEnabled); found {
			if refusal := navigator.refusal(enabledNode); refusal != nil {
				return skillEditRefusal(refusal), nil
			}
			updated := *enabledNode
			updated.Kind = yamlv4.ScalarNode
			updated.Tag = yamlBoolTag
			updated.Value = strconv.FormatBool(enabled)
			updated.Content = nil
			updated.Alias = nil
			setMappingValue(entry, keyEnabled, &updated)
		} else {
			appendMappingEntry(entry, keyEnabled, freshBoolScalar(enabled))
		}
		expected := cloneSkills(original.Locations.Skills)
		for index := range expected.Entries {
			if expected.Entries[index].Scope == scope && expected.Entries[index].ID == id {
				expected.Entries[index].Enabled = enabled
				break
			}
		}
		return e.finalize(document, original, expected)
	}
	return skillapp.ManifestEdit{}, errSkillMissing
}

// AddEntry appends one local skill declaration entry mapping.
func (e *SkillEditor) AddEntry(data []byte, entry harness.SkillEntry) (skillapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, err
	}
	root := rawRoot(document)
	navigator := skillNavigator{referenced: aliasTargets(document)}
	entries, refusal, err := navigator.entriesSequence(root, true)
	if err != nil || refusal != nil {
		return skillEditRefusal(refusal), err
	}
	if len(entries.Content) == 0 {
		entries.Style &^= yamlv4.FlowStyle
	}
	entries.Content = append(entries.Content, entryNode(entry))
	expected := cloneSkills(original.Locations.Skills)
	expected.Entries = append(expected.Entries, entry)
	return e.finalize(document, original, expected)
}

func skillEditRefusal(refusal *diagnostic.Diagnostic) skillapp.ManifestEdit {
	if refusal == nil {
		return skillapp.ManifestEdit{}
	}
	return skillapp.ManifestEdit{Findings: []diagnostic.Diagnostic{*refusal}}
}

func (e *SkillEditor) parseManifest(data []byte) (*yamlv4.Node, harness.Manifest, []diagnostic.Diagnostic, error) {
	if e == nil || e.validator == nil {
		return nil, harness.Manifest{}, nil, errSkillValidator
	}
	node, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		return nil, harness.Manifest{}, parseFindings, nil
	}
	parsed, findings, err := interpretDocument(node, manifestName, e.validator)
	if err != nil {
		return nil, harness.Manifest{}, nil, err
	}
	return node, parsed, findings, nil
}

func (e *SkillEditor) finalize(document *yamlv4.Node, original harness.Manifest, expected harness.SkillLocations) (skillapp.ManifestEdit, error) {
	encoded, err := encodeDocument(document)
	if err != nil {
		return skillapp.ManifestEdit{}, err
	}
	_, proposed, findings, err := e.parseManifest(encoded)
	if err != nil {
		return skillapp.ManifestEdit{}, err
	}
	if len(findings) > 0 {
		return skillapp.ManifestEdit{Findings: findings}, nil
	}
	want := original
	want.Locations.Skills = expected
	if !reflect.DeepEqual(proposed, want) {
		return skillapp.ManifestEdit{}, errSkillInvariant
	}
	return skillapp.ManifestEdit{Data: encoded, Changed: true, Manifest: proposed}, nil
}
