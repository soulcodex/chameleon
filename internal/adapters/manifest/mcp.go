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
	messageMCPTransport   = "MCP server transport must be stdio or streamable-http."
	messageMCPDeclaration = "MCP declaration field does not match the selected transport or auth shape."
	fixMCPDeclaration     = "Use the documented MCP transport, credential and path fields."
	messageMCPValue       = "MCP value must be a structured environment reference or explicit nonsecret literal."
	messageMCPAuthHeader  = "Credential-bearing MCP auth headers must use structured environment references."
	fixMCPValue           = "Use {env: NAME, prefix: optional string} or an explicit nonsecret {literal: string}."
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
	server, valid := decoder.decodeMCPServer(root, "", false)
	if !valid {
		return harness.MCPServer{}, decoder.findings, nil
	}
	return server, nil, nil
}

func (d *decoder) decodeMCP(root map[string]any) {
	registry, ok := root["mcp"].(map[string]any)
	if !ok {
		return
	}
	rawServers, ok := registry["servers"].([]any)
	if !ok {
		return
	}
	servers := make([]harness.MCPServer, 0, len(rawServers))
	for index, item := range rawServers {
		raw, ok := item.(map[string]any)
		if !ok {
			continue
		}
		server, valid := d.decodeMCPServer(raw, "/mcp/servers/"+itoa(index), true)
		if valid {
			servers = append(servers, server)
		}
	}
	d.manifest.MCP.Servers = servers
}

func (d *decoder) decodeMCPServer(raw map[string]any, pointer string, requireID bool) (harness.MCPServer, bool) {
	server := harness.MCPServer{}
	rawID, hasID := raw["id"]
	if hasID {
		id, err := harness.ParsePortableID(stringValue(rawID))
		if err != nil {
			d.add(pointer+"/id", messageMCPID, fixMCPID)
			return harness.MCPServer{}, false
		}
		server.ID = id
	} else if requireID {
		d.add(pointer+"/id", messageMCPID, fixMCPID)
		return harness.MCPServer{}, false
	}
	server.Transport = harness.MCPTransport(stringValue(raw["transport"]))
	if enabled, ok := raw[keyEnabled].(bool); ok {
		server.Enabled = enabled
	}
	switch server.Transport {
	case harness.MCPTransportStdio:
		return d.decodeStdio(raw, pointer, server)
	case harness.MCPTransportHTTP:
		return d.decodeHTTP(raw, pointer, server)
	default:
		d.add(pointer+"/transport", messageMCPTransport, fixMCPDeclaration)
		return harness.MCPServer{}, false
	}
}

func (d *decoder) decodeStdio(raw map[string]any, pointer string, server harness.MCPServer) (harness.MCPServer, bool) {
	items, ok := raw["command"].([]any)
	if !ok || len(items) == 0 {
		d.add(pointer+"/command", messageMCPDeclaration, fixMCPDeclaration)
		return harness.MCPServer{}, false
	}
	server.Command = make([]string, 0, len(items))
	for _, item := range items {
		text, ok := item.(string)
		if !ok {
			d.add(pointer+"/command", messageMCPDeclaration, fixMCPDeclaration)
			return harness.MCPServer{}, false
		}
		server.Command = append(server.Command, text)
	}
	if rawCwd, exists := raw["cwd"]; exists {
		cwd, ok := rawCwd.(string)
		if !ok {
			d.add(pointer+"/cwd", messageMCPDeclaration, fixMCPDeclaration)
			return harness.MCPServer{}, false
		}
		if cwd == "." {
			server.WorkingDirectory = harness.MCPWorkingDirectory{Set: true, Root: true}
		} else {
			rel, err := harness.ParseRelativePath(cwd)
			if err != nil {
				d.add(pointer+"/cwd", messageMCPDeclaration, fixMCPDeclaration)
				return harness.MCPServer{}, false
			}
			server.WorkingDirectory = harness.MCPWorkingDirectory{Set: true, Path: rel}
		}
	}
	if rawEnv, exists := raw["environment"]; exists {
		values, valid := d.decodeMCPValues(rawEnv, pointer+"/environment")
		if !valid {
			return harness.MCPServer{}, false
		}
		server.Environment = values
	}
	return server, true
}

