package manifest

import (
	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	keyLocations  = "locations"
	keySkills     = "skills"
	keyEntries    = "entries"
	keyPath       = "path"
	keyID         = "id"
	keyScope      = "scope"
	keySource     = "source"
	keyType       = "type"
	keyDest       = "destination"
	keyRepository = "repository"
	keySkillPath  = "skill_path"
	keyRef        = "ref"
	keyTokenEnv   = "token_env"
)

type skillNavigator struct {
	referenced map[*yamlv4.Node]bool
}

func (n skillNavigator) policy() aliasRefusalPolicy {
	return aliasRefusalPolicy{
		code:    codeSkillManifestAlias,
		message: messageSkillManifestAlias,
		fix:     fixSkillManifestAlias,
	}
}

func (n skillNavigator) refusal(node *yamlv4.Node) *diagnostic.Diagnostic {
	return aliasTargetRefusal(node, n.referenced, n.policy())
}

func (n skillNavigator) entryRemovalRefusal(keyNode, valueNode *yamlv4.Node) *diagnostic.Diagnostic {
	if refusal := n.refusal(keyNode); refusal != nil {
		return refusal
	}
	return subtreeAliasRefusal(valueNode, n.referenced, n.policy())
}

func (n skillNavigator) skillsMapping(root *yamlv4.Node, create bool) (*yamlv4.Node, *diagnostic.Diagnostic, error) {
	if refusal := n.refusal(root); refusal != nil {
		return nil, refusal, nil
	}
	if root == nil || root.Kind != yamlv4.MappingNode {
		return nil, nil, errSkillManifest
	}
	locations, refusal, err := n.childMapping(root, keyLocations, create)
	if err != nil || refusal != nil {
		return nil, refusal, err
	}
	return n.childMapping(locations, keySkills, create)
}

func (n skillNavigator) childMapping(parent *yamlv4.Node, key string, create bool) (*yamlv4.Node, *diagnostic.Diagnostic, error) {
	child, found := rawMappingValue(parent, key)
	if found {
		if refusal := n.refusal(child); refusal != nil {
			return nil, refusal, nil
		}
		if child.Kind != yamlv4.MappingNode {
			return nil, nil, errSkillManifest
		}
		return child, nil, nil
	}
	if !create {
		return nil, nil, errSkillMissing
	}
	child = freshMapping()
	appendMappingEntry(parent, key, child)
	return child, nil, nil
}

func (n skillNavigator) mappingField(root *yamlv4.Node, field string, create bool) (*yamlv4.Node, *diagnostic.Diagnostic, error) {
	skills, refusal, err := n.skillsMapping(root, create)
	if err != nil || refusal != nil {
		return nil, refusal, err
	}
	return n.childMapping(skills, field, create)
}

func (n skillNavigator) entriesSequence(root *yamlv4.Node, create bool) (*yamlv4.Node, *diagnostic.Diagnostic, error) {
	skills, refusal, err := n.skillsMapping(root, create)
	if err != nil || refusal != nil {
		return nil, refusal, err
	}
	entries, found := rawMappingValue(skills, keyEntries)
	if found {
		if refusal := n.refusal(entries); refusal != nil {
			return nil, refusal, nil
		}
		if entries.Kind != yamlv4.SequenceNode {
			return nil, nil, errSkillManifest
		}
		return entries, nil, nil
	}
	if !create {
		return nil, nil, errSkillMissing
	}
	entries = &yamlv4.Node{Kind: yamlv4.SequenceNode, Tag: yamlSequenceTag}
	appendMappingEntry(skills, keyEntries, entries)
	return entries, nil, nil
}

