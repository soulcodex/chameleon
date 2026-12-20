package opencode

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// desiredRefs is the lightweight ownership identity needed to detect pre-apply selected-root collisions read-only.
type desiredRefs struct {
	Profile      string
	AgentIDs     []string
	SkillIDs     []string
	MCPServerIDs []harness.PortableID
	Instruction  string
	ManagedFiles []string
	ManagedDirs  []string
}

// desiredFromSnapshot derives current canonical ownership identities without rendering or writing adapter output.
func desiredFromSnapshot(snapshot check.Snapshot) (desiredRefs, bool) {
	if !snapshot.ManifestValid {
		return desiredRefs{}, false
	}
	refs := desiredRefs{
		AgentIDs:     make([]string, 0),
		SkillIDs:     make([]string, 0),
		MCPServerIDs: make([]harness.PortableID, 0),
		Instruction:  ownedInstructionPath,
		ManagedFiles: make([]string, 0),
		ManagedDirs:  make([]string, 0, 1),
	}
	agentSet := make(map[string]bool)
	for _, resource := range snapshot.Resources {
		if resource.Kind != check.ResourceAgent || resource.Document == nil {
			continue
		}
		metadata := resource.Document.Metadata
		if !activeAgent(metadata) || !harness.ValidPortableID(metadata.ID) {
			continue
		}
		agentSet[metadata.ID] = true
	}
	for id := range agentSet {
		refs.AgentIDs = append(refs.AgentIDs, id)
		refs.ManagedFiles = append(refs.ManagedFiles, ownedAgentsRoot+"/"+id+agentMarkdownExt)
	}
	sort.Strings(refs.AgentIDs)
	sort.Strings(refs.ManagedFiles)

	skills := snapshot.Manifest.Locations.Skills
	if !emptyUnconfiguredSkills(skills) {
		selection, findings := skilldomain.SelectProfile(skills, nil)
		if !diagnostic.HasErrors(findings) {
			refs.Profile = string(selection.Profile)
			seen := make(map[string]bool, len(selection.Entries))
			for _, entry := range selection.Entries {
				if !seen[string(entry.ID)] {
					seen[string(entry.ID)] = true
					refs.SkillIDs = append(refs.SkillIDs, string(entry.ID))
				}
			}
		}
	}
	sort.Strings(refs.SkillIDs)
	refs.ManagedDirs = append(refs.ManagedDirs, ownedHarnessRoot)
	for _, id := range refs.SkillIDs {
		refs.ManagedDirs = append(refs.ManagedDirs, ownedSkillsRoot+"/"+id)
	}
	sort.Strings(refs.ManagedDirs)

	seenMCP := make(map[harness.PortableID]bool)
	for _, server := range snapshot.Manifest.MCP.Servers {
		if !harness.ValidPortableID(string(server.ID)) || seenMCP[server.ID] {
			continue
		}
		seenMCP[server.ID] = true
		refs.MCPServerIDs = append(refs.MCPServerIDs, server.ID)
	}
	sort.Slice(refs.MCPServerIDs, func(i, j int) bool { return refs.MCPServerIDs[i] < refs.MCPServerIDs[j] })
	return refs, true
}

func activeAgent(metadata guidance.Metadata) bool {
	if metadata.TypeInvalid || !metadata.TypePresent || metadata.Type != "Agent" {
		return false
	}
	return !metadata.StatusInvalid && metadata.Status == guidance.StatusStable
}

func emptyUnconfiguredSkills(skills harness.SkillLocations) bool {
	return len(skills.Entries) == 0 && len(skills.Scopes) == 0 &&
		len(skills.Profiles) == 0 && skills.DefaultProfile == nil
}
