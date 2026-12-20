package opencode

import (
	"bytes"
	"errors"
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/tailscale/hujson"
)

var errInvalidEditedConfig = errors.New("edited OpenCode configuration is invalid")

func editInstruction(
	raw []byte,
	config *configFile,
	targetRoot string,
	desired desiredApply,
	receiptOwned bool,
) ([]byte, []diagnostic.Diagnostic, error) {
	value := desired.InstructionValue
	if value == "" {
		value = instructionValueFor(targetRoot, desired.InstructionPath)
	}
	state, findings := locateInstructions(config, value)
	if len(findings) > 0 {
		return raw, findings, nil
	}
	desiredRaw := []byte(jsonString(value))
	keyPath := configKey(config.filename, fieldInstructions)
	if receiptOwned {
		switch len(state.Matches) {
		case 0:
			return raw, []diagnostic.Diagnostic{targetError(
				codeOwnedMissing, keyPath, messageOwnedMissing, fixRestoreOwned,
			)}, nil
		case 1:
			if bytes.Equal(rawValueSpan(raw, state.Matches[0]), desiredRaw) {
				return raw, nil, nil
			}
			return replaceValue(raw, state.Matches[0], desiredRaw), nil, nil
		default:
			return raw, []diagnostic.Diagnostic{configUnsupported(keyPath)}, nil
		}
	}
	if len(state.Matches) > 0 {
		return raw, []diagnostic.Diagnostic{targetError(
			codeCollision, keyPath, messageCollision, fixCollision,
		)}, nil
	}
	if !state.Present {
		arrayValue := append(append([]byte{'['}, desiredRaw...), ']')
		return insertObjectMember(raw, config.doc, config.root, fieldInstructions, arrayValue), nil, nil
	}
	return appendArrayValue(raw, state.ArrayNode, state.Array, desiredRaw), nil, nil
}

func editMCP(
	config *configFile,
	receipt *ownershipReceipt,
	desired desiredApply,
) ([]byte, []diagnostic.Diagnostic, error) {
	desiredValues := make(map[string][]byte, len(desired.MCPServers))
	for _, server := range desired.MCPServers {
		desiredValues[string(server.ID)] = append([]byte(nil), server.Value...)
	}
	owned := make(map[string]bool, len(receiptMCPServers(receipt)))
	for _, entry := range receiptMCPServers(receipt) {
		owned[mcpEntryID(entry.Path)] = true
	}
	if len(desiredValues) == 0 && len(owned) == 0 {
		return config.raw, nil, nil
	}
	stale := make([]string, 0)
	for id := range owned {
		if _, wanted := desiredValues[id]; !wanted {
			stale = append(stale, id)
		}
	}
	sort.Strings(stale)
	current := config
	for _, id := range stale {
		state, findings := inspectMCPState(current, true)
		if len(findings) > 0 {
			return current.raw, findings, nil
		}
		if !state.ServersFound {
			return current.raw, []diagnostic.Diagnostic{ownedMissingMCP(current.filename, id)}, nil
		}
		entry, exists := state.ServersEntries[id]
		if !exists {
			return current.raw, []diagnostic.Diagnostic{ownedMissingMCP(current.filename, id)}, nil
		}
		updated := removeObjectMember(current.raw, state.ServersObject, entry.index)
		next, err := reparseConfig(current, updated)
		if err != nil {
			return nil, nil, err
		}
		current = next
	}
	desiredIDs := make([]string, 0, len(desiredValues))
	for id := range desiredValues {
		desiredIDs = append(desiredIDs, id)
	}
	sort.Strings(desiredIDs)
	for _, id := range desiredIDs {
		value := desiredValues[id]
		state, findings := inspectMCPState(current, true)
		if len(findings) > 0 {
			return current.raw, findings, nil
		}
		if owned[id] {
			updated, finding, err := editOwnedMCP(current, state, id, value)
			if err != nil || finding != nil {
				return updated, finding, err
			}
			if len(updated) > 0 {
				next, err := reparseConfig(current, updated)
				if err != nil {
					return nil, nil, err
				}
				current = next
			}
			continue
		}
		updated, finding, err := insertUnownedMCP(current, state, id, value)
		if err != nil || finding != nil {
			return updated, finding, err
		}
		next, err := reparseConfig(current, updated)
		if err != nil {
			return nil, nil, err
		}
		current = next
	}
	return current.raw, nil, nil
}

func editOwnedMCP(
	config *configFile,
	state mcpState,
	id string,
	value []byte,
) ([]byte, []diagnostic.Diagnostic, error) {
	if !state.ServersFound {
		return config.raw, []diagnostic.Diagnostic{ownedMissingMCP(config.filename, id)}, nil
	}
	entry, exists := state.ServersEntries[id]
	if !exists {
		return config.raw, []diagnostic.Diagnostic{ownedMissingMCP(config.filename, id)}, nil
	}
	span := rawValueSpan(config.raw, entry.value)
	if bytes.Equal(span, value) {
		return nil, nil, nil
	}
	return replaceValue(config.raw, entry.value, value), nil, nil
}

