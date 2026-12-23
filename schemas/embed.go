// Package schemas embeds the canonical Chameleon draft 2020-12 schema suite.
package schemas

import "embed"

// Files contains the canonical embedded *.schema.json schema suite.
//
//go:embed *.schema.json
var files embed.FS

// Files returns the embedded canonical schema suite.
func Files() embed.FS {
	return files
}