func skillEntryIdentity(node *yamlv4.Node) (harness.PortableID, harness.PortableID, bool) {
	identity := node
	if identity != nil && identity.Kind == yamlv4.AliasNode {
		identity = yaml.Resolve(identity)
	}
	if identity == nil || identity.Kind != yamlv4.MappingNode {
		return "", "", false
	}
	idNode, idFound := rawMappingValue(identity, keyID)
	scopeNode, scopeFound := rawMappingValue(identity, keyScope)
	if !idFound || !scopeFound {
		return "", "", false
	}
	idScalar, idErr := yaml.DecodeScalar(idNode)
	scopeScalar, scopeErr := yaml.DecodeScalar(scopeNode)
	if idErr != nil || scopeErr != nil || idScalar.Kind != yaml.ScalarString || scopeScalar.Kind != yaml.ScalarString {
		return "", "", false
	}
	return harness.PortableID(scopeScalar.String), harness.PortableID(idScalar.String), true
}

func findSkillMappingEntry(mapping *yamlv4.Node, id string) (*yamlv4.Node, *yamlv4.Node, int, bool) {
	if mapping == nil || mapping.Kind != yamlv4.MappingNode {
		return nil, nil, 0, false
	}
	for index := 0; index+1 < len(mapping.Content); index += membershipMappingWidth {
		scalar, err := yaml.DecodeScalar(mapping.Content[index])
		if err == nil && scalar.Kind == yaml.ScalarString && scalar.String == id {
			return mapping.Content[index], mapping.Content[index+1], index, true
		}
	}
	return nil, nil, 0, false
}

func scopeNode(path harness.RelativePath) *yamlv4.Node {
	mapping := freshMapping()
	appendMappingEntry(mapping, keyPath, freshScalar(string(path)))
	return mapping
}

func profileNode(scopes []harness.PortableID) *yamlv4.Node {
	mapping := freshMapping()
	sequence := &yamlv4.Node{Kind: yamlv4.SequenceNode, Tag: yamlSequenceTag}
	for _, scope := range scopes {
		sequence.Content = append(sequence.Content, freshScalar(string(scope)))
	}
	appendMappingEntry(mapping, keyScopes, sequence)
	return mapping
}

func entryNode(entry harness.SkillEntry) *yamlv4.Node {
	mapping := freshMapping()
	appendMappingEntry(mapping, keyID, freshScalar(string(entry.ID)))
	appendMappingEntry(mapping, keyScope, freshScalar(string(entry.Scope)))
	appendMappingEntry(mapping, keyEnabled, freshBoolScalar(entry.Enabled))
	if entry.Destination != nil {
		appendMappingEntry(mapping, keyDest, freshScalar(string(*entry.Destination)))
	}
	source := freshMapping()
	appendMappingEntry(source, keyType, freshScalar(string(entry.Source.Kind)))
	switch entry.Source.Kind {
	case harness.SkillSourceGit:
		appendMappingEntry(source, keyRepository, freshScalar(entry.Source.Repository))
		appendMappingEntry(source, keySkillPath, freshScalar(string(entry.Source.SkillPath)))
		if entry.Source.Ref != "" {
			appendMappingEntry(source, keyRef, freshScalar(entry.Source.Ref))
		}
		if entry.Source.TokenEnv != "" {
			appendMappingEntry(source, keyTokenEnv, freshScalar(entry.Source.TokenEnv))
		}
	default:
		appendMappingEntry(source, keyPath, freshScalar(string(entry.Source.Path)))
	}
	appendMappingEntry(mapping, keySource, source)
	return mapping
}

func cloneSkills(skills harness.SkillLocations) harness.SkillLocations {
	result := skills
	result.Scopes = make(map[harness.PortableID]harness.RelativePath, len(skills.Scopes))
	for id, path := range skills.Scopes {
		result.Scopes[id] = path
	}
	result.Profiles = make(map[harness.PortableID][]harness.PortableID, len(skills.Profiles))
	for id, scopes := range skills.Profiles {
		result.Profiles[id] = append([]harness.PortableID(nil), scopes...)
	}
	result.Entries = append([]harness.SkillEntry(nil), skills.Entries...)
	return result
}
