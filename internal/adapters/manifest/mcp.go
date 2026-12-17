package manifest

import (
	"errors"
	"fmt"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeMCPSchemaInvalid  = "mcp.schema_invalid"
	codeMCPInvalidValue   = "mcp.invalid_value"
	messageMCPSchema      = "MCP server declaration violates the embedded JSON Schema constraint %s."
	fixMCPSchema          = "Update the MCP declaration to satisfy schemas/mcp-server.schema.json."
	messageMCPID          = "MCP server id must be a portable lower-case identifier."
	fixMCPID              = "Use a lower-case portable id beginning with a letter."
	messageMCPDeclaration = "MCP declaration field does not match the selected transport or auth shape."
	fixMCPDeclaration     = "Use the documented MCP transport, credential and path fields."
)

// ServerParser parses standalone MCP server declarations through the shared canonical definition.
type ServerParser struct {
	validator *schema.Validator
}

// NewServerParser constructs a parser bound to the embedded schema validator.
func NewServerParser(validator *schema.Validator) *ServerParser {
	return &ServerParser{validator: validator}
}

// ParseServer parses one standalone harness-relative YAML server object.
func (p *ServerParser) ParseServer(data []byte, path string) (harness.MCPServer, []diagnostic.Diagnostic, error) {
	if p == nil || p.validator == nil {
		return harness.MCPServer{}, nil, errors.New("MCP server parser requires a schema validator")
	}
	node, parseFindings := yaml.Parse(data, path)
	if len(parseFindings) > 0 {
		return harness.MCPServer{}, parseFindings, nil
	}
	projection, projectionFindings := yaml.ProjectJSON(node, path)
	if len(projectionFindings) > 0 {
		return harness.MCPServer{}, projectionFindings, nil
	}
	issues, err := p.validator.ValidateMCPServer(projection.Value)
	if err != nil {
		return harness.MCPServer{}, nil, err
	}
	if len(issues) > 0 {
		findings := make([]diagnostic.Diagnostic, 0, len(issues))
		for _, issue := range issues {
			findings = append(findings, diagnostic.NewError(
				codeMCPSchemaInvalid, path, positionFor(projection.Positions, issue.InstancePath),
				fmt.Sprintf(messageMCPSchema, issue.Keyword), fixMCPSchema,
			))
		}
		return harness.MCPServer{}, findings, nil
	}
	root, ok := projection.Value.(map[string]any)
	if !ok {
		return harness.MCPServer{}, []diagnostic.Diagnostic{diagnostic.NewError(
			codeMCPSchemaInvalid, path, diagnostic.Position{}, "MCP server declaration must be a mapping.", fixMCPSchema,
		)}, nil
	}
	decoder := decoder{path: path, positions: projection.Positions, invalidCode: codeMCPInvalidValue}
	server, valid := decoder.decodeMCPServer(root, "")
	if !valid {
		return harness.MCPServer{}, decoder.findings, nil
	}
	return server, nil, nil
}

func (d *decoder) decodeMCP(root map[string]any) {
	registryValue, exists := root["mcp"]
	if !exists {
		return
	}
	registry := registryValue.(map[string]any)
	serversValue, exists := registry["servers"]
	if !exists {
		return
	}
	rawServers := serversValue.([]any)
	servers := make([]harness.MCPServer, 0, len(rawServers))
	for index, item := range rawServers {
		raw := item.(map[string]any)
		server, valid := d.decodeMCPServer(raw, "/mcp/servers/"+itoa(index))
		if valid {
			servers = append(servers, server)
		}
	}
	d.manifest.MCP.Servers = servers
}

func (d *decoder) decodeMCPServer(raw map[string]any, pointer string) (harness.MCPServer, bool) {
	server := harness.MCPServer{}
	if rawID, exists := raw["id"]; exists {
		id, err := harness.ParsePortableID(rawID.(string))
		if err != nil {
			d.add(pointer+"/id", messageMCPID, fixMCPID)
			return harness.MCPServer{}, false
		}
		server.ID = id
	}
	server.Transport = harness.MCPTransport(raw["transport"].(string))
	if rawEnabled, exists := raw[keyEnabled]; exists {
		server.Enabled = rawEnabled.(bool)
	}
	if server.Transport == harness.MCPTransportHTTP {
		return decodeHTTP(raw, server), true
	}
	return d.decodeStdio(raw, pointer, server)
}

func (d *decoder) decodeStdio(raw map[string]any, pointer string, server harness.MCPServer) (harness.MCPServer, bool) {
	items := raw["command"].([]any)
	server.Command = make([]string, 0, len(items))
	for _, item := range items {
		server.Command = append(server.Command, item.(string))
	}
	if rawCwd, exists := raw["cwd"]; exists {
		cwd := rawCwd.(string)
		if cwd == "." {
			server.WorkingDirectory = harness.MCPWorkingDirectory{Kind: harness.MCPWorkingDirectoryRoot}
		} else {
			rel, err := harness.ParseRelativePath(cwd)
			if err != nil {
				d.add(pointer+"/cwd", messageMCPDeclaration, fixMCPDeclaration)
				return harness.MCPServer{}, false
			}
			server.WorkingDirectory = harness.MCPWorkingDirectory{Kind: harness.MCPWorkingDirectoryRelative, Path: rel}
		}
	}
	if rawEnv, exists := raw["environment"]; exists {
		server.Environment = decodeMCPValues(rawEnv.(map[string]any))
	}
	return server, true
}

func decodeHTTP(raw map[string]any, server harness.MCPServer) harness.MCPServer {
	server.URL = raw["url"].(string)
	if rawHeaders, exists := raw["headers"]; exists {
		server.Headers = decodeMCPValues(rawHeaders.(map[string]any))
	}
	if rawAuth, exists := raw["auth"]; exists {
		server.Auth = decodeMCPAuth(rawAuth.(map[string]any))
	}
	return server
}

func decodeMCPValues(raw map[string]any) map[string]harness.MCPValue {
	decoded := make(map[string]harness.MCPValue, len(raw))
	for name, rawValue := range raw {
		decoded[name] = decodeMCPValue(rawValue.(map[string]any))
	}
	return decoded
}

func decodeMCPValue(raw map[string]any) harness.MCPValue {
	if _, exists := raw["env"]; exists {
		ref := decodeMCPEnvRef(raw)
		return harness.MCPValue{Kind: harness.MCPValueEnvironment, Env: ref.Env, Prefix: ref.Prefix}
	}
	return harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: raw["literal"].(string)}
}

func decodeMCPEnvRef(raw map[string]any) harness.MCPEnvRef {
	ref := harness.MCPEnvRef{Env: raw["env"].(string)}
	if rawPrefix, exists := raw["prefix"]; exists {
		ref.Prefix = rawPrefix.(string)
	}
	return ref
}

func decodeMCPAuth(raw map[string]any) harness.MCPAuth {
	switch harness.MCPAuthMode(raw["mode"].(string)) {
	case harness.MCPAuthOAuth:
		return harness.MCPAuth{Mode: harness.MCPAuthOAuth}
	case harness.MCPAuthHeaders:
		rawHeaders := raw["headers"].(map[string]any)
		headers := make(map[string]harness.MCPEnvRef, len(rawHeaders))
		for name, rawHeader := range rawHeaders {
			headers[name] = decodeMCPEnvRef(rawHeader.(map[string]any))
		}
		return harness.MCPAuth{Mode: harness.MCPAuthHeaders, Headers: headers}
	default:
		return harness.MCPAuth{Mode: harness.MCPAuthNone}
	}
}
