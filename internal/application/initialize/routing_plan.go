package initialize

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/routing"
)

// RoutingInput is the complete read-only state for one derived routing plan.
type RoutingInput struct {
	Agents change.Snapshot
	Router change.Snapshot
	Mode   harness.RouterMode
	Plan   routing.Plan
	Policy harness.MarkdownPolicy
}

// RoutingPlanner owns derived routing ownership, digest and budget validation.
type RoutingPlanner struct {
	renderer Renderer
}

// NewRoutingPlanner constructs the shared routing planner from its renderer port.
func NewRoutingPlanner(renderer Renderer) RoutingPlanner {
	return RoutingPlanner{renderer: renderer}
}

// Plan validates existing routing ownership and returns derived AGENTS/ROUTER actions or conflicts.
func (p RoutingPlanner) Plan(input RoutingInput) ([]diagnostic.Diagnostic, []change.Action) {
	if conflicts := targetConflicts(input.Agents, input.Router); len(conflicts) > 0 {
		return conflicts, nil
	}
	conflicts := make([]diagnostic.Diagnostic, 0)
	section := AgentsSection{}
	if input.Agents.Exists {
		section = p.renderer.ParseAgentsSection(input.Agents.Data)
		if section.Malformed {
			return []diagnostic.Diagnostic{conflict(
				codeMarkersMalformed, agentsName, messageMarkersMalformed, fixMarkersMalformed,
			)}, nil
		}
	}
	var ownedFileRouter bool
	switch {
	case section.Present && section.Mode == harness.RouterFile:
		ownedFileRouter = verifyOwnedRouter(input.Router, section.Digest, &conflicts)
	case section.Present && section.Mode == harness.RouterInline:
		if sha256Hex(section.InlinePayload) != section.Digest {
			conflicts = append(conflicts, conflict(
				codeRouterModified, agentsName, messageInlineModified, fixInlineModified,
			))
		}
		if input.Router.Exists {
			conflicts = append(conflicts, conflict(
				codeRouterUnmanaged, routerName, messageRouterUnmanaged, fixRouterUnmanaged,
			))
		}
	case !section.Present:
		if input.Router.Exists {
			conflicts = append(conflicts, conflict(
				codeRouterUnmanaged, routerName, messageRouterUnmanaged, fixRouterUnmanaged,
			))
		}
	default:
		conflicts = append(conflicts, conflict(
			codeMarkersMalformed, agentsName, messageMarkersMalformed, fixMarkersMalformed,
		))
	}
	if len(conflicts) > 0 {
		return conflicts, nil
	}
	eol := p.renderer.LineEnding(input.Agents.Data)
	var routerData []byte
	switch input.Mode {
	case harness.RouterFile:
		routerData = p.renderer.RenderRouterFile(input.Plan, eol)
	case harness.RouterInline:
	default:
		return []diagnostic.Diagnostic{conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		)}, nil
	}
	agentsData := p.renderer.RenderAgents(input.Agents.Data, !input.Agents.Exists, input.Mode, input.Plan, eol)
	conflicts = append(conflicts, budgetConflicts(input.Policy, agentsData, routerData, input.Mode)...)
	if len(conflicts) > 0 {
		return conflicts, nil
	}
	actions := make([]change.Action, 0)
	if !input.Agents.Exists {
		actions = append(actions, createAction(agentsName, agentsData))
	} else if !bytes.Equal(input.Agents.Data, agentsData) {
		actions = append(actions, replaceAction(agentsName, agentsData, input.Agents))
	}
	if input.Mode == harness.RouterFile {
		switch {
		case ownedFileRouter:
			if !bytes.Equal(input.Router.Data, routerData) {
				actions = append(actions, replaceAction(routerName, routerData, input.Router))
			}
		case !input.Router.Exists:
			actions = append(actions, createAction(routerName, routerData))
		}
	} else if ownedFileRouter && input.Router.Exists {
		actions = append(actions, removeAction(routerName, input.Router))
	}
	sortActions(actions)
	return nil, actions
}

func verifyOwnedRouter(router change.Snapshot, digest string, conflicts *[]diagnostic.Diagnostic) bool {
	if !router.Exists {
		*conflicts = append(*conflicts, conflict(
			codeRouterMissing, routerName, messageRouterMissing, fixRouterMissing,
		))
		return false
	}
	if !router.Regular {
		*conflicts = append(*conflicts, conflict(
			codeTargetNotRegular, routerName, messageTargetNotRegular, fixTargetNotRegular,
		))
		return false
	}
	if sha256Hex(router.Data) != digest {
		*conflicts = append(*conflicts, conflict(
			codeRouterModified, routerName, messageRouterModified, fixRouterModified,
		))
		return false
	}
	return true
}

func budgetConflicts(policy harness.MarkdownPolicy, agentsData, routerData []byte, mode harness.RouterMode) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	conflicts = append(conflicts, lineBudgetConflict(policy, agentsName, agentsData)...)
	if mode == harness.RouterFile {
		conflicts = append(conflicts, lineBudgetConflict(policy, routerName, routerData)...)
	}
	return conflicts
}

func lineBudgetConflict(policy harness.MarkdownPolicy, path string, data []byte) []diagnostic.Diagnostic {
	limit, enabled := policy.LimitFor(harness.RelativePath(path))
	if !enabled {
		return nil
	}
	count := harness.CountPhysicalLines(data)
	if count <= limit {
		return nil
	}
	return []diagnostic.Diagnostic{conflict(
		codeMarkdownOverLimit, path,
		fmt.Sprintf(messageOverLineLimit, count, limit),
		fmt.Sprintf(fixOverLineLimit, limit),
	)}
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
