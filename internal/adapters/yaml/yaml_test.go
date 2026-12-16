package yaml_test

import (
	"encoding/json"
	"strings"
	"testing"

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
	if len(findings) != 0 {
		t.Fatalf("unexpected findings: %#v", findings)
	}
	values, ok := projection.Value.(map[string]any)
	if !ok {
		t.Fatalf("projection type = %T, want map", projection.Value)
	}
	if got := values["yes_value"]; got != "yes" {
		t.Fatalf("yes_value = %#v, want string yes", got)
	}
	if got := values["timestamp_value"]; got != "2001-12-15" {
		t.Fatalf("timestamp_value = %#v, want string", got)
	}
	if got := values["octal_value"]; got != json.Number("8") {
		t.Fatalf("octal_value = %#v, want 8", got)
	}
	if got := values["hex_value"]; got != json.Number("58") {
		t.Fatalf("hex_value = %#v, want 58", got)
	}
	if got := values["quoted_number"]; got != "123" {
		t.Fatalf("quoted_number = %#v, want string 123", got)
	}
	if got := values["nonspecific_number"]; got != "123" {
		t.Fatalf("nonspecific_number = %#v, want string 123", got)
	}
	if got := values["literal_text"]; got != "12\n" {
		t.Fatalf("literal_text = %#v, want preserved string", got)
	}
	if got := values["null_value"]; got != nil {
		t.Fatalf("null_value = %#v, want nil", got)
	}
	if got := values["bool_value"]; got != true {
		t.Fatalf("bool_value = %#v, want true", got)
	}
	if got := values["merge_key"]; got != "<<" {
		t.Fatalf("merge_key = %#v, want string <<", got)
	}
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
			if len(findings) == 0 {
				t.Fatal("expected a YAML finding")
			}
			if findings[0].Code != testCase.wantCode {
				t.Fatalf("code = %q, want %q", findings[0].Code, testCase.wantCode)
			}
			for _, finding := range findings {
				if strings.Contains(finding.Message, secret) {
					t.Fatalf("diagnostic leaked raw value: %#v", finding)
				}
				if finding.Path != yamlFixturePath {
					t.Fatalf("path = %q, want %q", finding.Path, yamlFixturePath)
				}
			}
		})
	}
}

func TestProjectJSONRejectsNonJSONCoreValue(t *testing.T) {
	_, findings := projectFixture(t, "value: .inf\n")
	if len(findings) != 1 || findings[0].Code != codeNonJSON {
		t.Fatalf("findings = %#v, want one %s", findings, codeNonJSON)
	}
}
