package filesystem

import (
	"errors"

	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codePathSymlink      = "path.symlink"
	codePathDirectory    = "path.not_directory"
	codeRulePathCollide  = "rule.path_collision"
	codeAgentPathCollide = "agent.path_collision"

	messagePathSymlink   = "Rule path component must be a real directory, not a symbolic link."
	messagePathDir       = "Rule path component must be a directory."
	messagePathCollision = "Rule path collides with an existing path differing only by case."
	fixPathSymlink       = "Replace the linked path component with a real directory inside the configured container."
	fixPathDir           = "Replace the conflicting path component with a directory or choose another rule path."
	fixPathCollision     = "Use a distinct lower-case rule path without case collisions."

	messageAgentPathSymlink   = "Agent path component must be a real directory, not a symbolic link."
	messageAgentPathDir       = "Agent path component must be a directory."
	messageAgentPathCollision = "Agent path collides with an existing path differing only by case."
	fixAgentPathDir           = "Replace the conflicting path component with a directory or choose another agent path."
	fixAgentPathCollision     = "Use a distinct lower-case agent path without case collisions."
)

var errUnsupportedCategory = errors.New("unsupported source category")

type categoryPathPolicy struct {
	symlinkMessage   string
	directoryMessage string
	directoryFix     string
	collisionCode    string
	collisionMessage string
	collisionFix     string
}

func pathPolicyFor(category source.Category) (categoryPathPolicy, error) {
	switch category {
	case source.CategoryRules:
		return categoryPathPolicy{
			symlinkMessage:   messagePathSymlink,
			directoryMessage: messagePathDir,
			directoryFix:     fixPathDir,
			collisionCode:    codeRulePathCollide,
			collisionMessage: messagePathCollision,
			collisionFix:     fixPathCollision,
		}, nil
	case source.CategoryAgents:
		return categoryPathPolicy{
			symlinkMessage:   messageAgentPathSymlink,
			directoryMessage: messageAgentPathDir,
			directoryFix:     fixAgentPathDir,
			collisionCode:    codeAgentPathCollide,
			collisionMessage: messageAgentPathCollision,
			collisionFix:     fixAgentPathCollision,
		}, nil
	default:
		return categoryPathPolicy{}, errUnsupportedCategory
	}
}

func joinCategoryPath(base, name string) string {
	if base == "" {
		return name
	}
	return base + "/" + name
}

func categoryHarnessPath(folder harness.Folder, rel string) string {
	return string(harness.ResolveResource(folder, harness.RelativePath(rel)))
}

func isReservedMarkdownFile(name string) bool {
	return name == harness.IndexFileName || name == harness.LogFileName
}

func directoryOpenPath(rel string) string {
	if rel == "" {
		return "."
	}
	return rel
}
