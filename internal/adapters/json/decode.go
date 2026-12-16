// Package json adapts strict JSON lock decoding without duplicate-key loss.
package json

import (
	"bytes"
	stdjson "encoding/json"
	"errors"
	"io"
	"unicode/utf8"
)

var (
	// ErrInvalid reports malformed or trailing JSON input without raw content.
	ErrInvalid = errors.New("invalid JSON")
	// ErrDuplicateKey reports duplicate object keys rejected before schema validation.
	ErrDuplicateKey = errors.New("duplicate JSON object key")
)

// Decode parses one strict JSON value while preserving number precision and
// rejecting duplicate object keys.
func Decode(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, ErrInvalid
	}
	decoder := stdjson.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	value, err := decodeValue(decoder)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return nil, ErrInvalid
	}
	return value, nil
}

func decodeValue(decoder *stdjson.Decoder) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, ErrInvalid
	}
	delim, ok := token.(stdjson.Delim)
	if !ok {
		return token, nil
	}
	switch delim {
	case '{':
		return decodeObject(decoder)
	case '[':
		return decodeArray(decoder)
	default:
		return nil, ErrInvalid
	}
}

func decodeObject(decoder *stdjson.Decoder) (any, error) {
	result := make(map[string]any)
	seen := make(map[string]bool)
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, ErrInvalid
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil, ErrInvalid
		}
		if seen[key] {
			return nil, ErrDuplicateKey
		}
		seen[key] = true
		value, err := decodeValue(decoder)
		if err != nil {
			return nil, err
		}
		result[key] = value
	}
	if _, err := decoder.Token(); err != nil {
		return nil, ErrInvalid
	}
	return result, nil
}

func decodeArray(decoder *stdjson.Decoder) (any, error) {
	result := make([]any, 0)
	for decoder.More() {
		value, err := decodeValue(decoder)
		if err != nil {
			return nil, err
		}
		result = append(result, value)
	}
	if _, err := decoder.Token(); err != nil {
		return nil, ErrInvalid
	}
	return result, nil
}
