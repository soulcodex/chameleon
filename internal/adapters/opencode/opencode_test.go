package opencode_test

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/opencode"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	testMCPURL         = "https://example.invalid/mcp"
	testLocalMCPID     = "local-tool"
	testMCPCommand     = "tool"
	testFindingsFormat = "findings=%#v"
	testAgentID        = "expected-id"
	testDraftAgentID   = "draft-id"
	testRulePath       = "guidance/ddd/go.md"
	testSkillID        = "shared-skill"
	testSettingsPath   = "adapter-config/opencode/settings.jsonc"
	testBodySentinel   = "\nPROBE_AGENT_BODY_SENTINEL\n"
	testDescription    = "PROBE_AGENT_DESCRIPTION_SENTINEL"
	testAgentOrigin    = "agent-sources/expected.md"
	testSkillOrigin    = "skills/shared-root/shared-skill/SKILL.md"
	testSkillMD        = "---\nname: Shared Skill\ndescription: Shared skill fixture\n---\n# Shared Skill\n"
	testScriptPath     = "bin/tool.sh"
	testScriptContent  = "#!/bin/sh\necho fixture\n"
	testResourcePath   = "references/note.md"
	testResourceBody   = "resource\n"
	testRouterDocument = "# Chameleon Router\n\n| Path | Description | When | Unless |\n| --- | --- | --- | --- |\n"
	testAgentsPrefix   = "HEADER_SENTINEL\n"
	testAgentsSuffix   = "TAIL_SENTINEL\n"
)

func testSettingsJSONC() []byte {
	return []byte(`{
  // preserved user comment
  "$schema": "https://opencode.ai/config.json",
  "agents": {
    "expected-id": {
      "mode": "subagent",
      "model": "example/chat#high",
      "permissions": [
        { "action": "shell", "resource": "*", "effect": "deny" },
        { "action": "edit", "resource": "*", "effect": "ask" },
      ],
    },
  },
}
`)
}

func testMCPRegistry() harness.MCPRegistry {
	return harness.MCPRegistry{Servers: []harness.MCPServer{
		{
			ID:        testLocalMCPID,
			Transport: harness.MCPTransportStdio,
			Enabled:   false,
			Command:   []string{"/bin/sh", "-c", "echo fixture"},
			WorkingDirectory: harness.MCPWorkingDirectory{
				Kind: harness.MCPWorkingDirectoryRelative,
				Path: "tools",
			},
			Environment: map[string]harness.MCPValue{
				"PROBE_TOKEN": {Kind: harness.MCPValueEnvironment, Env: "PROBE_TOKEN", Prefix: "Bearer "},
				"LOG_LEVEL":   {Kind: harness.MCPValueLiteral, Literal: "info"},
			},
		},
		{
			ID:        "remote-headers",
			Transport: harness.MCPTransportHTTP,
			Enabled:   true,
			URL:       testMCPURL,
			Headers: map[string]harness.MCPValue{
				"X-Trace": {Kind: harness.MCPValueEnvironment, Env: "TRACE_ENV"},
			},
			Auth: harness.MCPAuth{
				Mode: harness.MCPAuthHeaders,
				Headers: map[string]harness.MCPEnvRef{
					"Authorization": {Env: "AUTH_TOKEN", Prefix: "Bearer "},
				},
			},
		},
		{
			ID:        "remote-oauth",
			Transport: harness.MCPTransportHTTP,
			Enabled:   false,
			URL:       "https://example.invalid/oauth",
			Headers: map[string]harness.MCPValue{
				"X-Mode": {Kind: harness.MCPValueLiteral, Literal: "trace"},
			},
		},
		{
			ID:        "remote-none",
			Transport: harness.MCPTransportHTTP,
			Enabled:   false,
			URL:       "https://example.invalid/none",
			Auth:      harness.MCPAuth{Mode: harness.MCPAuthNone},
		},
	}}
}

