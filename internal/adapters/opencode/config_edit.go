package opencode

import (
	"github.com/tailscale/hujson"
)

func appendBytes(prefix, middle, suffix []byte) []byte {
	result := make([]byte, 0, len(prefix)+len(middle)+len(suffix))
	result = append(result, prefix...)
	result = append(result, middle...)
	result = append(result, suffix...)
	return result
}

func insertObjectMember(raw []byte, node hujson.Value, object *hujson.Object, key string, value []byte) []byte {
	afterStart := node.EndOffset - 1 - len(object.AfterExtra)
	separator := []byte(nil)
	if len(object.Members) > 0 && !objectTrailingComma(object) {
		separator = []byte{','}
	}
	insertion := make([]byte, 0, len(separator)+len(key)+2+len(value))
	insertion = append(insertion, separator...)
	insertion = append(insertion, jsonString(key)...)
	insertion = append(insertion, ':')
	insertion = append(insertion, value...)
	return appendBytes(raw[:afterStart], insertion, raw[afterStart:])
}

func objectTrailingComma(object *hujson.Object) bool {
	if len(object.Members) == 0 {
		return false
	}
	return object.Members[len(object.Members)-1].Value.AfterExtra != nil
}

func appendArrayValue(raw []byte, node hujson.Value, array *hujson.Array, value []byte) []byte {
	afterStart := node.EndOffset - 1 - len(array.AfterExtra)
	separator := []byte(nil)
	if len(array.Elements) > 0 && !arrayTrailingComma(array) {
		separator = []byte{','}
	}
	insertion := append(separator, value...)
	return appendBytes(raw[:afterStart], insertion, raw[afterStart:])
}

func arrayTrailingComma(array *hujson.Array) bool {
	if len(array.Elements) == 0 {
		return false
	}
	return array.Elements[len(array.Elements)-1].AfterExtra != nil
}

func replaceValue(raw []byte, node hujson.Value, replacement []byte) []byte {
	return appendBytes(raw[:node.StartOffset], replacement, raw[node.EndOffset:])
}

func removeObjectMember(raw []byte, object *hujson.Object, index int) []byte {
	member := object.Members[index]
	trivia := make([]byte, 0, len(member.Name.AfterExtra)+len(member.Value.BeforeExtra))
	trivia = append(trivia, member.Name.AfterExtra...)
	trivia = append(trivia, member.Value.BeforeExtra...)
	tokenStart := member.Name.StartOffset
	tokenEnd := member.Value.EndOffset
	if index < len(object.Members)-1 {
		comma := tokenEnd + len(member.Value.AfterExtra)
		withoutComma := appendBytes(raw[:comma], nil, raw[comma+1:])
		return appendBytes(withoutComma[:tokenStart], trivia, withoutComma[tokenEnd:])
	}
	if member.Value.AfterExtra != nil {
		comma := tokenEnd + len(member.Value.AfterExtra)
		withoutComma := appendBytes(raw[:comma], nil, raw[comma+1:])
		return appendBytes(withoutComma[:tokenStart], trivia, withoutComma[tokenEnd:])
	}
	if index == 0 {
		return appendBytes(raw[:tokenStart], trivia, raw[tokenEnd:])
	}
	previous := object.Members[index-1]
	comma := previous.Value.EndOffset + len(previous.Value.AfterExtra)
	return appendBytes(
		appendBytes(raw[:comma], nil, raw[comma+1:tokenStart]),
		trivia,
		raw[tokenEnd:],
	)
}

func literalString(value hujson.ValueTrimmed) (string, bool) {
	literal, ok := value.(hujson.Literal)
	if !ok || literal.Kind() != '"' {
		return "", false
	}
	return literal.String(), true
}
