package json_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	jsonadapter "github.com/soulcodex/chameleon/internal/adapters/json"
)

const (
	jsonSecretMarker  = "JSON_SECRET_MARKER"
	jsonBigInteger    = "9007199254740993"
	jsonExactDecimal  = "1.000000000000000000000001"
	jsonLargeExponent = "1e1000"
	jsonNegativeZero  = "-0"
	jsonUnitExponent  = "1e0"
)

func TestDecodePreservesGenericKindsAndExactNumbers(t *testing.T) {
	testCases := []struct {
		name  string
		input string
		want  any
	}{
		{name: "object", input: `{"a":1}`, want: map[string]any{"a": json.Number("1")}},
		{name: "array", input: `[true,null,"text"]`, want: []any{true, nil, "text"}},
		{name: "string", input: `"text"`, want: "text"},
		{name: "boolean", input: `false`, want: false},
		{name: "null", input: `null`, want: nil},
		{name: "big integer", input: jsonBigInteger, want: json.Number(jsonBigInteger)},
		{name: "exact decimal", input: jsonExactDecimal, want: json.Number(jsonExactDecimal)},
		{name: "large exponent", input: jsonLargeExponent, want: json.Number(jsonLargeExponent)},
		{name: "negative zero", input: jsonNegativeZero, want: json.Number(jsonNegativeZero)},
		{name: "unit exponent", input: jsonUnitExponent, want: json.Number(jsonUnitExponent)},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			value, err := jsonadapter.Decode([]byte(testCase.input))
			require.NoError(t, err)
			assert.Equal(t, testCase.want, value)
		})
	}

	value, err := jsonadapter.Decode([]byte(`{"n":` + jsonBigInteger + `,"list":[` + jsonExactDecimal + `,` + jsonLargeExponent + `]}`))
	require.NoError(t, err)
	object, ok := value.(map[string]any)
	require.True(t, ok, "value type = %T", value)
	assert.Equal(t, json.Number(jsonBigInteger), object["n"])
	list, ok := object["list"].([]any)
	require.True(t, ok, "list type = %T", object["list"])
	require.Len(t, list, 2)
	assert.Equal(t, json.Number(jsonExactDecimal), list[0])
	assert.Equal(t, json.Number(jsonLargeExponent), list[1])

	value, err = jsonadapter.Decode([]byte(" \n{\"a\":1}\t\r\n"))
	require.NoError(t, err)
	assert.Equal(t, map[string]any{"a": json.Number("1")}, value)
}

func TestDecodeRejectsInvalidInputsWithFixedSentinels(t *testing.T) {
	testCases := []struct {
		name string
		data []byte
		want error
	}{
		{name: "nested duplicate", data: []byte(`{"outer":{"a":1,"a":2}}`), want: jsonadapter.ErrDuplicateKey},
		{
			name: "nested escaped duplicate",
			data: []byte(`{"outer":{"a":"` + jsonSecretMarker + `","\u0061":2}}`),
			want: jsonadapter.ErrDuplicateKey,
		},
		{name: "malformed", data: []byte(`{"a":"` + jsonSecretMarker), want: jsonadapter.ErrInvalid},
		{name: "raw invalid UTF-8", data: []byte("{\"a\":\"" + jsonSecretMarker + "\",\"b\":\"\xff\"}"), want: jsonadapter.ErrInvalid},
		{name: "trailing value", data: []byte(`{"a":1} "` + jsonSecretMarker + `"`), want: jsonadapter.ErrInvalid},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			value, err := jsonadapter.Decode(testCase.data)
			require.Error(t, err)
			assert.Nil(t, value)
			assert.True(t, errors.Is(err, testCase.want), "error=%v want=%v", err, testCase.want)
			assert.NotContains(t, err.Error(), jsonSecretMarker)
		})
	}
}

func TestDecodePreservesEscapedSurrogateReplacement(t *testing.T) {
	value, err := jsonadapter.Decode([]byte(`"\ud800"`))
	require.NoError(t, err)
	assert.Equal(t, "\ufffd", value)
}
