package manifest

import (
	"errors"
	"reflect"
	"strconv"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	mcpapp "github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var (
	errMCPValidator   = errors.New("manifest MCP editor requires a schema validator")
	errMCPImportShape = errors.New("imported MCP declaration requires a mapping object")
	errMCPInvariant   = errors.New("manifest MCP edit changed unrelated manifest semantics")
)

// MCPEditor edits root mcp.servers declarations through raw pinned YAML nodes.
type MCPEditor struct {
	validator *schema.Validator
}

// NewMCPEditor constructs an MCP manifest editor bound to the embedded validator.
func NewMCPEditor(validator *schema.Validator) *MCPEditor {
	return &MCPEditor{validator: validator}
}

// AddServer appends one validated import at the end of mcp.servers with effective enabled false.
func (e *MCPEditor) AddServer(data, imported []byte, importPath string, server harness.MCPServer) (mcpapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return mcpapp.ManifestEdit{Findings: findings}, err
	}
	root := yaml.Resolve(rawRoot(document))
	if root == nil || root.Kind != yamlv4.MappingNode {
		return mcpapp.ManifestEdit{}, errMCPManifest
	}
	navigator := mcpNavigator{referenced: aliasTargets(document)}
	servers, refusal, err := navigator.serversSequence(root, true)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	if refusal != nil {
		return mcpapp.ManifestEdit{Findings: []diagnostic.Diagnostic{*refusal}}, nil
	}
	cloned, importFindings, err := prepareImport(imported, importPath, root, server.ID)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	if len(importFindings) > 0 {
		return mcpapp.ManifestEdit{Findings: importFindings}, nil
	}
	if len(servers.Content) == 0 {
		servers.Style &^= yamlv4.FlowStyle
	}
	servers.Content = append(servers.Content, cloned)
	expected := make([]harness.MCPServer, 0, len(original.MCP.Servers)+1)
	expected = append(expected, original.MCP.Servers...)
	expected = append(expected, server)
	return e.finalize(document, original, expected)
}

// RemoveServer removes exactly the declaration selected by portable id.
func (e *MCPEditor) RemoveServer(data []byte, id harness.PortableID) (mcpapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return mcpapp.ManifestEdit{Findings: findings}, err
	}
	root := yaml.Resolve(rawRoot(document))
	if root == nil || root.Kind != yamlv4.MappingNode {
		return mcpapp.ManifestEdit{}, errMCPManifest
	}
	navigator := mcpNavigator{referenced: aliasTargets(document)}
	servers, refusal, err := navigator.serversSequence(root, false)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	if refusal != nil {
		return mcpapp.ManifestEdit{Findings: []diagnostic.Diagnostic{*refusal}}, nil
	}
	index, err := findServerIndex(servers, id)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	if refusal := navigator.subtreeRefusal(servers.Content[index]); refusal != nil {
		return mcpapp.ManifestEdit{Findings: []diagnostic.Diagnostic{*refusal}}, nil
	}
	servers.Content = append(servers.Content[:index], servers.Content[index+1:]...)
	expected := make([]harness.MCPServer, 0, len(original.MCP.Servers)-1)
	for _, server := range original.MCP.Servers {
		if server.ID != id {
			expected = append(expected, server)
		}
	}
	return e.finalize(document, original, expected)
}

