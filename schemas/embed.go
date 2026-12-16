// Package schemas embeds the canonical Chameleon draft 2020-12 schema suite.
package schemas

import (
	"embed"
	"io/fs"
)

// Files contains the exact tracked schema documents.
//
//go:embed shared.schema.json chameleon.schema.json mcp-server.schema.json skills-lock.schema.json
var files embed.FS

// Files returns the embedded canonical schema suite.
func Files() fs.FS {
	return files
}

// Names lists the embedded schema resource file names.
func Names() []string {
	return []string{
		"shared.schema.json",
		"chameleon.schema.json",
		"mcp-server.schema.json",
		"skills-lock.schema.json",
	}
}
