package opencode

import (
	"io/fs"

	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// mcpValue is one rendered owned MCP server object value.
type mcpValue struct {
	ID    harness.PortableID
	Value []byte
}

// desiredApply is the portable desired ownership target retained by the concrete planner.
type desiredApply struct {
	Profile          string
	AgentIDs         []string
	SkillIDs         []string
	InstructionPath  string
	InstructionValue string
	MCPServers       []mcpValue
	SkipFiles        []string
	SkipDirs         []string
}

// configPlan is the finite shared-configuration edit decided before committing.
type configPlan struct {
	Filename string
	Create   bool
	Changed  bool
	OldData  []byte
	OldMode  fs.FileMode
	NewData  []byte
}

// reconcileInput carries read-only selected-root configuration reconciliation input.
type reconcileInput struct {
	TargetRoot       string
	Reader           source.RootReader
	ownershipReceipt *ownershipReceipt
	Desired          desiredApply
	DefaultConfig    []byte
}

// reconcileResult carries the planned shared-config edit and owned config digests.
type reconcileResult struct {
	Config            configPlan
	InstructionPath   string
	InstructionSHA256 string
	MCPServers        []receiptMCP
}

// inspectInput carries read-only selected-root configuration inspection input.
type inspectInput struct {
	TargetRoot       string
	Reader           source.RootReader
	ownershipReceipt *ownershipReceipt
	Desired          *desiredRefs
	SkipFiles        []string
	SkipDirs         []string
}
