// Package json adapts strict JSON lock decoding without duplicate-key loss.
package json

import (
	stdjson "encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"unicode/utf8"
)

var (
	// ErrInvalid reports malformed or trailing JSON input without raw content.
	ErrInvalid = errors.New("invalid JSON")
	// ErrDuplicateKey reports duplicate object keys rejected before schema validation.
	ErrDuplicateKey = errors.New("duplicate JSON object key")
)

var preciseNumbers = jsonv2.UnmarshalFromFunc(func(decoder *jsontext.Decoder, target *any) error {
	if decoder.PeekKind() != jsontext.KindNumber {
		return errors.ErrUnsupported
	}
	raw, err := decoder.ReadValue()
	if err != nil {
		return err
	}
	*target = stdjson.Number(string(raw))
	return nil
})

// Decode parses one strict JSON value while preserving number precision and
// rejecting duplicate object keys.
func Decode(data []byte) (any, error) {
	if !utf8.Valid(data) {
		return nil, ErrInvalid
	}
	var value any
	err := jsonv2.Unmarshal(data, &value,
		jsonv2.WithUnmarshalers(preciseNumbers),
		jsontext.AllowInvalidUTF8(true),
	)
	if errors.Is(err, jsontext.ErrDuplicateName) {
		return nil, ErrDuplicateKey
	}
	if err != nil {
		return nil, ErrInvalid
	}
	return value, nil
}
