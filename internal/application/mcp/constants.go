package mcp

import (
	"errors"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	manifestName = string(harness.ManifestFileName)

	codeManifestInvalid    = "mcp.manifest_invalid"
	codeManifestNotRegular = "mcp.manifest_not_regular"
	codeDuplicateID        = "mcp.duplicate_id"
	codeIDMismatch         = "mcp.id_mismatch"
	codeNotFound           = "mcp.not_found"

	messageManifestInvalid    = "Existing manifest is not valid for MCP declaration management."
	messageManifestNotRegular = "Existing manifest must be a regular file for MCP declaration updates."
	messageDuplicateID        = "MCP server id already exists; add never adopts or overwrites an existing declaration."
	messageIDMismatch         = "Imported MCP server id must match the explicit command id."
	messageNotFound           = "No MCP server declaration uses this portable id."

	fixManifestInvalid    = "Repair the existing manifest before managing MCP declarations."
	fixManifestNotRegular = "Move the manifest to a regular file before managing MCP declarations."
	fixDuplicateID        = "Choose another MCP server id or remove the existing declaration explicitly."
	fixIDMismatch         = "Remove the id from the imported file or make it match the explicit command id."
	fixNotFound           = "Use list to inspect declared MCP server ids or add the declaration first."
)

var (
	// ErrImportPath rejects any import path that is not harness-relative syntax.
	ErrImportPath = errors.New("MCP import file must be a harness-relative file path")

	errManifestUnchanged = errors.New("MCP manifest editor produced no change for a requested edit")
)
