package yaml

import (
	"encoding/json"
	"strconv"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const codeProjectionInvalid = "yaml.projection_invalid"

// Projection holds a JSON-compatible value and node positions keyed by JSON pointer.
type Projection struct {
	Value     any
	Positions map[string]diagnostic.Position
}

// ProjectJSON projects a parsed YAML core value into a JSON Schema instance.
func ProjectJSON(document *yamlv4.Node, path string) (Projection, []diagnostic.Diagnostic) {
	projector := valueProjector{
		path:      path,
		positions: make(map[string]diagnostic.Position),
	}
	value := projector.project(Root(document), "")
	return Projection{Value: value, Positions: projector.positions}, projector.findings
}

type valueProjector struct {
	path      string
	positions map[string]diagnostic.Position
	findings  []diagnostic.Diagnostic
}

func (p *valueProjector) project(node *yamlv4.Node, pointer string) any {
	node = Resolve(node)
	if node == nil {
		return nil
	}
	pos := position(node)
	if _, exists := p.positions[pointer]; !exists {
		p.positions[pointer] = pos
	}
	switch node.Kind {
	case yamlv4.DocumentNode, yamlv4.StreamNode:
		if len(node.Content) == 0 {
			return nil
		}
		if node.Kind == yamlv4.StreamNode {
			return p.project(node.Content[0], pointer)
		}
		return p.project(node.Content[0], pointer)
	case yamlv4.MappingNode:
		result := make(map[string]any, len(node.Content)/mappingEntryWidth)
		for index := 0; index+1 < len(node.Content); index += 2 {
			scalar, err := DecodeScalar(node.Content[index])
			if err != nil || scalar.Kind != ScalarString {
				p.findings = append(p.findings, diagnostic.NewError(
					codeInvalidMapKey, p.path, position(node.Content[index]), messageInvalidKey, fixYAML,
				))
				continue
			}
			childPointer := pointer + "/" + escapePointer(scalar.String)
			result[scalar.String] = p.project(node.Content[index+1], childPointer)
		}
		return result
	case yamlv4.SequenceNode:
		result := make([]any, 0, len(node.Content))
		for index, child := range node.Content {
			childPointer := pointer + "/" + strconv.Itoa(index)
			result = append(result, p.project(child, childPointer))
		}
		return result
	case yamlv4.ScalarNode:
		scalar, err := DecodeScalar(node)
		if err != nil {
			p.addInvalid(pos)
			return nil
		}
		return p.scalarValue(scalar, pos)
	default:
		p.addInvalid(pos)
		return nil
	}
}

func (p *valueProjector) scalarValue(scalar Scalar, pos diagnostic.Position) any {
	switch scalar.Kind {
	case ScalarNull:
		return nil
	case ScalarBool:
		return scalar.Bool
	case ScalarString:
		return scalar.String
	case ScalarInt:
		if scalar.Number == "" {
			p.addInvalid(pos)
			return nil
		}
		return json.Number(scalar.Number)
	case ScalarFloat:
		if scalar.Number == "" {
			p.findings = append(p.findings, diagnostic.NewError(
				codeNonJSONValue, p.path, pos, messageNonJSON,
				"Use a finite JSON-compatible number or a quoted string for this metadata.",
			))
			return nil
		}
		return json.Number(scalar.Number)
	default:
		p.addInvalid(pos)
		return nil
	}
}

func (p *valueProjector) addInvalid(pos diagnostic.Position) {
	p.findings = append(p.findings, diagnostic.NewError(
		codeProjectionInvalid, p.path, pos, messageInvalidValue, fixYAML,
	))
}

func escapePointer(segment string) string {
	result := make([]byte, 0, len(segment))
	for i := 0; i < len(segment); i++ {
		switch segment[i] {
		case '~':
			result = append(result, '~', '0')
		case '/':
			result = append(result, '~', '1')
		default:
			result = append(result, segment[i])
		}
	}
	return string(result)
}

// Pointer builds a JSON pointer from instance location tokens.
func Pointer(tokens []string) string {
	pointer := ""
	for _, token := range tokens {
		pointer += "/" + escapePointer(token)
	}
	return pointer
}