func validRenderInput(t *testing.T) synchronize.RenderInput {
	t.Helper()
	stageRoot := filepath.Join(t.TempDir(), "stage", "opencode")
	harnessRoot := filepath.Join(t.TempDir(), "harness")
	settings := testSettingsJSONC()
	return synchronize.RenderInput{
		StageRoot:      stageRoot,
		HarnessRoot:    harnessRoot,
		Manifest:       harness.Manifest{Markdown: testPolicy()},
		DeclaredAgents: []harness.PortableID{testAgentID, testDraftAgentID},
		Agents: []synchronize.AgentSource{{
			ID:          testAgentID,
			OriginPath:  testAgentOrigin,
			Description: testDescription,
			Body:        []byte(testBodySentinel),
		}},
		Rules: []synchronize.RuleSource{{
			Path: testRulePath,
			Raw:  []byte("---\ntype: Guidance\n---\nbody\n"),
		}},
		Skills: []synchronize.SkillView{{
			ID: testSkillID,
			Files: []synchronize.SkillFile{
				{
					Path:       "SKILL.md",
					OriginPath: testSkillOrigin,
					Content:    []byte(testSkillMD),
				},
				{
					Path:       testScriptPath,
					OriginPath: "skills/shared-root/shared-skill/" + testScriptPath,
					Content:    []byte(testScriptContent),
					Executable: true,
				},
				{
					Path:       testResourcePath,
					OriginPath: "skills/shared-root/shared-skill/" + testResourcePath,
					Content:    []byte(testResourceBody),
				},
			},
		}},
		SettingsPath:   testSettingsPath,
		Settings:       settings,
		HasSettings:    true,
		AgentsDocument: []byte(testAgentsPrefix + "<!-- chameleon:router:start -->\nmanaged\n<!-- chameleon:router:end -->\n" + testAgentsSuffix),
		RouterDocument: []byte(testRouterDocument),
		RouterMode:     harness.RouterFile,
		MCP:            testMCPRegistry(),
	}
}

func renderFiles(t *testing.T, input synchronize.RenderInput) map[string]synchronize.RenderedFile {
	t.Helper()
	result, err := opencode.NewRenderer().Render(input)
	require.NoError(t, err)
	require.Empty(t, diagnostic.Errors(result.Findings))
	files := make(map[string]synchronize.RenderedFile, len(result.Files))
	for _, file := range result.Files {
		files[file.Path] = file
	}
	return files
}

