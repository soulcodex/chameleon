package manifest

import (
	"errors"
	"strconv"
	"strings"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var (
	errMCPManifest = errors.New("manifest MCP edit requires a valid mapping manifest")
	errMCPMissing  = errors.New("manifest MCP sequence is absent")
	errMCPTarget   = errors.New("manifest MCP target declaration was not found")
)

const (
	codeMCPManifestAlias    = "mcp.manifest_alias"
	codeMCPImportAnchor     = "mcp.import_anchor_conflict"
	codeMCPImportAlias      = "mcp.import_alias_unresolved"
	codeMCPImportUnsafe     = "mcp.import_anchor_unsafe"
	messageMCPManifestAlias = "Manifest MCP edit would modify or remove a YAML alias or shared anchor target."
	fixMCPManifestAlias     = "Keep MCP declarations and edits independent from aliased manifest nodes before retrying."
	messageMCPImportAnchor  = "Imported MCP declaration uses a YAML anchor name already present in the manifest."
	fixMCPImportAnchor      = "Rename or remove the conflicting anchor in the imported declaration before retrying."
	messageMCPImportAlias   = "Imported MCP declaration contains an unresolved YAML alias."
	fixMCPImportAlias       = "Resolve or remove the imported alias before retrying."
	messageMCPImportUnsafe  = "Imported MCP declaration uses an anchor or alias on a value that import must edit."
	fixMCPImportUnsafe      = "Remove the anchor or alias from the edited imported field before retrying."
	yamlBoolTag             = "!!bool"
)

func freshBoolScalar(value bool) *yamlv4.Node {
	return &yamlv4.Node{Kind: yamlv4.ScalarNode, Tag: yamlBoolTag, Value: strconv.FormatBool(value)}
}

type mcpNavigator struct {
	referenced map[*yamlv4.Node]bool
}

func mcpRefusal(node *yamlv4.Node, referenced map[*yamlv4.Node]bool, code, message, fix string) *diagnostic.Diagnostic {
	if node == nil || (node.Kind != yamlv4.AliasNode && !referenced[node]) {
		return nil
	}
	pos := diagnostic.Position{Line: node.Line, Column: node.Column}
	finding := diagnostic.NewError(code, manifestName, pos, message, fix)
	return &finding
}

func (n mcpNavigator) refusal(node *yamlv4.Node) *diagnostic.Diagnostic {
	return mcpRefusal(node, n.referenced, codeMCPManifestAlias, messageMCPManifestAlias, fixMCPManifestAlias)
}

func (n mcpNavigator) serversSequence(root *yamlv4.Node, create bool) (*yamlv4.Node, *diagnostic.Diagnostic, error) {
	if refusal := n.refusal(root); refusal != nil {
		return nil, refusal, nil
	}
	if root == nil || root.Kind != yamlv4.MappingNode {
		return nil, nil, errMCPManifest
	}
	registry, found := rawMappingValue(root, "mcp")
	if found {
		if refusal := n.refusal(registry); refusal != nil {
			return nil, refusal, nil
		}
		if registry.Kind != yamlv4.MappingNode {
			return nil, nil, errMCPManifest
		}
	} else {
		if !create {
			return nil, nil, errMCPMissing
		}
		registry = freshMapping()
		appendMappingEntry(root, "mcp", registry)
	}
	servers, found := rawMappingValue(registry, "servers")
	if found {
		if refusal := n.refusal(servers); refusal != nil {
			return nil, refusal, nil
		}
		if servers.Kind != yamlv4.SequenceNode {
			return nil, nil, errMCPManifest
		}
		return servers, nil, nil
	}
	if !create {
		return nil, nil, errMCPMissing
	}
	servers = &yamlv4.Node{Kind: yamlv4.SequenceNode, Tag: "!!seq"}
	appendMappingEntry(registry, "servers", servers)
	return servers, nil, nil
}

func (n mcpNavigator) subtreeRefusal(node *yamlv4.Node) *diagnostic.Diagnostic {
	if node == nil {
		return nil
	}
	if refusal := n.refusal(node); refusal != nil {
		return refusal
	}
	for _, child := range node.Content {
		if refusal := n.subtreeRefusal(child); refusal != nil {
			return refusal
		}
	}
	return nil
}

func rawServerID(entry *yamlv4.Node) (harness.PortableID, bool) {
	node := yaml.Resolve(entry)
	if node == nil || node.Kind != yamlv4.MappingNode {
		return "", false
	}
	value, found := rawMappingValue(node, "id")
	if !found {
		return "", false
	}
	scalar, err := yaml.DecodeScalar(value)
	if err != nil || scalar.Kind != yaml.ScalarString || !harness.ValidPortableID(scalar.String) {
		return "", false
	}
	return harness.PortableID(scalar.String), true
}

func setMappingValue(mapping *yamlv4.Node, key string, value *yamlv4.Node) bool {
	if mapping == nil || mapping.Kind != yamlv4.MappingNode {
		return false
	}
	for index := 0; index+1 < len(mapping.Content); index += membershipMappingWidth {
		scalar, err := yaml.DecodeScalar(mapping.Content[index])
		if err == nil && scalar.Kind == yaml.ScalarString && scalar.String == key {
			mapping.Content[index+1] = value
			return true
		}
	}
	return false
}

func collectAnchorNames(node *yamlv4.Node, names map[string]bool, seen map[*yamlv4.Node]bool) bool {
	if node == nil {
		return true
	}
	if seen[node] {
		return true
	}
	seen[node] = true
	if node.Anchor != "" {
		names[node.Anchor] = true
	}
	if node.Kind == yamlv4.AliasNode {
		if node.Alias == nil {
			return false
		}
		return collectAnchorNames(node.Alias, names, seen)
	}
	for _, child := range node.Content {
		if !collectAnchorNames(child, names, seen) {
			return false
		}
	}
	return true
}

func cloneYAMLNode(original *yamlv4.Node, cloned map[*yamlv4.Node]*yamlv4.Node) *yamlv4.Node {
	if original == nil {
		return nil
	}
	if existing, ok := cloned[original]; ok {
		return existing
	}
	copyNode := *original
	copied := &copyNode
	cloned[original] = copied
	if original.Kind == yamlv4.AliasNode {
		copied.Alias = cloneYAMLNode(original.Alias, cloned)
		return copied
	}
	copied.Content = nil
	for _, child := range original.Content {
		copied.Content = append(copied.Content, cloneYAMLNode(child, cloned))
	}
	return copied
}

func withoutSchemaHint(comment string) string {
	if !strings.Contains(comment, "yaml-language-server:") {
		return comment
	}
	kept := make([]string, 0)
	for _, line := range strings.Split(comment, "\n") {
		if strings.Contains(line, "yaml-language-server:") {
			continue
		}
		kept = append(kept, line)
	}
	return strings.TrimSpace(strings.Join(kept, "\n"))
}

func stripSchemaHintComments(node *yamlv4.Node, seen map[*yamlv4.Node]bool) {
	if node == nil || seen[node] {
		return
	}
	seen[node] = true
	node.HeadComment = withoutSchemaHint(node.HeadComment)
	node.LineComment = withoutSchemaHint(node.LineComment)
	node.FootComment = withoutSchemaHint(node.FootComment)
	if node.Kind == yamlv4.AliasNode {
		stripSchemaHintComments(node.Alias, seen)
		return
	}
	for _, child := range node.Content {
		stripSchemaHintComments(child, seen)
	}
}

func importMutationRefusal(node *yamlv4.Node, referenced map[*yamlv4.Node]bool) *diagnostic.Diagnostic {
	if node == nil {
		return nil
	}
	if node.Kind == yamlv4.AliasNode || referenced[node] {
		pos := diagnostic.Position{Line: node.Line, Column: node.Column}
		finding := diagnostic.NewError(codeMCPImportUnsafe, manifestName, pos, messageMCPImportUnsafe, fixMCPImportUnsafe)
		return &finding
	}
	return nil
}
