package schema_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	schemaadapter "github.com/soulcodex/chameleon/internal/adapters/schema"
)

const (
	testAPI          = "chameleon.soulcodex.link/v1alpha"
	keyAPIVersion    = "api_version"
	keyTransport     = "transport"
	valueStdio       = "stdio"
	valueHTTP        = "streamable-http"
	keyCommand       = "command"
	keyLiteral       = "literal"
	keyEnv           = "env"
	keyURL           = "url"
	exampleURL       = "https://example.invalid/mcp"
	keyHeaders       = "headers"
	headerAuth       = "Authorization"
	valueLocal       = "local"
	keyScope         = "scope"
	keyID            = "id"
	localSkillID     = "local-skill"
	keyDeclaration   = "declaration_sha256"
	keySource        = "source"
	keyDestination   = "destination"
	keySchemaVersion = "schema_version"
	keyEntries       = "entries"
	exampleEnvName   = "EXAMPLE_TOKEN"
	exampleCommand   = "example-mcp"
	sharedScope      = "shared"
	keySourceType    = "type"
	keyMCP           = "mcp"
	keyServers       = "servers"
)

func newTestValidator(t *testing.T) *schemaadapter.Validator {
	t.Helper()
	validator, err := schemaadapter.NewValidator()
	require.NoError(t, err)
	return validator
}

func validStdioServer() map[string]any {
	return map[string]any{
		keyTransport: valueStdio,
		"enabled":    false,
		keyCommand:   []any{exampleCommand, "--stdio"},
		"cwd":        ".",
		"environment": map[string]any{
			"LOG_LEVEL":    map[string]any{keyLiteral: "info"},
			exampleEnvName: map[string]any{keyEnv: exampleEnvName},
		},
	}
}

func validHTTPServer() map[string]any {
	return map[string]any{
		keyTransport: valueHTTP,
		keyURL:       exampleURL,
		keyHeaders: map[string]any{
			"X-Trace": map[string]any{keyLiteral: "trace-value"},
		},
		"auth": map[string]any{
			"mode": keyHeaders,
			keyHeaders: map[string]any{
				headerAuth: map[string]any{keyEnv: exampleEnvName, "prefix": "Bearer "},
			},
		},
	}
}

func TestValidatorCompilesEmbeddedEntrypoints(t *testing.T) {
	validator := newTestValidator(t)
	manifest := map[string]any{keyAPIVersion: testAPI}
	issues, err := validator.ValidateManifest(manifest)
	require.NoError(t, err)
	assert.Empty(t, issues)
	issues, err = validator.ValidateManifest(map[string]any{keyAPIVersion: testAPI, "unknown": true})
	require.NoError(t, err)
	assert.NotEmpty(t, issues)

	standaloneStdio, err := validator.ValidateMCPServer(validStdioServer())
	require.NoError(t, err)
	assert.Empty(t, standaloneStdio)
	withID := func(id string, server map[string]any) map[string]any {
		copied := make(map[string]any, len(server)+1)
		for key, value := range server {
			copied[key] = value
		}
		copied[keyID] = id
		return copied
	}
	manifestWithMCP := map[string]any{
		keyAPIVersion: testAPI,
		keyMCP: map[string]any{
			keyServers: []any{
				withID(valueLocal, validStdioServer()),
				withID(valueRemote, validHTTPServer()),
			},
		},
	}
	issues, err = validator.ValidateManifest(manifestWithMCP)
	require.NoError(t, err)
	assert.Empty(t, issues)
	for _, invalid := range []map[string]any{
		{keyAPIVersion: testAPI, keyMCP: map[string]any{keyServers: map[string]any{valueLocal: validStdioServer()}}},
		{keyAPIVersion: testAPI, keyMCP: map[string]any{keyServers: []any{validStdioServer()}}},
	} {
		issues, err = validator.ValidateManifest(invalid)
		require.NoError(t, err)
		assert.NotEmpty(t, issues, "invalid MCP collection should be refused")
	}
}