func insertUnownedMCP(
	config *configFile,
	state mcpState,
	id string,
	value []byte,
) ([]byte, []diagnostic.Diagnostic, error) {
	if state.Found && state.ServersFound {
		if _, exists := state.ServersEntries[id]; exists {
			return config.raw, []diagnostic.Diagnostic{targetError(
				codeCollision, configKey(config.filename, "mcp.servers."+id),
				messageCollision, fixCollision,
			)}, nil
		}
		return insertObjectMember(config.raw, state.ServersNode, state.ServersObject, id, value), nil, nil
	}
	current := config
	if !state.Found {
		working := insertObjectMember(current.raw, current.doc, current.root, fieldMCP, []byte(`{"servers":{}}`))
		next, err := reparseConfig(current, working)
		if err != nil {
			return nil, nil, err
		}
		current = next
		state, _ = inspectMCPState(current, true)
	}
	if !state.ServersFound {
		entry, found := current.member(fieldMCP)
		if !found {
			return nil, nil, errInvalidEditedConfig
		}
		object, ok := entry.value.Value.(*hujson.Object)
		if !ok {
			return nil, nil, errInvalidEditedConfig
		}
		working := insertObjectMember(current.raw, entry.value, object, "servers", []byte("{}"))
		next, err := reparseConfig(current, working)
		if err != nil {
			return nil, nil, err
		}
		current = next
		state, _ = inspectMCPState(current, true)
	}
	if !state.ServersFound || state.ServersObject == nil {
		return nil, nil, errInvalidEditedConfig
	}
	return insertObjectMember(current.raw, state.ServersNode, state.ServersObject, id, value), nil, nil
}

func receiptMCPServers(receipt *ownershipReceipt) []receiptMCP {
	if receipt == nil {
		return nil
	}
	return receipt.MCPServers
}

func ownedMissingMCP(filename, id string) diagnostic.Diagnostic {
	return targetError(
		codeOwnedMissing, configKey(filename, mcpServerPathPrefix+id),
		messageOwnedMissing, fixRestoreOwned,
	)
}

func reparseConfig(previous *configFile, raw []byte) (*configFile, error) {
	config, findings, err := parseConfigFile(previous.filename, raw)
	if err != nil {
		return nil, err
	}
	if len(findings) > 0 {
		return nil, errInvalidEditedConfig
	}
	config.mode = previous.mode
	return config, nil
}

func finalizeApplyConfig(
	targetRoot string,
	config *configFile,
	desired desiredApply,
) (reconcileResult, []diagnostic.Diagnostic) {
	result := reconcileResult{InstructionPath: desired.InstructionPath}
	if result.InstructionPath == "" {
		result.InstructionPath = ownedInstructionPath
	}
	findings := make([]diagnostic.Diagnostic, 0)
	value := desired.InstructionValue
	if value == "" {
		value = instructionValueFor(targetRoot, result.InstructionPath)
	}
	instructions, instructionFindings := locateInstructions(config, value)
	findings = append(findings, instructionFindings...)
	if len(instructionFindings) == 0 {
		if len(instructions.Matches) != 1 {
			findings = append(findings, configUnsupported(configKey(config.filename, fieldInstructions)))
		} else {
			result.InstructionSHA256 = sha256Hex(rawValueSpan(config.raw, instructions.Matches[0]))
		}
	}
	result.MCPServers = make([]receiptMCP, 0, len(desired.MCPServers))
	if len(desired.MCPServers) > 0 {
		state, mcpFindings := inspectMCPState(config, true)
		findings = append(findings, mcpFindings...)
		if len(mcpFindings) == 0 {
			for _, server := range desired.MCPServers {
				id := string(server.ID)
				keyPath := configKey(config.filename, mcpServerPathPrefix+id)
				entry, found := state.ServersEntries[id]
				if !state.ServersFound || !found {
					findings = append(findings, ownedMissingMCP(config.filename, id))
					continue
				}
				span := rawValueSpan(config.raw, entry.value)
				if !bytes.Equal(span, server.Value) {
					findings = append(findings, targetError(
						codeConfigDrift, keyPath, messageConfigDrift, fixConfigDrift,
					))
					continue
				}
				result.MCPServers = append(result.MCPServers, receiptMCP{
					Path:   mcpServerPathPrefix + id,
					SHA256: sha256Hex(span),
				})
			}
		}
	}
	sort.Slice(result.MCPServers, func(i, j int) bool { return result.MCPServers[i].Path < result.MCPServers[j].Path })
	return result, dedupeFindings(findings)
}
