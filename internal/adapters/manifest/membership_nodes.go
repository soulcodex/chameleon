package manifest

import (
	"errors"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	membershipMappingWidth = 2
	yamlSequenceTag        = "!!seq"
)

var (
	errMembershipManifest  = errors.New("manifest membership edit requires a valid mapping manifest")
	errMembershipMissing   = errors.New("manifest membership removal target was not found")
	errMembershipValidator = errors.New("manifest membership editor requires a schema validator")
	errMembershipCategory  = errors.New("manifest membership edit requires a supported category")
)

type membershipCategory struct {
	locationKey  string
	aliasCode    string
	aliasMessage string
	aliasFix     string
}

func membershipCategoryFor(category source.Category) (membershipCategory, bool) {
	switch category {
	case source.CategoryRules:
		return membershipCategory{
			locationKey:  "rules",
			aliasCode:    "rule.membership_alias",
			aliasMessage: "Manifest rule membership edit would modify or remove a YAML alias or shared anchor target.",
			aliasFix:     "Keep rule membership nodes independent from aliased manifest nodes before retrying.",
		}, true
	case source.CategoryAgents:
		return membershipCategory{
			locationKey:  "agents",
			aliasCode:    "agent.membership_alias",
			aliasMessage: "Manifest agent membership edit would modify or remove a YAML alias or shared anchor target.",
			aliasFix:     "Keep agent membership nodes independent from aliased manifest nodes before retrying.",
		}, true
	default:
		return membershipCategory{}, false
	}
}

func rawRoot(document *yamlv4.Node) *yamlv4.Node {
	if document == nil {
		return nil
	}
	node := document
	if node.Kind == yamlv4.StreamNode {
		if len(node.Content) == 0 {
			return nil
		}
		node = node.Content[0]
	}
	if node.Kind == yamlv4.DocumentNode {
		if len(node.Content) == 0 {
			return nil
		}
		return node.Content[0]
	}
	return node
}

func aliasTargets(document *yamlv4.Node) map[*yamlv4.Node]bool {
	targets := make(map[*yamlv4.Node]bool)
	seen := make(map[*yamlv4.Node]bool)
	var walk func(*yamlv4.Node)
	walk = func(node *yamlv4.Node) {
		if node == nil || seen[node] {
			return
		}
		seen[node] = true
		if node.Kind == yamlv4.AliasNode {
			if node.Alias != nil {
				targets[node.Alias] = true
			}
			return
		}
		for _, child := range node.Content {
			walk(child)
		}
	}
	walk(document)
	return targets
}

func rawMappingValue(mapping *yamlv4.Node, key string) (*yamlv4.Node, bool) {
	if mapping == nil || mapping.Kind != yamlv4.MappingNode {
		return nil, false
	}
	for index := 0; index+1 < len(mapping.Content); index += membershipMappingWidth {
		scalar, err := yaml.DecodeScalar(mapping.Content[index])
		if err == nil && scalar.Kind == yaml.ScalarString && scalar.String == key {
			return mapping.Content[index+1], true
		}
	}
	return nil, false
}

func freshScalar(value string) *yamlv4.Node {
	return &yamlv4.Node{Kind: yamlv4.ScalarNode, Tag: "!!str", Value: value}
}

func freshMapping() *yamlv4.Node {
	return &yamlv4.Node{Kind: yamlv4.MappingNode, Tag: "!!map"}
}

func freshEntry(path harness.RelativePath) *yamlv4.Node {
	return &yamlv4.Node{
		Kind: yamlv4.MappingNode,
		Tag:  "!!map",
		Content: []*yamlv4.Node{
			freshScalar(keyPath),
			freshScalar(string(path)),
		},
	}
}

func appendMappingEntry(mapping *yamlv4.Node, key string, value *yamlv4.Node) {
	mapping.Content = append(mapping.Content, freshScalar(key), value)
}

type aliasRefusalPolicy struct {
	code    string
	message string
	fix     string
}

