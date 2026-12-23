package mcp

import (
	"fmt"
	"net/netip"
	"net/url"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeEnvironmentMissing = "mcp.environment_missing"
	codeInsecureHTTP       = "mcp.insecure_http"
	codeCwdMissing         = "mcp.cwd_missing"
	codeCwdNotDirectory    = "mcp.cwd_not_directory"
	codeCwdEscape          = "mcp.cwd_escape"

	messageEnabledEnv  = "Enabled MCP server requires environment variable %s, which is not present in the process environment."
	messageDisabledEnv = "Disabled MCP server references environment variable %s, which is not present in the process environment."
	messageInsecure    = "MCP server %s uses plain HTTP for a non-loopback host."
	messageCwdMissing  = "MCP server %s declares a stdio working directory that is missing under the harness root."
	messageCwdNotDir   = "MCP server %s declares a stdio working directory that is not a directory."
	messageCwdEscape   = "MCP server %s declares a stdio working directory that escapes the harness root through a link."

	fixEnabledEnv  = "Set the environment variable before enabling the server, or disable the declaration."
	fixDisabledEnv = "Provide the environment variable in the harness process environment before enabling the server."
	fixInsecure    = "Use HTTPS for a non-loopback endpoint or intentionally configure a loopback host."
	fixCwd         = "Create a real directory inside the harness at the supplied contained cwd, or correct cwd."
)

// Findings reports structural cwd containment errors, environment-name
// availability and non-loopback plain HTTP warnings without values or probes.
func Findings(registry harness.MCPRegistry, presence EnvPresence, dirs map[harness.PortableID]DirectoryState) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	for _, server := range registry.Servers {
		findings = append(findings, cwdFindings(server, dirs)...)
		findings = append(findings, environmentFindings(server, presence)...)
		findings = append(findings, insecureHTTPFindings(server)...)
	}
	return findings
}

func cwdFindings(server harness.MCPServer, dirs map[harness.PortableID]DirectoryState) []diagnostic.Diagnostic {
	if server.Transport != harness.MCPTransportStdio || server.WorkingDirectory.Kind != harness.MCPWorkingDirectoryRelative {
		return nil
	}
	state, probed := dirs[server.ID]
	if !probed || state == DirectoryPresent {
		return nil
	}
	var code, message string
	switch state {
	case DirectoryMissing:
		code, message = codeCwdMissing, fmt.Sprintf(messageCwdMissing, server.ID)
	case DirectoryNotDirectory:
		code, message = codeCwdNotDirectory, fmt.Sprintf(messageCwdNotDir, server.ID)
	default:
		code, message = codeCwdEscape, fmt.Sprintf(messageCwdEscape, server.ID)
	}
	return []diagnostic.Diagnostic{diagnostic.NewError(
		code, harness.ManifestFileName, diagnostic.Position{}, message, fixCwd,
	)}
}

func environmentFindings(server harness.MCPServer, presence EnvPresence) []diagnostic.Diagnostic {
	names := referencedEnvNames(server)
	if len(names) == 0 {
		return nil
	}
	findings := make([]diagnostic.Diagnostic, 0, len(names))
	for _, name := range names {
		if presence.Has(name) {
			continue
		}
		if server.Enabled {
			findings = append(findings, diagnostic.NewError(
				codeEnvironmentMissing, harness.ManifestFileName, diagnostic.Position{},
				fmt.Sprintf(messageEnabledEnv, name), fixEnabledEnv,
			))
			continue
		}
		findings = append(findings, diagnostic.NewWarning(
			codeEnvironmentMissing, harness.ManifestFileName, diagnostic.Position{},
			fmt.Sprintf(messageDisabledEnv, name), fixDisabledEnv,
		))
	}
	return findings
}

func referencedEnvNames(server harness.MCPServer) []string {
	names := make(map[string]bool)
	switch server.Transport {
	case harness.MCPTransportStdio:
		collectValueEnvNames(server.Environment, names)
	case harness.MCPTransportHTTP:
		collectValueEnvNames(server.Headers, names)
		if server.Auth.Mode == harness.MCPAuthHeaders {
			for _, ref := range server.Auth.Headers {
				if ref.Env != "" {
					names[ref.Env] = true
				}
			}
		}
	}
	ordered := make([]string, 0, len(names))
	for name := range names {
		ordered = append(ordered, name)
	}
	sort.Strings(ordered)
	return ordered
}

func collectValueEnvNames(values map[string]harness.MCPValue, names map[string]bool) {
	for _, value := range values {
		if value.Kind == harness.MCPValueEnvironment && value.Env != "" {
			names[value.Env] = true
		}
	}
}

func insecureHTTPFindings(server harness.MCPServer) []diagnostic.Diagnostic {
	if server.Transport != harness.MCPTransportHTTP {
		return nil
	}
	parsed, err := url.Parse(server.URL)
	if err != nil || parsed.Scheme != "http" {
		return nil
	}
	if isLoopbackHost(parsed.Hostname()) {
		return nil
	}
	return []diagnostic.Diagnostic{diagnostic.NewWarning(
		codeInsecureHTTP, harness.ManifestFileName, diagnostic.Position{},
		fmt.Sprintf(messageInsecure, server.ID), fixInsecure,
	)}
}

func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	address, err := netip.ParseAddr(host)
	return err == nil && address.IsLoopback()
}
