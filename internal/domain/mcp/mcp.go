// Package mcp owns portable MCP declaration identity and availability semantics.
package mcp

import (
	"errors"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// ErrServerID reports an invalid portable MCP server identifier.
var ErrServerID = errors.New("MCP server id must be a lower-case portable identifier")

const (
	codeDuplicateID  = "mcp.duplicate_id"
	messageDuplicate = "MCP server declarations contain a duplicate portable id."
	fixDuplicate     = "Keep one MCP declaration for each portable id."
)

// EnvPresence reports environment variable name presence without exposing values.
type EnvPresence interface {
	Has(name string) bool
}

// DirectoryState classifies read-only confined directory inspection for cwd.
type DirectoryState string

// Confined cwd inspection states.
const (
	DirectoryPresent      DirectoryState = "present"
	DirectoryMissing      DirectoryState = "missing"
	DirectoryNotDirectory DirectoryState = "not_directory"
	DirectoryEscape       DirectoryState = "escape"
)

// Summary is the safe list view of one declared MCP server.
type Summary struct {
	ID        harness.PortableID
	Transport harness.MCPTransport
	Enabled   bool
}

// ParseID validates a portable MCP server identifier without normalization.
func ParseID(raw string) (harness.PortableID, error) {
	id, err := harness.ParsePortableID(raw)
	if err != nil {
		return "", ErrServerID
	}
	return id, nil
}

// Validate reports cross-entry identity errors not expressible by the schema.
func Validate(registry harness.MCPRegistry) []diagnostic.Diagnostic {
	seen := make(map[harness.PortableID]bool, len(registry.Servers))
	findings := make([]diagnostic.Diagnostic, 0)
	for _, server := range registry.Servers {
		if seen[server.ID] {
			findings = append(findings, diagnostic.NewError(
				codeDuplicateID, harness.ManifestFileName, diagnostic.Position{},
				messageDuplicate, fixDuplicate,
			))
			continue
		}
		seen[server.ID] = true
	}
	return findings
}

// IndexOf returns the authored position of id or -1 when absent.
func IndexOf(registry harness.MCPRegistry, id harness.PortableID) int {
	for index, server := range registry.Servers {
		if server.ID == id {
			return index
		}
	}
	return -1
}

// Summaries returns safe id, transport and enabled views in authored order.
func Summaries(registry harness.MCPRegistry) []Summary {
	summaries := make([]Summary, 0, len(registry.Servers))
	for _, server := range registry.Servers {
		summaries = append(summaries, Summary{
			ID:        server.ID,
			Transport: server.Transport,
			Enabled:   server.Enabled,
		})
	}
	return summaries
}