func aliasTargetRefusal(node *yamlv4.Node, referenced map[*yamlv4.Node]bool, policy aliasRefusalPolicy) *diagnostic.Diagnostic {
	if node == nil || (node.Kind != yamlv4.AliasNode && !referenced[node]) {
		return nil
	}
	pos := diagnostic.Position{Line: node.Line, Column: node.Column}
	finding := diagnostic.NewError(policy.code, manifestName, pos, policy.message, policy.fix)
	return &finding
}

func subtreeAliasRefusal(node *yamlv4.Node, referenced map[*yamlv4.Node]bool, policy aliasRefusalPolicy) *diagnostic.Diagnostic {
	if node == nil {
		return nil
	}
	if refusal := aliasTargetRefusal(node, referenced, policy); refusal != nil {
		return refusal
	}
	for _, child := range node.Content {
		if refusal := subtreeAliasRefusal(child, referenced, policy); refusal != nil {
			return refusal
		}
	}
	return nil
}

type membershipNavigator struct {
	referenced map[*yamlv4.Node]bool
	category   membershipCategory
}

func (n membershipNavigator) policy() aliasRefusalPolicy {
	return aliasRefusalPolicy{
		code:    n.category.aliasCode,
		message: n.category.aliasMessage,
		fix:     n.category.aliasFix,
	}
}

func (n membershipNavigator) refusal(node *yamlv4.Node) *diagnostic.Diagnostic {
	return aliasTargetRefusal(node, n.referenced, n.policy())
}

func (n membershipNavigator) entriesSequence(root *yamlv4.Node, create bool) (*yamlv4.Node, *diagnostic.Diagnostic, error) {
	if refusal := n.refusal(root); refusal != nil {
		return nil, refusal, nil
	}
	if root == nil || root.Kind != yamlv4.MappingNode {
		return nil, nil, errMembershipManifest
	}
	locations, found := rawMappingValue(root, "locations")
	if found {
		if refusal := n.refusal(locations); refusal != nil {
			return nil, refusal, nil
		}
		if locations.Kind != yamlv4.MappingNode {
			return nil, nil, errMembershipManifest
		}
	} else {
		if !create {
			return nil, nil, errMembershipMissing
		}
		locations = freshMapping()
		appendMappingEntry(root, "locations", locations)
	}
	categoryMapping, found := rawMappingValue(locations, n.category.locationKey)
	if found {
		if refusal := n.refusal(categoryMapping); refusal != nil {
			return nil, refusal, nil
		}
		if categoryMapping.Kind != yamlv4.MappingNode {
			return nil, nil, errMembershipManifest
		}
	} else {
		if !create {
			return nil, nil, errMembershipMissing
		}
		categoryMapping = freshMapping()
		appendMappingEntry(locations, n.category.locationKey, categoryMapping)
	}
	entries, found := rawMappingValue(categoryMapping, "entries")
	if found {
		if refusal := n.refusal(entries); refusal != nil {
			return nil, refusal, nil
		}
		if entries.Kind != yamlv4.SequenceNode {
			return nil, nil, errMembershipManifest
		}
		return entries, nil, nil
	}
	if !create {
		return nil, nil, errMembershipMissing
	}
	entries = &yamlv4.Node{Kind: yamlv4.SequenceNode, Tag: yamlSequenceTag}
	appendMappingEntry(categoryMapping, "entries", entries)
	return entries, nil, nil
}

func (n membershipNavigator) removalRefusal(entry *yamlv4.Node) *diagnostic.Diagnostic {
	return subtreeAliasRefusal(entry, n.referenced, n.policy())
}

func rawEntryPath(entry *yamlv4.Node) (harness.RelativePath, bool) {
	node := entry
	if node != nil && node.Kind == yamlv4.AliasNode {
		node = yaml.Resolve(node)
	}
	if node == nil || node.Kind != yamlv4.MappingNode {
		return "", false
	}
	value, found := rawMappingValue(node, keyPath)
	if !found {
		return "", false
	}
	scalar, err := yaml.DecodeScalar(value)
	if err != nil || scalar.Kind != yaml.ScalarString {
		return "", false
	}
	return harness.RelativePath(scalar.String), true
}
