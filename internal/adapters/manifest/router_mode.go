package manifest

import (
	"errors"
	"reflect"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	yamlStringTag = "!!str"

	codeRouterModeAlias    = "sync.manifest_alias"
	messageRouterModeAlias = "Manifest router mode edit would modify or remove a YAML alias or shared anchor target."
	fixRouterModeAlias     = "Keep router mode nodes independent from aliased manifest nodes before retrying."
	keyRouter              = "router"
	keyMode                = "mode"
)

var (
	errRouterModeInvalid   = errors.New("manifest router mode edit requires file or inline mode")
	errRouterModeValidator = errors.New("manifest router mode editor requires a schema validator")
	errRouterModeManifest  = errors.New("manifest router mode edit requires a valid mapping manifest")
	errRouterModeInvariant = errors.New("manifest router mode edit changed unrelated manifest semantics")
)

// SetRouterMode updates only the authored router mode through raw YAML nodes.
func (e *MembershipEditor) SetRouterMode(data []byte, mode harness.RouterMode) (source.MembershipResult, error) {
	if mode != harness.RouterFile && mode != harness.RouterInline {
		return source.MembershipResult{}, errRouterModeInvalid
	}
	if e == nil || e.validator == nil {
		return source.MembershipResult{}, errRouterModeValidator
	}
	document, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		return source.MembershipResult{Findings: parseFindings}, nil
	}
	original, originalFindings, err := interpretDocument(document, manifestName, e.validator)
	if err != nil {
		return source.MembershipResult{}, err
	}
	if len(originalFindings) > 0 {
		return source.MembershipResult{Findings: originalFindings}, nil
	}
	if original.Router == mode {
		return source.MembershipResult{Changed: false}, nil
	}
	root := rawRoot(document)
	if root == nil || root.Kind != yamlv4.MappingNode {
		return source.MembershipResult{}, errRouterModeManifest
	}
	referenced := aliasTargets(document)
	policy := aliasRefusalPolicy{
		code:    codeRouterModeAlias,
		message: messageRouterModeAlias,
		fix:     fixRouterModeAlias,
	}
	if refusal := editRouterMode(root, mode, referenced, policy); refusal != nil {
		return source.MembershipResult{Findings: []diagnostic.Diagnostic{*refusal}}, nil
	}
	encoded, err := encodeDocument(document)
	if err != nil {
		return source.MembershipResult{}, err
	}
	proposed, findings, err := e.parseRouterEdit(encoded)
	if err != nil {
		return source.MembershipResult{}, err
	}
	if len(findings) > 0 {
		return source.MembershipResult{Findings: findings}, nil
	}
	expected := original
	expected.Router = mode
	if !reflect.DeepEqual(proposed, expected) {
		return source.MembershipResult{}, errRouterModeInvariant
	}
	return source.MembershipResult{Data: encoded, Changed: true}, nil
}

func editRouterMode(
	root *yamlv4.Node,
	mode harness.RouterMode,
	referenced map[*yamlv4.Node]bool,
	policy aliasRefusalPolicy,
) *diagnostic.Diagnostic {
	routerNode, found := rawMappingValue(root, keyRouter)
	if !found {
		router := freshMapping()
		appendMappingEntry(router, keyMode, freshScalar(string(mode)))
		appendMappingEntry(root, keyRouter, router)
		return nil
	}
	if refusal := aliasTargetRefusal(routerNode, referenced, policy); refusal != nil {
		return refusal
	}
	if routerNode.Kind != yamlv4.MappingNode {
		return nil
	}
	modeNode, foundMode := rawMappingValue(routerNode, keyMode)
	if !foundMode {
		appendMappingEntry(routerNode, keyMode, freshScalar(string(mode)))
		return nil
	}
	if refusal := aliasTargetRefusal(modeNode, referenced, policy); refusal != nil {
		return refusal
	}
	updated := *modeNode
	updated.Kind = yamlv4.ScalarNode
	updated.Tag = yamlStringTag
	updated.Value = string(mode)
	updated.Content = nil
	updated.Alias = nil
	setMappingValue(routerNode, keyMode, &updated)
	return nil
}

func (e *MembershipEditor) parseRouterEdit(data []byte) (harness.Manifest, []diagnostic.Diagnostic, error) {
	node, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		return harness.Manifest{}, parseFindings, nil
	}
	parsed, findings, err := interpretDocument(node, manifestName, e.validator)
	if err != nil {
		return harness.Manifest{}, nil, err
	}
	return parsed, findings, nil
}
