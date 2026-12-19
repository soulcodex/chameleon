package opencode_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/opencode"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeDuplicateSetting   = "adapter.opencode.duplicate_key"
	codeInvalidJSONC       = "adapter.opencode.invalid_jsonc"
	codeInvalidValue       = "adapter.opencode.invalid_value"
	codeUnsupportedSetting = "adapter.opencode.unsupported_setting"
	codeUndeclaredAgent    = "adapter.opencode.undeclared_agent"
	codeUnsupportedMCP     = "adapter.opencode.unsupported_mcp"
	codeInvalidSkill       = "adapter.opencode.invalid_skill"
	codeSkillDescription   = "skill.metadata_description"
	codeBudget             = "markdown.over_line_limit"
	testSecretMarker       = "SECRET_SETTING_VALUE"
	testLegacyPrompt       = "PROBE_LEGACY_MARKER"
)

func TestRendererRefusesUnsupportedSettingsWithoutLeaks(t *testing.T) {
	cases := []struct {
		name       string
		settings   string
		wantCode   string
		wantHidden string
	}{
		{
			name:     "duplicate root key",
			settings: `{"agents":{},"agents":{"expected-id":{}}}`,
			wantCode: codeDuplicateSetting,
		},
		{
			name:     "duplicate agent key",
			settings: `{"agents":{"expected-id":{},"expected-id":{}}}`,
			wantCode: codeDuplicateSetting,
		},
		{
			name:     "undeclared agent",
			settings: `{"agents":{"unknown-id":{}}}`,
			wantCode: codeUndeclaredAgent,
		},
		{
			name:     "legacy prompt field",
			settings: `{"agents":{"expected-id":{"prompt":"` + testSecretMarker + `"}}}`,
			wantCode: codeUnsupportedSetting, wantHidden: testSecretMarker,
		},
		{
			name:     "legacy permission field",
			settings: `{"agents":{"expected-id":{"permission":{"edit":"allow"}}}}`,
			wantCode: codeUnsupportedSetting, wantHidden: testSecretMarker,
		},
		{
			name:     "invalid mode",
			settings: `{"agents":{"expected-id":{"mode":"interactive"}}}`,
			wantCode: codeInvalidValue,
		},
		{
			name:     "invalid model string",
			settings: `{"agents":{"expected-id":{"model":"not-a-model"}}}`,
			wantCode: codeInvalidValue,
		},
		{
			name:     "invalid model object",
			settings: `{"agents":{"expected-id":{"model":{"providerID":"example"}}}}`,
			wantCode: codeInvalidValue,
		},
		{
			name:     "invalid permission effect",
			settings: `{"agents":{"expected-id":{"permissions":[{"action":"shell","resource":"*","effect":"maybe"}]}}}`,
			wantCode: codeInvalidValue,
		},
		{
			name:     "unsupported top-level setting",
			settings: `{"model":"example/chat"}`,
			wantCode: codeUnsupportedSetting,
		},
		{
			name:     "malformed JSONC",
			settings: `{"agents": {"expected-id": {"mode": "` + testSecretMarker + `"}`,
			wantCode: codeInvalidJSONC, wantHidden: testSecretMarker,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := validRenderInput(t)
			input.Settings = []byte(testCase.settings)
			result, err := opencode.NewRenderer().Render(input)
			require.NoError(t, err)
			assert.Nil(t, result.Files)
			assert.True(t, hasCode(result.Findings, testCase.wantCode), testFindingsFormat, result.Findings)
			for _, finding := range result.Findings {
				assert.NotContains(t, finding.Message, "hujson")
				assert.NotContains(t, finding.Message, testSecretMarker)
				if testCase.wantHidden != "" {
					assert.NotContains(t, finding.Message, testCase.wantHidden)
				}
				assert.NotContains(t, finding.Message, testLegacyPrompt)
			}
		})
	}
}