func (d *decoder) decodeHTTP(raw map[string]any, pointer string, server harness.MCPServer) (harness.MCPServer, bool) {
	server.URL = stringValue(raw["url"])
	if rawHeaders, exists := raw["headers"]; exists {
		values, valid := d.decodeMCPValues(rawHeaders, pointer+"/headers")
		if !valid {
			return harness.MCPServer{}, false
		}
		server.Headers = values
	}
	if rawAuth, exists := raw["auth"]; exists {
		authMap, ok := rawAuth.(map[string]any)
		if !ok {
			d.add(pointer+"/auth", messageMCPDeclaration, fixMCPDeclaration)
			return harness.MCPServer{}, false
		}
		auth, valid := d.decodeMCPAuth(authMap, pointer+"/auth")
		if !valid {
			return harness.MCPServer{}, false
		}
		server.Auth = auth
	}
	return server, true
}

func (d *decoder) decodeMCPValues(raw any, pointer string) (map[string]harness.MCPValue, bool) {
	values, ok := raw.(map[string]any)
	if !ok {
		d.add(pointer, messageMCPValue, fixMCPValue)
		return nil, false
	}
	decoded := make(map[string]harness.MCPValue, len(values))
	for name, rawValue := range values {
		valueMap, ok := rawValue.(map[string]any)
		if !ok {
			d.add(pointer+"/"+name, messageMCPValue, fixMCPValue)
			return nil, false
		}
		value, valid := d.decodeMCPValue(valueMap, pointer+"/"+name, true)
		if !valid {
			return nil, false
		}
		decoded[name] = value
	}
	return decoded, true
}

func (d *decoder) decodeMCPValue(raw map[string]any, pointer string, allowLiteral bool) (harness.MCPValue, bool) {
	if rawEnv, exists := raw["env"]; exists {
		name, ok := rawEnv.(string)
		if !ok || name == "" {
			d.add(pointer, messageMCPValue, fixMCPValue)
			return harness.MCPValue{}, false
		}
		value := harness.MCPValue{Kind: harness.MCPValueEnvironment, Env: name}
		if prefix, ok := raw["prefix"].(string); ok {
			value.Prefix = prefix
		}
		return value, true
	}
	if rawLiteral, exists := raw["literal"]; exists {
		if !allowLiteral {
			d.add(pointer, messageMCPAuthHeader, fixMCPValue)
			return harness.MCPValue{}, false
		}
		literal, ok := rawLiteral.(string)
		if !ok {
			d.add(pointer, messageMCPValue, fixMCPValue)
			return harness.MCPValue{}, false
		}
		return harness.MCPValue{Kind: harness.MCPValueLiteral, Literal: literal}, true
	}
	d.add(pointer, messageMCPValue, fixMCPValue)
	return harness.MCPValue{}, false
}

func (d *decoder) decodeMCPAuth(raw map[string]any, pointer string) (harness.MCPAuth, bool) {
	switch harness.MCPAuthMode(stringValue(raw["mode"])) {
	case harness.MCPAuthOAuth:
		return harness.MCPAuth{Mode: harness.MCPAuthOAuth}, true
	case harness.MCPAuthNone:
		return harness.MCPAuth{Mode: harness.MCPAuthNone}, true
	case harness.MCPAuthHeaders:
		rawHeaders, ok := raw["headers"].(map[string]any)
		if !ok {
			d.add(pointer+"/headers", messageMCPAuthHeader, fixMCPValue)
			return harness.MCPAuth{}, false
		}
		headers := make(map[string]harness.MCPEnvRef, len(rawHeaders))
		for name, rawHeader := range rawHeaders {
			headerMap, ok := rawHeader.(map[string]any)
			if !ok {
				d.add(pointer+"/headers/"+name, messageMCPAuthHeader, fixMCPValue)
				return harness.MCPAuth{}, false
			}
			value, valid := d.decodeMCPValue(headerMap, pointer+"/headers/"+name, false)
			if !valid {
				return harness.MCPAuth{}, false
			}
			headers[name] = harness.MCPEnvRef{Env: value.Env, Prefix: value.Prefix}
		}
		return harness.MCPAuth{Mode: harness.MCPAuthHeaders, Headers: headers}, true
	default:
		d.add(pointer+"/mode", messageMCPDeclaration, fixMCPDeclaration)
		return harness.MCPAuth{}, false
	}
}
