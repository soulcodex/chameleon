package opencode

import (
	"context"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// configReconciler owns OpenCode JSONC loading, ownership checks, collision rules and finite edits.
type configReconciler struct{}

// newConfigReconciler constructs the OpenCode configuration reconciler.
func newConfigReconciler() *configReconciler {
	return &configReconciler{}
}

// Inspect validates selected configuration ownership and collisions without writing.
func (r *configReconciler) inspect(
	ctx context.Context,
	input inspectInput,
) ([]diagnostic.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if input.Reader == nil {
		return nil, nil
	}
	config, configFindings, err := loadExistingConfig(input.Reader)
	if err != nil {
		return nil, err
	}
	findings := append([]diagnostic.Diagnostic(nil), configFindings...)
	filter := collisionFilterForInspect(input)
	collisionFindings, err := scanCollisions(ctx, input.Reader, input.TargetRoot, config, filter)
	if err != nil {
		return nil, err
	}
	findings = append(findings, collisionFindings...)
	if len(configFindings) > 0 {
		return findings, nil
	}
	if config == nil {
		if input.ownershipReceipt != nil {
			findings = append(findings, targetError(
				codeOwnedMissing, input.ownershipReceipt.ConfigFilename,
				messageOwnedMissing, fixRestoreOwned,
			))
		}
		return findings, nil
	}
	if input.ownershipReceipt != nil {
		findings = append(findings, verifyReceiptConfig(input.TargetRoot, config, *input.ownershipReceipt)...)
		return findings, nil
	}
	if input.Desired != nil {
		findings = append(findings, verifyDesiredConfig(input.TargetRoot, config, *input.Desired)...)
	}
	return findings, nil
}

func collisionFilterForInspect(input inspectInput) collisionFilter {
	filter := collisionFilter{
		agentIDs: make(map[string]bool),
		skillIDs: make(map[string]bool),
		skip:     newSkipMatcher(input.SkipFiles, input.SkipDirs),
	}
	if input.ownershipReceipt != nil {
		filter.agentIDs = idSet(input.ownershipReceipt.AgentIDs)
		filter.skillIDs = idSet(input.ownershipReceipt.SkillIDs)
		filter.managedSkills = len(input.ownershipReceipt.SkillIDs) > 0
		return filter
	}
	if input.Desired != nil {
		filter.agentIDs = idSet(input.Desired.AgentIDs)
		filter.skillIDs = idSet(input.Desired.SkillIDs)
		filter.managedSkills = len(input.Desired.SkillIDs) > 0
	}
	return filter
}

func verifyReceiptConfig(targetRoot string, config *configFile, receipt ownershipReceipt) []diagnostic.Diagnostic {
	if config.filename != receipt.ConfigFilename {
		return []diagnostic.Diagnostic{targetError(
			codeOwnedMissing, receipt.ConfigFilename, messageOwnedMissing, fixRestoreOwned,
		)}
	}
	findings := make([]diagnostic.Diagnostic, 0)
	expectedInstruction := instructionValueFor(targetRoot, receipt.InstructionPath)
	instruction, instructionFindings := locateInstructions(config, expectedInstruction)
	findings = append(findings, instructionFindings...)
	if len(instructionFindings) == 0 {
		keyPath := configKey(config.filename, fieldInstructions)
		switch len(instruction.Matches) {
		case 0:
			findings = append(findings, targetError(
				codeOwnedMissing, keyPath, messageOwnedMissing, fixRestoreOwned,
			))
		case 1:
			digest := sha256Hex(rawValueSpan(config.raw, instruction.Matches[0]))
			if digest != receipt.InstructionSHA256 {
				findings = append(findings, targetError(
					codeConfigDrift, keyPath, messageConfigDrift, fixConfigDrift,
				))
			}
		default:
			findings = append(findings, configUnsupported(keyPath))
		}
	}
	findings = append(findings, verifyReceiptMCP(config, receipt)...)
	return findings
}

func verifyReceiptMCP(config *configFile, receipt ownershipReceipt) []diagnostic.Diagnostic {
	if len(receipt.MCPServers) == 0 {
		return nil
	}
	state, mcpFindings := inspectMCPState(config, true)
	if len(mcpFindings) > 0 {
		return mcpFindings
	}
	findings := make([]diagnostic.Diagnostic, 0, len(receipt.MCPServers))
	for _, owned := range receipt.MCPServers {
		keyPath := configKey(config.filename, owned.Path)
		id := mcpEntryID(owned.Path)
		if legacyMCPCollision(state, id) {
			findings = append(findings, targetError(
				codeCollision, configKey(config.filename, "mcp."+id),
				messageCollision, fixCollision,
			))
		}
		if !state.ServersFound {
			findings = append(findings, targetError(
				codeOwnedMissing, keyPath, messageOwnedMissing, fixRestoreOwned,
			))
			continue
		}
		entry, found := state.ServersEntries[id]
		if !found {
			findings = append(findings, targetError(
				codeOwnedMissing, keyPath, messageOwnedMissing, fixRestoreOwned,
			))
			continue
		}
		digest := sha256Hex(rawValueSpan(config.raw, entry.value))
		if digest != owned.SHA256 {
			findings = append(findings, targetError(
				codeConfigDrift, keyPath, messageConfigDrift, fixConfigDrift,
			))
		}
	}
	return findings
}

func verifyDesiredConfig(targetRoot string, config *configFile, desired desiredRefs) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	if desired.Instruction != "" {
		expectedInstruction := instructionValueFor(targetRoot, desired.Instruction)
		instruction, instructionFindings := locateInstructions(config, expectedInstruction)
		findings = append(findings, instructionFindings...)
		if len(instructionFindings) == 0 && len(instruction.Matches) > 0 {
			findings = append(findings, targetError(
				codeCollision, configKey(config.filename, fieldInstructions),
				messageCollision, fixCollision,
			))
		}
	}
	if len(desired.MCPServerIDs) == 0 {
		return findings
	}
	state, mcpFindings := inspectMCPState(config, true)
	findings = append(findings, mcpFindings...)
	if len(mcpFindings) > 0 {
		return findings
	}
	for _, id := range desired.MCPServerIDs {
		if legacyMCPCollision(state, string(id)) {
			findings = append(findings, targetError(
				codeCollision, configKey(config.filename, "mcp."+string(id)),
				messageCollision, fixCollision,
			))
		}
		if state.ServersFound {
			if _, exists := state.ServersEntries[string(id)]; exists {
				findings = append(findings, targetError(
					codeCollision, configKey(config.filename, "mcp.servers."+string(id)),
					messageCollision, fixCollision,
				))
			}
		}
	}
	return findings
}
