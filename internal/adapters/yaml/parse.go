// Package yaml adapts maintained YAML nodes to a closed core-schema profile.
package yaml

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	codeInvalidUTF8     = "yaml.invalid_utf8"
	mappingEntryWidth   = 2
	decimalBase         = 10
	codeSyntaxInvalid   = "yaml.syntax_invalid"
	codeMultipleDocs    = "yaml.multiple_documents"
	codeUnsupportedTag  = "yaml.unsupported_tag"
	codeDuplicateKey    = "yaml.duplicate_key"
	codeInvalidMapKey   = "yaml.invalid_mapping_key"
	codeInvalidScalar   = "yaml.invalid_scalar"
	codeAliasCycle      = "yaml.alias_cycle"
	codeNonJSONValue    = "yaml.non_json_value"
	messageInvalidUTF8  = "Input is not valid UTF-8."
	messageInvalidYAML  = "Input is not well-formed YAML."
	messageMultipleDocs = "YAML input must contain one document."
	messageTag          = "YAML input uses an unsupported custom or non-core tag."
	messageDuplicate    = "YAML mapping contains a duplicate key."
	messageInvalidKey   = "YAML mapping keys must be decoded strings."
	messageInvalidValue = "YAML scalar is invalid for its explicit core tag."
	messageAliasCycle   = "YAML aliases must not form a cycle."
	messageNonJSON      = "YAML value cannot be represented as a JSON Schema instance."
	fixYAML             = "Correct the YAML syntax or tags to the maintained YAML 1.2 core profile."
)

// Parse parses one YAML document and validates core scalar, key and tag rules.
func Parse(data []byte, path string) (*yamlv4.Node, []diagnostic.Diagnostic) {
	if !utf8.Valid(data) {
		return nil, []diagnostic.Diagnostic{diagnostic.NewError(
			codeInvalidUTF8, path, diagnostic.Position{}, messageInvalidUTF8, "Save the file as valid UTF-8.",
		)}
	}
	decoder := yamlv4.NewDecoder(bytes.NewReader(data))
	var document yamlv4.Node
	if err := decoder.Decode(&document); err != nil {
		if errors.Is(err, io.EOF) {
			return &document, nil
		}
		pos := extractPosition(err.Error())
		return nil, []diagnostic.Diagnostic{diagnostic.NewError(
			codeSyntaxInvalid, path, pos, messageInvalidYAML, fixYAML,
		)}
	}
	findings := make([]diagnostic.Diagnostic, 0)
	var extra yamlv4.Node
	if err := decoder.Decode(&extra); err == nil {
		findings = append(findings, diagnostic.NewError(
			codeMultipleDocs, path, diagnostic.Position{Line: extra.Line, Column: extra.Column},
			messageMultipleDocs, "Keep a single YAML document in the file.",
		))
	} else if !errors.Is(err, io.EOF) {
		pos := extractPosition(err.Error())
		findings = append(findings, diagnostic.NewError(
			codeSyntaxInvalid, path, pos, messageInvalidYAML, fixYAML,
		))
	}
	validator := nodeValidator{
		path:     path,
		findings: findings,
		active:   make(map[*yamlv4.Node]bool),
		done:     make(map[*yamlv4.Node]bool),
	}
	validator.walkNode(&document)
	return &document, validator.findings
}

type nodeValidator struct {
	path     string
	findings []diagnostic.Diagnostic
	active   map[*yamlv4.Node]bool
	done     map[*yamlv4.Node]bool
}

func (v *nodeValidator) add(code string, pos diagnostic.Position, message string) {
	v.findings = append(v.findings, diagnostic.NewError(code, v.path, pos, message, fixYAML))
}

func (v *nodeValidator) walkNode(node *yamlv4.Node) {
	if node == nil {
		return
	}
	if node.Kind == yamlv4.AliasNode {
		if node.Alias == nil || v.active[node.Alias] {
			v.add(codeAliasCycle, position(node), messageAliasCycle)
			return
		}
		v.walkNode(node.Alias)
		return
	}
	if v.done[node] {
		return
	}
	if v.active[node] {
		v.add(codeAliasCycle, position(node), messageAliasCycle)
		return
	}
	v.active[node] = true
	defer func() {
		delete(v.active, node)
		v.done[node] = true
	}()
	if node.Style&yamlv4.TaggedStyle != 0 && !allowedExplicitTag(node) {
		v.add(codeUnsupportedTag, position(node), messageTag)
	}
	switch node.Kind {
	case yamlv4.DocumentNode, yamlv4.StreamNode:
		for _, child := range node.Content {
			v.walkNode(child)
		}
	case yamlv4.SequenceNode:
		for _, child := range node.Content {
			v.walkNode(child)
		}
	case yamlv4.MappingNode:
		v.walkMapping(node)
	case yamlv4.ScalarNode:
		if _, err := DecodeScalar(node); err != nil {
			v.add(codeInvalidScalar, position(node), messageInvalidValue)
		}
	}
}

func (v *nodeValidator) walkMapping(node *yamlv4.Node) {
	seen := make(map[string]bool, len(node.Content)/mappingEntryWidth)
	for index := 0; index+1 < len(node.Content); index += 2 {
		keyNode := node.Content[index]
		valueNode := node.Content[index+1]
		v.walkNode(keyNode)
		v.walkNode(valueNode)
		resolvedKey := Resolve(keyNode)
		if resolvedKey == nil || resolvedKey.Kind != yamlv4.ScalarNode {
			continue
		}
		scalar, err := DecodeScalar(resolvedKey)
		if err != nil {
			v.add(codeInvalidScalar, position(resolvedKey), messageInvalidValue)
			continue
		}
		if scalar.Kind != ScalarString {
			continue
		}
		if seen[scalar.String] {
			v.add(codeDuplicateKey, position(resolvedKey), messageDuplicate)
		}
		seen[scalar.String] = true
	}
}

func extractPosition(message string) diagnostic.Position {
	pos := diagnostic.Position{}
	if index := strings.Index(message, "line "); index >= 0 {
		pos.Line = leadingInteger(message[index+len("line "):])
	}
	if index := strings.Index(message, "column "); index >= 0 {
		pos.Column = leadingInteger(message[index+len("column "):])
	}
	return pos
}

func leadingInteger(raw string) int {
	value := 0
	digits := 0
	for i := 0; i < len(raw) && raw[i] >= '0' && raw[i] <= '9'; i++ {
		value = value*decimalBase + int(raw[i]-'0')
		digits++
	}
	if digits == 0 {
		return 0
	}
	return value
}

func position(node *yamlv4.Node) diagnostic.Position {
	if node == nil {
		return diagnostic.Position{}
	}
	return diagnostic.Position{Line: node.Line, Column: node.Column}
}
