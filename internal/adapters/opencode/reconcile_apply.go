package opencode

import (
	"bytes"
	"context"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// Reconcile plans finite OpenCode configuration edits and returns final owned entry digests.
func (r *configReconciler) reconcile(
	ctx context.Context,
	input reconcileInput,
) (reconcileResult, []diagnostic.Diagnostic, error) {
	if err := ctx.Err(); err != nil {
		return reconcileResult{}, nil, err
	}
	config, configFindings, err := loadExistingConfig(input.Reader)
	if err != nil {
		return reconcileResult{}, nil, err
	}
	findings := append([]diagnostic.Diagnostic(nil), configFindings...)
	filter := collisionFilter{
		agentIDs:      idSet(input.Desired.AgentIDs),
		skillIDs:      idSet(input.Desired.SkillIDs),
		skip:          newSkipMatcher(input.Desired.SkipFiles, input.Desired.SkipDirs),
		managedSkills: len(input.Desired.SkillIDs) > 0,
	}
	if input.Reader != nil {
		collisionFindings, err := scanCollisions(ctx, input.Reader, input.TargetRoot, config, filter)
		if err != nil {
			return reconcileResult{}, nil, err
		}
		findings = append(findings, collisionFindings...)
	}
	if diagnostic.HasErrors(findings) {
		return reconcileResult{}, dedupeFindings(findings), nil
	}
	if config == nil {
		if input.ownershipReceipt != nil {
			findings = append(findings, targetError(
				codeOwnedMissing, input.ownershipReceipt.ConfigFilename,
				messageOwnedMissing, fixRestoreOwned,
			))
			return reconcileResult{}, dedupeFindings(findings), nil
		}
		return reconcileNewConfig(input, findings)
	}
	return reconcileExistingConfig(input, config, findings)
}

func reconcileNewConfig(
	input reconcileInput,
	findings []diagnostic.Diagnostic,
) (reconcileResult, []diagnostic.Diagnostic, error) {
	config, defaultFindings, err := parseConfigFile(configJSONCName, input.DefaultConfig)
	if err != nil {
		return reconcileResult{}, nil, err
	}
	if len(defaultFindings) > 0 {
		return reconcileResult{}, dedupeFindings(append(findings, defaultFindings...)), nil
	}
	result, finalFindings := finalizeApplyConfig(input.TargetRoot, config, input.Desired)
	findings = append(findings, finalFindings...)
	if diagnostic.HasErrors(findings) {
		return reconcileResult{}, dedupeFindings(findings), nil
	}
	result.Config = configPlan{
		Filename: configJSONCName,
		Create:   true,
		Changed:  true,
		NewData:  append([]byte(nil), input.DefaultConfig...),
	}
	return result, dedupeFindings(findings), nil
}

func reconcileExistingConfig(
	input reconcileInput,
	config *configFile,
	findings []diagnostic.Diagnostic,
) (reconcileResult, []diagnostic.Diagnostic, error) {
	findings = append(findings, applyConfigFindings(input, config)...)
	if diagnostic.HasErrors(findings) {
		return reconcileResult{}, dedupeFindings(findings), nil
	}
	working := append([]byte(nil), config.raw...)
	current := config
	updated, editFindings, err := editInstruction(working, current, input.TargetRoot, input.Desired, input.ownershipReceipt != nil)
	if err != nil {
		return reconcileResult{}, nil, err
	}
	findings = append(findings, editFindings...)
	if diagnostic.HasErrors(findings) {
		return reconcileResult{}, dedupeFindings(findings), nil
	}
	current, err = reparseConfig(current, updated)
	if err != nil {
		return reconcileResult{}, nil, err
	}
	updated, mcpFindings, err := editMCP(current, input.ownershipReceipt, input.Desired)
	if err != nil {
		return reconcileResult{}, nil, err
	}
	findings = append(findings, mcpFindings...)
	if diagnostic.HasErrors(findings) {
		return reconcileResult{}, dedupeFindings(findings), nil
	}
	current, err = reparseConfig(current, updated)
	if err != nil {
		return reconcileResult{}, nil, err
	}
	working = updated
	result, finalFindings := finalizeApplyConfig(input.TargetRoot, current, input.Desired)
	findings = append(findings, finalFindings...)
	if diagnostic.HasErrors(findings) {
		return reconcileResult{}, dedupeFindings(findings), nil
	}
	result.Config = configPlan{
		Filename: config.filename,
		Create:   false,
		Changed:  !bytes.Equal(config.raw, working),
		OldData:  append([]byte(nil), config.raw...),
		OldMode:  config.mode,
		NewData:  append([]byte(nil), working...),
	}
	return result, dedupeFindings(findings), nil
}

func applyConfigFindings(input reconcileInput, config *configFile) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	if input.ownershipReceipt == nil {
		refs := desiredRefs{Instruction: input.Desired.InstructionPath}
		for _, server := range input.Desired.MCPServers {
			refs.MCPServerIDs = append(refs.MCPServerIDs, server.ID)
		}
		findings = append(findings, verifyDesiredConfig(input.TargetRoot, config, refs)...)
		return findings
	}
	findings = append(findings, verifyReceiptConfig(input.TargetRoot, config, *input.ownershipReceipt)...)
	owned := make(map[string]bool, len(input.ownershipReceipt.MCPServers))
	for _, entry := range input.ownershipReceipt.MCPServers {
		owned[mcpEntryID(entry.Path)] = true
	}
	unownedDesired := make([]mcpValue, 0)
	for _, server := range input.Desired.MCPServers {
		if !owned[string(server.ID)] {
			unownedDesired = append(unownedDesired, server)
		}
	}
	if len(unownedDesired) == 0 {
		return findings
	}
	state, mcpFindings := inspectMCPState(config, true)
	findings = append(findings, mcpFindings...)
	if len(mcpFindings) > 0 {
		return findings
	}
	for _, server := range unownedDesired {
		id := string(server.ID)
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

func dedupeFindings(findings []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	seen := make(map[string]bool, len(findings))
	result := make([]diagnostic.Diagnostic, 0, len(findings))
	for _, finding := range findings {
		key := finding.Code + "\x00" + finding.Path + "\x00" + finding.Message
		if seen[key] {
			continue
		}
		seen[key] = true
		result = append(result, finding)
	}
	return result
}
