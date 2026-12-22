package opencode

import (
	"path/filepath"
	"strings"

	"github.com/tailscale/hujson"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func instructionValueFor(targetRoot, relative string) string {
	return filepath.ToSlash(filepath.Join(targetRoot, filepath.FromSlash(relative)))
}

type instructionState struct {
	Present   bool
	ArrayNode hujson.Value
	Array     *hujson.Array
	Matches   []hujson.Value
}

func locateInstructions(config *configFile, expected string) (instructionState, []diagnostic.Diagnostic) {
	entry, found := config.member(fieldInstructions)
	if !found {
		return instructionState{}, nil
	}
	array, ok := entry.value.Value.(*hujson.Array)
	if !ok {
		return instructionState{}, []diagnostic.Diagnostic{
			configUnsupported(configKey(config.filename, fieldInstructions)),
		}
	}
	state := instructionState{Present: true, ArrayNode: entry.value, Array: array, Matches: make([]hujson.Value, 0)}
	for _, element := range array.Elements {
		value, ok := literalString(element.Value)
		if ok && value == expected {
			state.Matches = append(state.Matches, element)
		}
	}
	return state, nil
}

func rawValueSpan(raw []byte, value hujson.Value) []byte {
	return raw[value.StartOffset:value.EndOffset]
}

type mcpState struct {
	Found          bool
	RootNode       hujson.Value
	RootEntries    map[string]objectEntry
	ServersFound   bool
	ServersNode    hujson.Value
	ServersObject  *hujson.Object
	ServersEntries map[string]objectEntry
}

func inspectMCPState(config *configFile) (mcpState, []diagnostic.Diagnostic) {
	entry, found := config.member(fieldMCP)
	if !found {
		return mcpState{}, nil
	}
	object, ok := entry.value.Value.(*hujson.Object)
	if !ok {
		return mcpState{}, []diagnostic.Diagnostic{configUnsupported(configKey(config.filename, fieldMCP))}
	}
	entries, ok := objectMemberMap(object)
	if !ok {
		return mcpState{}, []diagnostic.Diagnostic{configUnsupported(configKey(config.filename, fieldMCP))}
	}
	state := mcpState{Found: true, RootNode: entry.value, RootEntries: entries}
	servers, serversFound := entries["servers"]
	if !serversFound {
		return state, nil
	}
	if directLegacyMCP(servers.value) || enabledOnlyMCP(servers.value) {
		return mcpState{}, []diagnostic.Diagnostic{configUnsupported(configKey(config.filename, fieldMCPServers))}
	}
	serversObject, ok := servers.value.Value.(*hujson.Object)
	if !ok {
		return mcpState{}, []diagnostic.Diagnostic{configUnsupported(configKey(config.filename, fieldMCPServers))}
	}
	serverEntries, ok := objectMemberMap(serversObject)
	if !ok {
		return mcpState{}, []diagnostic.Diagnostic{configUnsupported(configKey(config.filename, fieldMCPServers))}
	}
	state.ServersFound = true
	state.ServersNode = servers.value
	state.ServersObject = serversObject
	state.ServersEntries = serverEntries
	return state, nil
}

func directLegacyMCP(value hujson.Value) bool {
	object, ok := value.Value.(*hujson.Object)
	if !ok {
		return false
	}
	entries, ok := objectMemberMap(object)
	if !ok {
		return false
	}
	typeEntry, found := entries["type"]
	if !found {
		return false
	}
	text, ok := literalString(typeEntry.value.Value)
	return ok && (text == transportLocal || text == transportRemote)
}

func enabledOnlyMCP(value hujson.Value) bool {
	object, ok := value.Value.(*hujson.Object)
	if !ok {
		return false
	}
	entries, ok := objectMemberMap(object)
	if !ok {
		return false
	}
	if _, hasType := entries["type"]; hasType {
		return false
	}
	enabled, found := entries["enabled"]
	if !found {
		return false
	}
	literal, ok := enabled.value.Value.(hujson.Literal)
	return ok && (literal.Kind() == 't' || literal.Kind() == 'f')
}

func legacyMCPCollision(state mcpState, id string) bool {
	if !state.Found {
		return false
	}
	entry, found := state.RootEntries[id]
	if !found || id == fieldServers {
		return false
	}
	if id == "timeout" && !directLegacyMCP(entry.value) {
		return false
	}
	return true
}

func unownedMCPCollisionFindings(config *configFile, state mcpState, ids []string) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	for _, id := range ids {
		if legacyMCPCollision(state, id) {
			findings = append(findings, targetError(
				codeCollision, configKey(config.filename, "mcp."+id),
				messageCollision, fixCollision,
			))
		}
		if state.ServersFound {
			if _, exists := state.ServersEntries[id]; exists {
				findings = append(findings, targetError(
					codeCollision, configKey(config.filename, "mcp.servers."+id),
					messageCollision, fixCollision,
				))
			}
		}
	}
	return findings
}

const mcpServerPathPrefix = "mcp.servers."

func mcpEntryID(path string) string {
	return strings.TrimPrefix(path, mcpServerPathPrefix)
}