func TestMCPSchemaAcceptsAndRefusesShapesWithoutValueLeak(t *testing.T) {
	validator := newTestValidator(t)
	secretURL := "SUPER_SECRET_URL_PASS"
	secretHeaderValue := "SUPER_SECRET_HEADER_LITERAL"

	invalid := []struct {
		name   string
		server map[string]any
	}{
		{
			name: "mixed transport fields",
			server: map[string]any{
				keyTransport: valueStdio,
				keyCommand:   []any{exampleCommand},
				keyURL:       exampleURL,
			},
		},
		{
			name:   "missing branch requirement",
			server: map[string]any{keyTransport: valueStdio},
		},
		{
			name: "http userinfo",
			server: map[string]any{
				keyTransport: valueHTTP,
				keyURL:       "https://user:" + secretURL + "@example.invalid/mcp",
			},
		},
		{
			name: "credential header in nonsecret headers",
			server: map[string]any{
				keyTransport: valueHTTP,
				keyURL:       exampleURL,
				keyHeaders:   map[string]any{headerAuth: map[string]any{keyLiteral: secretHeaderValue}},
			},
		},
		{
			name: "literal auth credential header",
			server: map[string]any{
				keyTransport: valueHTTP,
				keyURL:       exampleURL,
				"auth": map[string]any{
					"mode": keyHeaders,
					keyHeaders: map[string]any{
						headerAuth: map[string]any{keyLiteral: secretHeaderValue},
					},
				},
			},
		},
		{
			name: "unknown property",
			server: map[string]any{
				keyTransport: valueStdio,
				keyCommand:   []any{exampleCommand},
				"extraValue": secretHeaderValue,
			},
		},
		{
			name: "invalid uri format",
			server: map[string]any{
				keyTransport: valueHTTP,
				keyURL:       "https://[bad",
			},
		},
	}
	for _, testCase := range invalid {
		t.Run(testCase.name, func(t *testing.T) {
			standaloneIssues, err := validator.ValidateMCPServer(testCase.server)
			require.NoError(t, err)
			assert.NotEmpty(t, standaloneIssues)
			withID := make(map[string]any, len(testCase.server)+1)
			for key, value := range testCase.server {
				withID[key] = value
			}
			withID[keyID] = "selected"
			manifestIssues, err := validator.ValidateManifest(map[string]any{
				keyAPIVersion: testAPI,
				keyMCP:        map[string]any{keyServers: []any{withID}},
			})
			require.NoError(t, err)
			assert.NotEmpty(t, manifestIssues)
			for _, text := range []string{fmt.Sprintf("%#v", standaloneIssues), fmt.Sprintf("%#v", manifestIssues)} {
				assert.NotContains(t, text, secretURL, "schema issue leaked instance value")
				assert.NotContains(t, text, secretHeaderValue, "schema issue leaked instance value")
			}
		})
	}
}

func TestLockSchemaValidatesStructure(t *testing.T) {
	validator := newTestValidator(t)
	validEntry := map[string]any{
		keyScope:       sharedScope,
		keyID:          localSkillID,
		keyDeclaration: strings.Repeat("a", 64),
		keySource:      map[string]any{keySourceType: valueLocal, keyPathField: localSkillID},
		keyDestination: localSkillID,
		keyContentSHA:  strings.Repeat("b", 64),
	}
	validLock := map[string]any{
		keySchemaVersion: json.Number("1"),
		keyEntries:       []any{validEntry},
	}
	issues, err := validator.ValidateLock(validLock)
	require.NoError(t, err)
	assert.Empty(t, issues)
	invalid := []map[string]any{
		{keySchemaVersion: json.Number("2"), keyEntries: []any{}},
		{keySchemaVersion: json.Number("1"), keyEntries: []any{}, "extra": true},
		{keySchemaVersion: json.Number("1"), keyEntries: []any{map[string]any{
			keyScope: sharedScope, "id": localSkillID, keyDeclaration: strings.Repeat("a", 64),
			keySource: map[string]any{keySourceType: valueLocal, keyPathField: localSkillID}, keyDestination: localSkillID,
		}}},
		{keySchemaVersion: json.Number("1"), keyEntries: []any{map[string]any{
			keyScope: sharedScope, "id": "remote-skill", keyDeclaration: strings.Repeat("a", 64),
			keySource: map[string]any{
				keySourceType: valueGit, keyRepositoryField: "http://example.invalid/team/skills.git",
				keySkillPath: "skills/remote-skill", "resolved_commit": strings.Repeat("c", 40),
			},
			keyDestination: "remote-skill", keyContentSHA: strings.Repeat("b", 64),
		}}},
	}
	for index, lock := range invalid {
		issues, err := validator.ValidateLock(lock)
		require.NoError(t, err, "invalid lock %d", index)
		assert.NotEmpty(t, issues, "invalid lock %d should be refused", index)
	}
}