func TestRendererRefusesUnsupportedMCPShapes(t *testing.T) {
	cases := []struct {
		name   string
		server harness.MCPServer
	}{
		{
			name: "unknown transport",
			server: harness.MCPServer{
				ID: "bad", Transport: harness.MCPTransport("http"), Enabled: false,
				URL: testMCPURL,
			},
		},
		{
			name: "empty command",
			server: harness.MCPServer{
				ID: "bad", Transport: harness.MCPTransportStdio, Enabled: false,
			},
		},
		{
			name: "duplicate id",
			server: harness.MCPServer{
				ID: testLocalMCPID, Transport: harness.MCPTransportStdio, Enabled: false,
				Command: []string{testMCPCommand},
			},
		},
		{
			name: "header intent collision",
			server: harness.MCPServer{
				ID: "bad-remote", Transport: harness.MCPTransportHTTP, Enabled: false,
				URL: testMCPURL,
				Headers: map[string]harness.MCPValue{
					"Authorization": {Kind: harness.MCPValueLiteral, Literal: "none"},
				},
				Auth: harness.MCPAuth{
					Mode: harness.MCPAuthHeaders,
					Headers: map[string]harness.MCPEnvRef{
						"authorization": {Env: "TOKEN"},
					},
				},
			},
		},
		{
			name: "header name case collision",
			server: harness.MCPServer{
				ID: "bad-case-header", Transport: harness.MCPTransportHTTP, Enabled: false,
				URL: testMCPURL,
				Headers: map[string]harness.MCPValue{
					"X-Trace": {Kind: harness.MCPValueLiteral, Literal: "one"},
					"x-trace": {Kind: harness.MCPValueLiteral, Literal: "two"},
				},
			},
		},
		{
			name: "unknown cwd kind",
			server: harness.MCPServer{
				ID: "bad-cwd", Transport: harness.MCPTransportStdio, Enabled: false,
				Command: []string{testMCPCommand},
				WorkingDirectory: harness.MCPWorkingDirectory{
					Kind: harness.MCPWorkingDirectoryKind("native-absolute"), Path: "x",
				},
			},
		},
		{
			name: "unknown env value kind",
			server: harness.MCPServer{
				ID: "bad-env", Transport: harness.MCPTransportStdio, Enabled: false,
				Command: []string{testMCPCommand},
				Environment: map[string]harness.MCPValue{
					"TOKEN": {Kind: harness.MCPValueKind("expanded"), Literal: testSecretMarker},
				},
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := validRenderInput(t)
			input.MCP = harness.MCPRegistry{Servers: []harness.MCPServer{testCase.server}}
			if testCase.name == "duplicate id" {
				input.MCP.Servers = append(input.MCP.Servers, harness.MCPServer{
					ID: testLocalMCPID, Transport: harness.MCPTransportStdio, Command: []string{"other"},
				})
			}
			result, err := opencode.NewRenderer().Render(input)
			require.NoError(t, err)
			assert.Nil(t, result.Files)
			assert.True(t, hasCode(result.Findings, codeUnsupportedMCP), testFindingsFormat, result.Findings)
			for _, finding := range result.Findings {
				assert.NotContains(t, finding.Message, testSecretMarker)
			}
		})
	}
}

func TestRendererValidatesNativeSkillMetadata(t *testing.T) {
	cases := []struct {
		name     string
		mutate   func(*synchronize.RenderInput)
		wantCode string
	}{
		{
			name: "missing skill file",
			mutate: func(input *synchronize.RenderInput) {
				input.Skills[0].Files = input.Skills[0].Files[1:]
			},
			wantCode: codeInvalidSkill,
		},
		{
			name: "missing description",
			mutate: func(input *synchronize.RenderInput) {
				input.Skills[0].Files[0].Content = []byte("---\nname: only-name\n---\nbody\n")
			},
			wantCode: codeSkillDescription,
		},
		{
			name: "duplicate case path",
			mutate: func(input *synchronize.RenderInput) {
				input.Skills[0].Files = append(input.Skills[0].Files, synchronize.SkillFile{
					Path: "skill.md", OriginPath: "skills/shared-root/shared-skill/skill.md", Content: []byte("x"),
				})
			},
			wantCode: codeInvalidSkill,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			input := validRenderInput(t)
			testCase.mutate(&input)
			result, err := opencode.NewRenderer().Render(input)
			require.NoError(t, err)
			assert.Nil(t, result.Files)
			assert.True(t, hasCode(result.Findings, testCase.wantCode), testFindingsFormat, result.Findings)
		})
	}
}

func TestRendererAppliesCanonicalMarkdownPolicyToNativeAgentOutput(t *testing.T) {
	input := validRenderInput(t)
	input.Rules = nil
	input.Skills = nil
	input.RouterMode = harness.RouterInline
	input.RouterDocument = nil
	input.AgentsDocument = []byte("AGENTS\n")
	input.Manifest.Markdown = harness.MarkdownPolicy{
		Limit:     harness.LineLimit{Present: true, Value: 2},
		Overrides: map[harness.RelativePath]int{},
	}
	result, err := opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	assert.Nil(t, result.Files)
	require.True(t, hasCode(result.Findings, codeBudget), testFindingsFormat, result.Findings)
	assert.Equal(t, testAgentOrigin, result.Findings[0].Path)

	input.Manifest.Markdown.Overrides[testAgentOrigin] = 100
	result, err = opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	require.Empty(t, diagnostic.Errors(result.Findings))
	assert.NotEmpty(t, result.Files)

	input.Manifest.Markdown.Limit = harness.LineLimit{Present: true, Null: true}
	delete(input.Manifest.Markdown.Overrides, testAgentOrigin)
	result, err = opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	require.Empty(t, diagnostic.Errors(result.Findings))
	assert.NotEmpty(t, result.Files)

	input.Settings = []byte(`{"agents":{"expected-id":{"` + "prompt" + `":"` + testSecretMarker + `"}}}`)
	result, err = opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	assert.Nil(t, result.Files)
	assert.True(t, hasCode(result.Findings, codeUnsupportedSetting), testFindingsFormat, result.Findings)
	for _, finding := range result.Findings {
		assert.False(t, strings.Contains(finding.Message, testSecretMarker))
	}
}

func hasCode(findings []diagnostic.Diagnostic, code string) bool {
	for _, finding := range findings {
		if finding.Code == code {
			return true
		}
	}
	return false
}