// SetServerEnabled updates only the selected declaration enabled scalar.
func (e *MCPEditor) SetServerEnabled(data []byte, id harness.PortableID, enabled bool) (mcpapp.ManifestEdit, error) {
	document, original, findings, err := e.parseManifest(data)
	if err != nil || len(findings) > 0 {
		return mcpapp.ManifestEdit{Findings: findings}, err
	}
	root := yaml.Resolve(rawRoot(document))
	if root == nil || root.Kind != yamlv4.MappingNode {
		return mcpapp.ManifestEdit{}, errMCPManifest
	}
	navigator := mcpNavigator{referenced: aliasTargets(document)}
	servers, refusal, err := navigator.serversSequence(root, false)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	if refusal != nil {
		return mcpapp.ManifestEdit{Findings: []diagnostic.Diagnostic{*refusal}}, nil
	}
	index, err := findServerIndex(servers, id)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	item := servers.Content[index]
	if refusal := navigator.refusal(item); refusal != nil {
		return mcpapp.ManifestEdit{Findings: []diagnostic.Diagnostic{*refusal}}, nil
	}
	entry := yaml.Resolve(item)
	if entry == nil || entry.Kind != yamlv4.MappingNode {
		return mcpapp.ManifestEdit{}, errMCPManifest
	}
	if enabledNode, found := rawMappingValue(entry, keyEnabled); found {
		if refusal := navigator.refusal(enabledNode); refusal != nil {
			return mcpapp.ManifestEdit{Findings: []diagnostic.Diagnostic{*refusal}}, nil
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
	expected := make([]harness.MCPServer, len(original.MCP.Servers))
	copy(expected, original.MCP.Servers)
	for index := range expected {
		if expected[index].ID == id {
			expected[index].Enabled = enabled
			break
		}
	}
	return e.finalize(document, original, expected)
}

func (e *MCPEditor) parseManifest(data []byte) (*yamlv4.Node, harness.Manifest, []diagnostic.Diagnostic, error) {
	if e == nil || e.validator == nil {
		return nil, harness.Manifest{}, nil, errMCPValidator
	}
	node, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		return nil, harness.Manifest{}, parseFindings, nil
	}
	projection, projectionFindings := yaml.ProjectJSON(node, manifestName)
	if len(projectionFindings) > 0 {
		return node, harness.Manifest{}, projectionFindings, nil
	}
	parsed, findings, err := Parse(projection, manifestName, e.validator)
	if err != nil {
		return nil, harness.Manifest{}, nil, err
	}
	return node, parsed, findings, nil
}

func (e *MCPEditor) finalize(document *yamlv4.Node, original harness.Manifest, expected []harness.MCPServer) (mcpapp.ManifestEdit, error) {
	encoded, err := encodeDocument(document)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	_, proposed, findings, err := e.parseManifest(encoded)
	if err != nil {
		return mcpapp.ManifestEdit{}, err
	}
	if len(findings) > 0 {
		return mcpapp.ManifestEdit{Findings: findings}, nil
	}
	if !sameOutsideMCP(original, proposed) || !reflect.DeepEqual(proposed.MCP.Servers, expected) {
		return mcpapp.ManifestEdit{}, errMCPInvariant
	}
	return mcpapp.ManifestEdit{Data: encoded, Changed: true, Manifest: proposed}, nil
}

func sameOutsideMCP(left, right harness.Manifest) bool {
	return reflect.DeepEqual(left.Markdown, right.Markdown) &&
		left.Router == right.Router &&
		reflect.DeepEqual(left.Locations, right.Locations)
}

func findServerIndex(servers *yamlv4.Node, id harness.PortableID) (int, error) {
	for index, item := range servers.Content {
		rawID, ok := rawServerID(item)
		if ok && rawID == id {
			return index, nil
		}
	}
	return -1, errMCPTarget
}

func prepareImport(imported []byte, importPath string, manifestRoot *yamlv4.Node, id harness.PortableID) (*yamlv4.Node, []diagnostic.Diagnostic, error) {
	importDocument, parseFindings := yaml.Parse(imported, importPath)
	if len(parseFindings) > 0 {
		return nil, parseFindings, nil
	}
	importRoot := yaml.Resolve(yaml.Root(importDocument))
	if importRoot == nil || importRoot.Kind != yamlv4.MappingNode {
		return nil, nil, errMCPImportShape
	}
	importAnchors := make(map[string]bool)
	if !collectAnchorNames(importRoot, importAnchors, make(map[*yamlv4.Node]bool)) {
		pos := diagnostic.Position{Line: importRoot.Line, Column: importRoot.Column}
		return nil, []diagnostic.Diagnostic{diagnostic.NewError(
			codeMCPImportAlias, importPath, pos, messageMCPImportAlias, fixMCPImportAlias,
		)}, nil
	}
	manifestAnchors := make(map[string]bool)
	collectAnchorNames(manifestRoot, manifestAnchors, make(map[*yamlv4.Node]bool))
	for name := range importAnchors {
		if manifestAnchors[name] {
			pos := diagnostic.Position{Line: importRoot.Line, Column: importRoot.Column}
			return nil, []diagnostic.Diagnostic{diagnostic.NewError(
				codeMCPImportAnchor, importPath, pos, messageMCPImportAnchor, fixMCPImportAnchor,
			)}, nil
		}
	}
	cloned := cloneYAMLNode(importRoot, make(map[*yamlv4.Node]*yamlv4.Node))
	stripSchemaHintComments(cloned, make(map[*yamlv4.Node]bool))
	if enabledNode, found := rawMappingValue(importRoot, keyEnabled); found {
		scalar, err := yaml.DecodeScalar(enabledNode)
		if err != nil {
			return nil, nil, err
		}
		if scalar.Kind != yaml.ScalarBool || scalar.Bool {
			if refusal := importMutationRefusal(enabledNode, aliasTargets(importDocument)); refusal != nil {
				return nil, []diagnostic.Diagnostic{*refusal}, nil
			}
			clonedEnabled, _ := rawMappingValue(cloned, keyEnabled)
			updated := *clonedEnabled
			updated.Kind = yamlv4.ScalarNode
			updated.Tag = yamlBoolTag
			updated.Value = "false"
			updated.Content = nil
			updated.Alias = nil
			setMappingValue(cloned, keyEnabled, &updated)
		}
	} else {
		appendMappingEntry(cloned, keyEnabled, freshBoolScalar(false))
	}
	if _, found := rawMappingValue(cloned, "id"); !found {
		appendMappingEntry(cloned, "id", freshScalar(string(id)))
	}
	return cloned, nil, nil
}
