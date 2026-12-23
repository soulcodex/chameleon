package yaml_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	yamlFixturePath = "fixture.yaml"
	codeDuplicate   = "yaml.duplicate_key"
	codeTag         = "yaml.unsupported_tag"
	codeNonJSON     = "yaml.non_json_value"
)

func projectFixture(t *testing.T, data string) (yaml.Projection, []diagnostic.Diagnostic) {
	t.Helper()
	node, parseFindings := yaml.Parse([]byte(data), yamlFixturePath)
	if len(parseFindings) > 0 {
		return yaml.Projection{}, parseFindings
	}
	return yaml.ProjectJSON(node, yamlFixturePath)
}

func TestProjectJSONCoreScalarRules(t *testing.T) {
	data := "yes_value: yes\n" +
		"timestamp_value: 2001-12-15\n" +
		"octal_value: 0o10\n" +
		"hex_value: 0x3A\n" +
		"quoted_number: '123'\n" +
		"nonspecific_number: ! 123\n" +
		"literal_text: |\n  12\n" +
		"null_value: ~\n" +
		"bool_value: true\n" +
		"merge_key: <<\n"
	projection, findings := projectFixture(t, data)
	require.Empty(t, findings)
	values, ok := projection.Value.(map[string]any)
	require.True(t, ok, "projection type = %T, want map", projection.Value)
	assert.Equal(t, "yes", values["yes_value"])
	assert.Equal(t, "2001-12-15", values["timestamp_value"])
	assert.Equal(t, json.Number("8"), values["octal_value"])
	assert.Equal(t, json.Number("58"), values["hex_value"])
	assert.Equal(t, "123", values["quoted_number"])
	assert.Equal(t, "123", values["nonspecific_number"])
	assert.Equal(t, "12\n", values["literal_text"])
	assert.Nil(t, values["null_value"])
	assert.Equal(t, true, values["bool_value"])
	assert.Equal(t, "<<", values["merge_key"])
}

func TestParseRejectsInvalidCoreYAMLWithoutRawValues(t *testing.T) {
	secret := "SUPER_SECRET_YAML_VALUE"
	testCases := []struct {
		name     string
		data     []byte
		wantCode string
	}{
		{name: "duplicate decoded key", data: []byte("a: " + secret + "\n\"a\": " + secret + "\n"), wantCode: codeDuplicate},
		{name: "custom tag", data: []byte("a: !secret " + secret + "\n"), wantCode: codeTag},
		{name: "invalid utf8", data: []byte{0xff, 0xfe}, wantCode: "yaml.invalid_utf8"},
		{name: "multiple documents", data: []byte("a: b\n---\nc: d\n"), wantCode: "yaml.multiple_documents"},
		{name: "invalid mapping key", data: []byte("123: " + secret + "\n"), wantCode: "yaml.invalid_mapping_key"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, findings := projectFixture(t, string(testCase.data))
			require.NotEmpty(t, findings, "expected a YAML finding")
			assert.Equal(t, testCase.wantCode, findings[0].Code)
			for _, finding := range findings {
				assert.NotContains(t, finding.Message, secret)
				assert.Equal(t, yamlFixturePath, finding.Path)
			}
		})
	}
}

func TestProjectJSONRejectsNonJSONCoreValue(t *testing.T) {
	_, findings := projectFixture(t, "value: .inf\n")
	require.Len(t, findings, 1)
	assert.Equal(t, codeNonJSON, findings[0].Code)
}
