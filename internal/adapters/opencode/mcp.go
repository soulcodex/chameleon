package opencode

import (
	"path/filepath"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type nativeScalar struct {
	text  string
	env   string
	isRef bool
}

func literalScalar(text string) nativeScalar {
	return nativeScalar{text: text}
}

func envRefScalar(prefix, env string) nativeScalar {
	return nativeScalar{text: prefix, env: env, isRef: true}
}

type nativeServer struct {
	ID          harness.PortableID
	Type        string
	Command     []string
	Cwd         string
	HasCwd      bool
	Environment map[string]nativeScalar
	URL         string
	Headers     map[string]nativeScalar
	OAuthFalse  bool
	Disabled    bool
}

func convertMCPServers(
	registry harness.MCPRegistry,
	harnessRoot string,
) ([]nativeServer, []diagnostic.Diagnostic) {
	servers := make([]nativeServer, 0, len(registry.Servers))
	findings := make([]diagnostic.Diagnostic, 0)
	seen := make(map[harness.PortableID]bool, len(registry.Servers))
	for _, server := range registry.Servers {
		if !harness.ValidPortableID(string(server.ID)) || seen[server.ID] {
			findings = append(findings, mcpFinding())
			continue
		}
		seen[server.ID] = true
		converted, ok := convertOneMCPServer(server, harnessRoot)
		if !ok {
			findings = append(findings, mcpFinding())
			continue
		}
		servers = append(servers, converted)
	}
	if len(findings) > 0 {
		return nil, findings
	}
	return servers, nil
}

func convertOneMCPServer(server harness.MCPServer, harnessRoot string) (nativeServer, bool) {
	result := nativeServer{ID: server.ID, Disabled: !server.Enabled}
	switch server.Transport {
	case harness.MCPTransportStdio:
		return convertLocalMCPServer(server, harnessRoot, result)
	case harness.MCPTransportHTTP:
		return convertRemoteMCPServer(server, result)
	default:
		return nativeServer{}, false
	}
}

func convertLocalMCPServer(
	server harness.MCPServer,
	harnessRoot string,
	result nativeServer,
) (nativeServer, bool) {
	if len(server.Command) == 0 {
		return nativeServer{}, false
	}
	result.Type = transportLocal
	result.Command = append([]string(nil), server.Command...)
	cwd, hasCwd, ok := resolveMCPCwd(server.WorkingDirectory, harnessRoot)
	if !ok {
		return nativeServer{}, false
	}
	result.Cwd = cwd
	result.HasCwd = hasCwd
	environment, ok := renderMCPValues(server.Environment)
	if !ok {
		return nativeServer{}, false
	}
	result.Environment = environment
	return result, true
}

func convertRemoteMCPServer(server harness.MCPServer, result nativeServer) (nativeServer, bool) {
	if server.URL == "" {
		return nativeServer{}, false
	}
	result.Type = transportRemote
	result.URL = server.URL
	headers, ok := renderHeaderValues(server.Headers)
	if !ok {
		return nativeServer{}, false
	}
	switch server.Auth.Mode {
	case harness.MCPAuthAbsent, harness.MCPAuthOAuth:
		result.Headers = headers
	case harness.MCPAuthHeaders:
		merged, ok := mergeAuthHeaders(headers, server.Auth.Headers)
		if !ok {
			return nativeServer{}, false
		}
		result.Headers = merged
		result.OAuthFalse = true
	case harness.MCPAuthNone:
		result.Headers = headers
		result.OAuthFalse = true
	default:
		return nativeServer{}, false
	}
	return result, true
}

func resolveMCPCwd(directory harness.MCPWorkingDirectory, harnessRoot string) (string, bool, bool) {
	switch directory.Kind {
	case harness.MCPWorkingDirectoryOmitted:
		return "", false, true
	case harness.MCPWorkingDirectoryRoot:
		return filepath.ToSlash(filepath.Clean(harnessRoot)), true, true
	case harness.MCPWorkingDirectoryRelative:
		if directory.Path == "" || !harness.ValidRelativePath(string(directory.Path)) {
			return "", false, false
		}
		resolved := filepath.Join(harnessRoot, filepath.FromSlash(string(directory.Path)))
		return filepath.ToSlash(filepath.Clean(resolved)), true, true
	default:
		return "", false, false
	}
}

func renderMCPValues(values map[string]harness.MCPValue) (map[string]nativeScalar, bool) {
	if len(values) == 0 {
		return nil, true
	}
	rendered := make(map[string]nativeScalar, len(values))
	for name, value := range values {
		text, ok := renderMCPValue(value)
		if !ok {
			return nil, false
		}
		rendered[name] = text
	}
	return rendered, true
}

func renderHeaderValues(values map[string]harness.MCPValue) (map[string]nativeScalar, bool) {
	rendered, ok := renderMCPValues(values)
	if !ok {
		return nil, false
	}
	seen := make(map[string]bool, len(rendered))
	for name := range rendered {
		key := strings.ToLower(name)
		if seen[key] {
			return nil, false
		}
		seen[key] = true
	}
	return rendered, true
}

func mergeAuthHeaders(
	headers map[string]nativeScalar,
	authHeaders map[string]harness.MCPEnvRef,
) (map[string]nativeScalar, bool) {
	merged := make(map[string]nativeScalar, len(headers)+len(authHeaders))
	seen := make(map[string]bool, len(headers))
	for name, value := range headers {
		key := strings.ToLower(name)
		if seen[key] {
			return nil, false
		}
		seen[key] = true
		merged[name] = value
	}
	for name, ref := range authHeaders {
		key := strings.ToLower(name)
		if seen[key] || ref.Env == "" {
			return nil, false
		}
		seen[key] = true
		merged[name] = envRefScalar(ref.Prefix, ref.Env)
	}
	return merged, true
}

func renderMCPValue(value harness.MCPValue) (nativeScalar, bool) {
	switch value.Kind {
	case harness.MCPValueEnvironment:
		if value.Env == "" {
			return nativeScalar{}, false
		}
		return envRefScalar(value.Prefix, value.Env), true
	case harness.MCPValueLiteral:
		return literalScalar(value.Literal), true
	default:
		return nativeScalar{}, false
	}
}

func mcpFinding() diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeUnsupportedMCP, harness.ManifestFileName, diagnostic.Position{},
		messageUnsupportedMCP, fixFixMCP,
	)
}