func TestRendererSerializesPolicyConfigAndMCPWithLiteralEnvRefs(t *testing.T) {
	input := validRenderInput(t)
	originalSettings := append([]byte(nil), input.Settings...)
	files := renderFiles(t, input)
	assert.Equal(t, originalSettings, input.Settings, "renderer changed settings input bytes")

	agentFile, ok := files["agents/"+testAgentID+".md"]
	require.True(t, ok, "missing native agent file")
	var frontmatter struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
		Mode        string `yaml:"mode"`
		Model       string `yaml:"model"`
		Permissions []struct {
			Action   string `yaml:"action"`
			Resource string `yaml:"resource"`
			Effect   string `yaml:"effect"`
		} `yaml:"permissions"`
	}
	headerEnd := bytes.Index(agentFile.Data, []byte("\n---\n"))
	require.Greater(t, headerEnd, 0)
	require.NoError(t, yamlv4.Unmarshal(agentFile.Data[len("---\n"):headerEnd+1], &frontmatter))
	assert.Equal(t, testAgentID, frontmatter.Name)
	assert.Equal(t, testDescription, frontmatter.Description)
	assert.Equal(t, "subagent", frontmatter.Mode)
	assert.Equal(t, "example/chat#high", frontmatter.Model)
	require.Len(t, frontmatter.Permissions, 2)
	assert.Equal(t, "shell", frontmatter.Permissions[0].Action)
	assert.Equal(t, "*", frontmatter.Permissions[0].Resource)
	assert.Equal(t, "deny", frontmatter.Permissions[0].Effect)
	assert.Equal(t, "edit", frontmatter.Permissions[1].Action)
	assert.Equal(t, "ask", frontmatter.Permissions[1].Effect)
	assert.Equal(t, []byte(testBodySentinel), agentFile.Data[headerEnd+len("\n---\n"):])
	assert.NotContains(t, files, "agents/"+testDraftAgentID+".md")

	assert.Equal(t, []byte("---\ntype: Guidance\n---\nbody\n"), files["chameleon/harness/"+testRulePath].Data)
	assert.NotContains(t, files, "chameleon/harness/guidance/guidance/ddd/go.md")
	assert.Equal(t, []byte(testRouterDocument), files["chameleon/harness/ROUTER.md"].Data)
	require.Contains(t, files, "chameleon/harness/AGENTS.md")
	assert.Equal(t, input.AgentsDocument, files["chameleon/harness/AGENTS.md"].Data)
	assert.Equal(t, []byte(testSkillMD), files["skills/"+testSkillID+"/SKILL.md"].Data)
	assert.True(t, files["skills/"+testSkillID+"/"+testScriptPath].Executable)
	assert.False(t, files["skills/"+testSkillID+"/"+testResourcePath].Executable)
	assert.Equal(t, []byte(testScriptContent), files["skills/"+testSkillID+"/"+testScriptPath].Data)
	assert.Equal(t, []byte(testResourceBody), files["skills/"+testSkillID+"/"+testResourcePath].Data)

	config := files["opencode.jsonc"].Data
	var document map[string]any
	require.NoError(t, json.Unmarshal(config, &document))
	assert.Equal(t, "https://opencode.ai/config.json", document["$schema"])
	instructions, ok := document["instructions"].([]any)
	require.True(t, ok)
	require.Len(t, instructions, 1)
	expectedInstruction := filepath.ToSlash(filepath.Join(input.StageRoot, "chameleon", "harness", "AGENTS.md"))
	assert.Equal(t, expectedInstruction, instructions[0])

	mcp, ok := document["mcp"].(map[string]any)
	require.True(t, ok)
	servers, ok := mcp["servers"].(map[string]any)
	require.True(t, ok)
	require.Len(t, servers, 4)

	local := serverMap(t, servers, testLocalMCPID)
	assert.Equal(t, "local", local["type"])
	assert.Equal(t, []any{"/bin/sh", "-c", "echo fixture"}, local["command"])
	assert.Equal(t, filepath.ToSlash(filepath.Join(input.HarnessRoot, "tools")), local["cwd"])
	environment, ok := local["environment"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Bearer {env:PROBE_TOKEN}", environment["PROBE_TOKEN"])
	assert.Equal(t, "info", environment["LOG_LEVEL"])
	assert.Equal(t, true, local["disabled"])
	assert.NotContains(t, local, "enabled")
	assert.NotContains(t, local, "timeout")

	remote := serverMap(t, servers, "remote-headers")
	assert.Equal(t, "remote", remote["type"])
	assert.Equal(t, testMCPURL, remote["url"])
	headers, ok := remote["headers"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "{env:TRACE_ENV}", headers["X-Trace"])
	assert.Equal(t, "Bearer {env:AUTH_TOKEN}", headers["Authorization"])
	assert.Equal(t, false, remote["oauth"])
	assert.Equal(t, false, remote["disabled"])

	oauth := serverMap(t, servers, "remote-oauth")
	assert.NotContains(t, oauth, "oauth")
	assert.Equal(t, true, oauth["disabled"])
	remoteHeaders, ok := oauth["headers"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "trace", remoteHeaders["X-Mode"])

	none := serverMap(t, servers, "remote-none")
	assert.Equal(t, false, none["oauth"])
	assert.NotContains(t, none, "headers")
}

func serverMap(t *testing.T, servers map[string]any, id string) map[string]any {
	t.Helper()
	server, ok := servers[id].(map[string]any)
	require.True(t, ok, "missing MCP server %s", id)
	return server
}

func TestRendererInlineModeOmitsRouterAndExpandedModel(t *testing.T) {
	input := validRenderInput(t)
	input.RouterMode = harness.RouterInline
	input.RouterDocument = nil
	input.Settings = []byte(`{
  "$schema": "https://opencode.ai/config.json",
  "agents": {
    "expected-id": {
      "model": {"providerID": "example", "model": "chat", "variant": "high"},
      "permissions": [],
    },
  },
}`)
	files := renderFiles(t, input)
	assert.NotContains(t, files, "chameleon/harness/ROUTER.md")
	require.Contains(t, files, "chameleon/harness/AGENTS.md")
	agentBytes := files["agents/"+testAgentID+".md"].Data
	assert.Contains(t, string(agentBytes), "providerID: example")
	assert.Contains(t, string(agentBytes), "model: chat")
	assert.Contains(t, string(agentBytes), "variant: high")
	assert.Contains(t, string(agentBytes), "permissions: []")
	assert.True(t, strings.HasPrefix(string(agentBytes), "---\n"))
}
