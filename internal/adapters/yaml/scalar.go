package yaml

import (
	"errors"
	"math/big"
	"regexp"
	"strings"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

var (
	nullScalar   = regexp.MustCompile(`^(?:null|Null|NULL|~|)$`)
	boolScalar   = regexp.MustCompile(`^(?:true|True|TRUE|false|False|FALSE)$`)
	decIntScalar = regexp.MustCompile(`^[-+]?[0-9]+$`)
	octIntScalar = regexp.MustCompile(`^0o[0-7]+$`)
	hexIntScalar = regexp.MustCompile(`^0x[0-9a-fA-F]+$`)
	floatScalar  = regexp.MustCompile(`^[-+]?(?:\.[0-9]+|[0-9]+(?:\.[0-9]*)?)(?:[eE][-+]?[0-9]+)?$`)
	infScalar    = regexp.MustCompile(`^[-+]?(?:\.inf|\.Inf|\.INF)$`)
	nanScalar    = regexp.MustCompile(`^\.(?:nan|NaN|NAN)$`)
)

// ScalarKind is the decoded YAML 1.2 core scalar kind.
type ScalarKind int

const (
	// ScalarNull is an explicit or plain YAML null.
	ScalarNull ScalarKind = iota
	// ScalarBool is a core boolean.
	ScalarBool
	// ScalarInt is a core integer.
	ScalarInt
	// ScalarFloat is a core float, including non-JSON infinities and NaN.
	ScalarFloat
	// ScalarString is a core string.
	ScalarString
)

// Scalar is a YAML core scalar decoded from node content and style.
type Scalar struct {
	Kind   ScalarKind
	String string
	Bool   bool
	Number string
}

var errInvalidScalar = errors.New("invalid scalar for explicit core tag")

// DecodeScalar applies the YAML 1.2.2 core scalar rules to a scalar node.
func DecodeScalar(node *yamlv4.Node) (Scalar, error) {
	node = Resolve(node)
	if node == nil || node.Kind != yamlv4.ScalarNode {
		return Scalar{}, errInvalidScalar
	}
	if node.Style&yamlv4.TaggedStyle != 0 {
		return decodeExplicit(node)
	}
	if node.Tag == "!" {
		return Scalar{Kind: ScalarString, String: node.Value}, nil
	}
	if node.Style&(yamlv4.SingleQuotedStyle|yamlv4.DoubleQuotedStyle|yamlv4.LiteralStyle|yamlv4.FoldedStyle) != 0 {
		return Scalar{Kind: ScalarString, String: node.Value}, nil
	}
	return decodePlain(node.Value), nil
}

func decodePlain(raw string) Scalar {
	switch {
	case nullScalar.MatchString(raw):
		return Scalar{Kind: ScalarNull}
	case boolScalar.MatchString(raw):
		return Scalar{Kind: ScalarBool, Bool: raw[0] == 't' || raw[0] == 'T'}
	case decIntScalar.MatchString(raw), octIntScalar.MatchString(raw), hexIntScalar.MatchString(raw):
		return Scalar{Kind: ScalarInt, Number: canonicalInteger(raw)}
	case infScalar.MatchString(raw), nanScalar.MatchString(raw):
		return Scalar{Kind: ScalarFloat}
	case floatScalar.MatchString(raw):
		return Scalar{Kind: ScalarFloat, Number: normalizeFloat(raw)}
	default:
		return Scalar{Kind: ScalarString, String: raw}
	}
}

func decodeExplicit(node *yamlv4.Node) (Scalar, error) {
	raw := node.Value
	switch node.Tag {
	case "!!str":
		return Scalar{Kind: ScalarString, String: raw}, nil
	case "!!null":
		if !nullScalar.MatchString(raw) {
			return Scalar{}, errInvalidScalar
		}
		return Scalar{Kind: ScalarNull}, nil
	case "!!bool":
		if !boolScalar.MatchString(raw) {
			return Scalar{}, errInvalidScalar
		}
		return Scalar{Kind: ScalarBool, Bool: raw[0] == 't' || raw[0] == 'T'}, nil
	case "!!int":
		if !decIntScalar.MatchString(raw) && !octIntScalar.MatchString(raw) && !hexIntScalar.MatchString(raw) {
			return Scalar{}, errInvalidScalar
		}
		return Scalar{Kind: ScalarInt, Number: canonicalInteger(raw)}, nil
	case "!!float":
		if infScalar.MatchString(raw) || nanScalar.MatchString(raw) {
			return Scalar{Kind: ScalarFloat}, nil
		}
		if !floatScalar.MatchString(raw) {
			return Scalar{}, errInvalidScalar
		}
		return Scalar{Kind: ScalarFloat, Number: normalizeFloat(raw)}, nil
	default:
		return Scalar{}, errInvalidScalar
	}
}

func allowedExplicitTag(node *yamlv4.Node) bool {
	switch node.Kind {
	case yamlv4.MappingNode:
		return node.Tag == "!!map"
	case yamlv4.SequenceNode:
		return node.Tag == "!!seq"
	case yamlv4.ScalarNode:
		switch node.Tag {
		case "!!str", "!!null", "!!bool", "!!int", "!!float":
			return true
		}
	}
	return false
}

func canonicalInteger(raw string) string {
	base := 10
	digits := raw
	if strings.HasPrefix(raw, "0o") {
		base = 8
		digits = raw[2:]
	} else if strings.HasPrefix(raw, "0x") {
		base = 16
		digits = raw[2:]
	} else if strings.HasPrefix(raw, "+") {
		digits = raw[1:]
	}
	value, ok := new(big.Int).SetString(digits, base)
	if !ok {
		return ""
	}
	return value.String()
}

func normalizeFloat(raw string) string {
	normalized := strings.TrimPrefix(raw, "+")
	if strings.HasPrefix(normalized, ".") {
		normalized = "0" + normalized
	} else if strings.HasPrefix(normalized, "-.") {
		normalized = "-0" + normalized[1:]
	}
	if strings.HasSuffix(normalized, ".") {
		normalized += "0"
	}
	normalized = strings.Replace(normalized, ".e", ".0e", 1)
	normalized = strings.Replace(normalized, ".E", ".0E", 1)
	return normalized
}

// Resolve follows alias nodes when they do not form a cycle.
func Resolve(node *yamlv4.Node) *yamlv4.Node {
	seen := make(map[*yamlv4.Node]bool)
	for node != nil && node.Kind == yamlv4.AliasNode {
		if seen[node] {
			return nil
		}
		seen[node] = true
		node = node.Alias
	}
	return node
}

// Root unwraps a parsed document or stream to its root value node.
func Root(document *yamlv4.Node) *yamlv4.Node {
	node := Resolve(document)
	if node == nil || node.Kind == 0 {
		return nil
	}
	if node.Kind == yamlv4.DocumentNode || node.Kind == yamlv4.StreamNode {
		if len(node.Content) == 0 {
			return nil
		}
		if node.Kind == yamlv4.StreamNode {
			if len(node.Content[0].Content) == 0 {
				return nil
			}
			return Resolve(node.Content[0].Content[0])
		}
		return Resolve(node.Content[0])
	}
	return node
}

// MappingValue finds a decoded string key in a mapping node.
func MappingValue(mapping *yamlv4.Node, key string) (*yamlv4.Node, bool) {
	mapping = Resolve(mapping)
	if mapping == nil || mapping.Kind != yamlv4.MappingNode {
		return nil, false
	}
	for index := 0; index+1 < len(mapping.Content); index += 2 {
		scalar, err := DecodeScalar(mapping.Content[index])
		if err == nil && scalar.Kind == ScalarString && scalar.String == key {
			return mapping.Content[index+1], true
		}
	}
	return nil, false
}

// SequenceItems returns resolved sequence item nodes.
func SequenceItems(node *yamlv4.Node) ([]*yamlv4.Node, bool) {
	node = Resolve(node)
	if node == nil || node.Kind != yamlv4.SequenceNode {
		return nil, false
	}
	return node.Content, true
}

// IsMapping reports whether a resolved node is a YAML mapping.
func IsMapping(node *yamlv4.Node) bool {
	resolved := Resolve(node)
	return resolved != nil && resolved.Kind == yamlv4.MappingNode
}

// PositionOf returns the node's source position.
func PositionOf(node *yamlv4.Node) diagnostic.Position {
	return position(Resolve(node))
}
