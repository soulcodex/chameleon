package synchronize

import (
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/source"
	agentdomain "github.com/soulcodex/chameleon/internal/domain/agent"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

func syncConflict(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}

func baseConflicts(snapshot Snapshot) []diagnostic.Diagnostic {
	return snapshotBaseConflicts(snapshot, true)
}

func sourceBaseConflicts(snapshot Snapshot) []diagnostic.Diagnostic {
	return snapshotBaseConflicts(snapshot, false)
}

func snapshotBaseConflicts(snapshot Snapshot, includeStage bool) []diagnostic.Diagnostic {
	conflicts := diagnostic.Errors(snapshot.ManifestFindings)
	conflicts = append(conflicts, diagnostic.Errors(snapshot.ResourceFindings)...)
	conflicts = append(conflicts, diagnostic.Errors(snapshot.SkillCategoryFindings)...)
	if includeStage {
		conflicts = append(conflicts, diagnostic.Errors(snapshot.Stage.Findings)...)
	}
	if !snapshot.ManifestValid && len(conflicts) == 0 {
		conflicts = append(conflicts, syncConflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if snapshot.ManifestValid && (!snapshot.ManifestSnapshot.Exists || !snapshot.ManifestSnapshot.Regular) {
		conflicts = append(conflicts, syncConflict(
			codeManifestNotRegular, manifestName, messageManifestNotRegular, fixManifestNotRegular,
		))
	}
	if snapshot.LockSnapshot.Exists && !snapshot.LockSnapshot.Regular &&
		len(diagnostic.Errors(snapshot.ResourceFindings)) == 0 {
		conflicts = append(conflicts, syncConflict(
			codeLockNotRegular, string(harness.LockFileName), messageLockNotRegular, fixLockNotRegular,
		))
	}
	return conflicts
}

type declaredSources struct {
	rules          []routing.Rule
	ruleRaw        map[harness.ResourcePath][]byte
	agents         []AgentSource
	declaredAgents []harness.PortableID
}

func validateSourceConflicts(
	snapshot Snapshot,
	presence mcpdomain.EnvPresence,
) ([]diagnostic.Diagnostic, declaredSources) {
	sources := declaredSources{
		rules:   make([]routing.Rule, 0),
		ruleRaw: make(map[harness.ResourcePath][]byte),
		agents:  make([]AgentSource, 0),
	}
	conflicts := make([]diagnostic.Diagnostic, 0)
	declarations := make([]agentdomain.Declaration, 0)
	for _, resource := range snapshot.Resources {
		switch resource.Kind {
		case check.ResourceRule:
			conflicts = append(conflicts,
				harness.MarkdownBudgetFindings(snapshot.Manifest.Markdown, resource.Path, resource.Raw)...)
			if resource.Document != nil && resource.Document.ParseOK {
				path := harness.ResourcePath(resource.Path)
				conflicts = append(conflicts,
					diagnostic.Errors(guidance.CheckRule(resource.Path, resource.Document.Metadata, resource.Document.Body))...)
				sources.rules = append(sources.rules, routing.Rule{
					Path:     path,
					Metadata: resource.Document.Metadata,
					Body:     resource.Document.Body,
				})
				sources.ruleRaw[path] = resource.Raw
			}
		case check.ResourceAgent:
			conflicts = append(conflicts,
				harness.MarkdownBudgetFindings(snapshot.Manifest.Markdown, resource.Path, resource.Raw)...)
			if resource.Document == nil || !resource.Document.ParseOK {
				continue
			}
			metadata := resource.Document.Metadata
			declarations = append(declarations, agentdomain.Declaration{
				Path:     resource.Path,
				Metadata: metadata,
				Body:     resource.Document.Body,
			})
			if !metadata.IDPresent || !metadata.IDIsString || !harness.ValidPortableID(metadata.ID) {
				continue
			}
			id := harness.PortableID(metadata.ID)
			sources.declaredAgents = append(sources.declaredAgents, id)
			if isActiveAgent(metadata) {
				sources.agents = append(sources.agents, AgentSource{
					ID:          id,
					OriginPath:  harness.ResourcePath(resource.Path),
					Description: metadata.Description,
					Body:        resource.Document.Body,
				})
			}
		case check.ResourceSkillMarkdown, check.ResourceRootMarkdown, check.ResourceAdapterSettings:
		}
	}
	for _, finding := range agentdomain.CheckDeclarations(declarations) {
		if finding.Severity == diagnostic.Error {
			conflicts = append(conflicts, finding)
		}
	}
	conflicts = append(conflicts, collisionConflicts(snapshot.Manifest)...)
	if len(snapshot.Manifest.MCP.Servers) > 0 {
		conflicts = append(conflicts, diagnostic.Errors(mcpdomain.Findings(
			snapshot.Manifest.MCP, presence, snapshot.MCPDirectoryStates,
		))...)
	}
	return conflicts, sources
}

func isActiveAgent(metadata guidance.Metadata) bool {
	if metadata.TypeInvalid || !metadata.TypePresent || metadata.Type != "Agent" {
		return false
	}
	return !metadata.StatusInvalid && metadata.Status == guidance.StatusStable
}

func collisionConflicts(manifest harness.Manifest) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, problem := range source.MembershipCollisionProblems(manifest.Locations.Rules.Folder, manifest.Locations.Rules.Entries) {
		conflicts = append(conflicts, syncConflict(
			codePathCollision, problem.Path, messagePathCollision, fixPathCollision,
		))
	}
	for _, problem := range source.MembershipCollisionProblems(manifest.Locations.Agents.Folder, manifest.Locations.Agents.Entries) {
		conflicts = append(conflicts, syncConflict(
			codePathCollision, problem.Path, messagePathCollision, fixPathCollision,
		))
	}
	return conflicts
}

func openCodeSettings(
	manifest harness.Manifest,
	resources []check.Resource,
) (harness.ResourcePath, []byte, bool) {
	for _, entry := range manifest.Locations.Adapters.Entries {
		if entry.ID != harness.PortableID(AdapterOpenCode) {
			continue
		}
		path := harness.ResolveResource(manifest.Locations.Adapters.Folder, entry.Path)
		for _, resource := range resources {
			if resource.Kind == check.ResourceAdapterSettings && resource.Path == string(path) {
				return path, resource.Raw, true
			}
		}
		return path, nil, true
	}
	return "", nil, false
}
