package schema_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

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
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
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
	if err != nil || len(issues) != 0 {
		t.Fatalf("minimal manifest issues = %#v, err = %v", issues, err)
	}
	issues, err = validator.ValidateManifest(map[string]any{keyAPIVersion: testAPI, "unknown": true})
	if err != nil || len(issues) == 0 {
		t.Fatalf("unknown manifest field issues = %#v, err = %v", issues, err)
	}

	standaloneStdio, err := validator.ValidateMCPServer(validStdioServer())
	if err != nil || len(standaloneStdio) != 0 {
		t.Fatalf("standalone stdio issues = %#v, err = %v", standaloneStdio, err)
	}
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
				withID("local", validStdioServer()),
				withID("remote", validHTTPServer()),
			},
		},
	}
	issues, err = validator.ValidateManifest(manifestWithMCP)
	if err != nil || len(issues) != 0 {
		t.Fatalf("manifest MCP issues = %#v, err = %v", issues, err)
	}
	for _, invalid := range []map[string]any{
		{keyAPIVersion: testAPI, keyMCP: map[string]any{keyServers: map[string]any{"local": validStdioServer()}}},
		{keyAPIVersion: testAPI, keyMCP: map[string]any{keyServers: []any{validStdioServer()}}},
	} {
		issues, err = validator.ValidateManifest(invalid)
		if err != nil || len(issues) == 0 {
			t.Fatalf("invalid MCP collection issues = %#v, err = %v, want refusal", issues, err)
		}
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
			if err != nil || len(standaloneIssues) == 0 {
				t.Fatalf("standalone issues = %#v, err = %v, want refusal", standaloneIssues, err)
			}
			withID := make(map[string]any, len(testCase.server)+1)
			for key, value := range testCase.server {
				withID[key] = value
			}
			withID[keyID] = "selected"
			manifestIssues, err := validator.ValidateManifest(map[string]any{
				keyAPIVersion: testAPI,
				keyMCP:        map[string]any{keyServers: []any{withID}},
			})
			if err != nil || len(manifestIssues) == 0 {
				t.Fatalf("manifest issues = %#v, err = %v, want refusal", manifestIssues, err)
			}
			for _, text := range []string{fmt.Sprintf("%#v", standaloneIssues), fmt.Sprintf("%#v", manifestIssues)} {
				if strings.Contains(text, secretURL) || strings.Contains(text, secretHeaderValue) {
					t.Fatalf("schema issue leaked instance value: %s", text)
				}
			}
		})
	}
}

func TestLockSchemaValidatesStructure(t *testing.T) {
	validator := newTestValidator(t)
	validEntry := map[string]any{
		keyScope:         sharedScope,
		keyID:            localSkillID,
		keyDeclaration:   strings.Repeat("a", 64),
		keySource:        map[string]any{keySourceType: valueLocal, "path": localSkillID},
		keyDestination:   localSkillID,
		"content_sha256": strings.Repeat("b", 64),
	}
	validLock := map[string]any{
		keySchemaVersion: json.Number("1"),
		keyEntries:       []any{validEntry},
	}
	issues, err := validator.ValidateLock(validLock)
	if err != nil || len(issues) != 0 {
		t.Fatalf("valid lock issues = %#v, err = %v", issues, err)
	}
	invalid := []map[string]any{
		{keySchemaVersion: json.Number("2"), keyEntries: []any{}},
		{keySchemaVersion: json.Number("1"), keyEntries: []any{}, "extra": true},
		{keySchemaVersion: json.Number("1"), keyEntries: []any{map[string]any{
			keyScope: sharedScope, "id": localSkillID, keyDeclaration: strings.Repeat("a", 64),
			keySource: map[string]any{keySourceType: valueLocal, "path": localSkillID}, keyDestination: localSkillID,
		}}},
		{keySchemaVersion: json.Number("1"), keyEntries: []any{map[string]any{
			keyScope: sharedScope, "id": "remote-skill", keyDeclaration: strings.Repeat("a", 64),
			keySource: map[string]any{
				keySourceType: "git", "repository": "http://example.invalid/team/skills.git",
				"skill_path": "skills/remote-skill", "resolved_commit": strings.Repeat("c", 40),
			},
			keyDestination: "remote-skill", "content_sha256": strings.Repeat("b", 64),
		}}},
	}
	for index, lock := range invalid {
		issues, err := validator.ValidateLock(lock)
		if err != nil || len(issues) == 0 {
			t.Fatalf("invalid lock %d issues = %#v, err = %v, want refusal", index, issues, err)
		}
	}
}
