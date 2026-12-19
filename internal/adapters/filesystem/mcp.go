package filesystem

import (
	"context"
	"os"

	mcpapp "github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

const (
	codeImportMissing    = "mcp.import_missing"
	codeImportNotRegular = "mcp.import_not_regular"
	codeImportEscape     = "mcp.import_escape"
	messageImportMissing = "MCP import file is missing at the resolved harness-relative location."
	messageImportType    = "MCP import path must resolve to a regular file."
	messageImportEscape  = "MCP import path escapes the harness root through a link."
	fixImportMissing     = "Supply --file with a present harness-relative YAML server object."
	fixImportType        = "Use a regular harness-relative file for --file."
	fixImportEscape      = "Replace the escaping link with a contained file or remove the link."
)

// LoadMCP reads the selected harness manifest and confined MCP cwd states without writing.
func (m *Mutator) LoadMCP(ctx context.Context, request mcpapp.LoadRequest) (mcpapp.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return mcpapp.Snapshot{}, err
	}
	rootPath, root, err := openSelectedHarnessRoot(request.Selection, m.cwd)
	if err != nil {
		return mcpapp.Snapshot{}, err
	}
	defer func() { _ = root.Close() }()
	loaded, err := readManifestSnapshot(root, m.validator)
	if err != nil {
		return mcpapp.Snapshot{}, err
	}
	snapshot := mcpapp.Snapshot{
		Root:             rootPath,
		Manifest:         loaded.Manifest,
		ManifestValid:    loaded.Valid,
		ManifestSnapshot: loaded.Snapshot,
		Findings:         make([]diagnostic.Diagnostic, 0),
		CwdStates:        make(map[harness.PortableID]mcpdomain.DirectoryState),
	}
	snapshot.Findings = append(snapshot.Findings, loaded.Findings...)
	if !loaded.Valid {
		return snapshot, nil
	}
	states, err := mcpDirectoryStates(ctx, root, loaded.Manifest)
	if err != nil {
		return mcpapp.Snapshot{}, err
	}
	snapshot.CwdStates = states
	return snapshot, nil
}

// ReadImport reads one harness-relative YAML import file through the confined root.
func (m *Mutator) ReadImport(ctx context.Context, selection source.RootSelection, rel harness.RelativePath) (mcpapp.ImportFile, error) {
	if err := ctx.Err(); err != nil {
		return mcpapp.ImportFile{}, err
	}
	_, root, err := openSelectedHarnessRoot(selection, m.cwd)
	if err != nil {
		return mcpapp.ImportFile{}, err
	}
	defer func() { _ = root.Close() }()
	result := mcpapp.ImportFile{Path: rel, Findings: make([]diagnostic.Diagnostic, 0)}
	data, outcome, err := readContained(root, string(rel))
	if err != nil {
		return mcpapp.ImportFile{}, err
	}
	switch outcome {
	case outcomeOK:
		result.Data = data
	case outcomeMissing:
		result.Findings = append(result.Findings, diagnostic.NewError(
			codeImportMissing, string(rel), diagnostic.Position{}, messageImportMissing, fixImportMissing,
		))
	case outcomeNotRegular:
		result.Findings = append(result.Findings, diagnostic.NewError(
			codeImportNotRegular, string(rel), diagnostic.Position{}, messageImportType, fixImportType,
		))
	case outcomeEscape, outcomeInvalidLink:
		result.Findings = append(result.Findings, diagnostic.NewError(
			codeImportEscape, string(rel), diagnostic.Position{}, messageImportEscape, fixImportEscape,
		))
	}
	return result, nil
}

// DirectoryState probes one harness-relative directory through the confined root.
func (m *Mutator) DirectoryState(ctx context.Context, selection source.RootSelection, rel harness.RelativePath) (mcpdomain.DirectoryState, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	_, root, err := openSelectedHarnessRoot(selection, m.cwd)
	if err != nil {
		return "", err
	}
	defer func() { _ = root.Close() }()
	return directoryState(root, rel)
}

func directoryState(root *os.Root, rel harness.RelativePath) (mcpdomain.DirectoryState, error) {
	info, outcome, err := statContained(root, string(rel))
	if err != nil {
		return "", err
	}
	switch outcome {
	case outcomeOK:
		if info.IsDir() {
			return mcpdomain.DirectoryPresent, nil
		}
		return mcpdomain.DirectoryNotDirectory, nil
	case outcomeMissing:
		return mcpdomain.DirectoryMissing, nil
	case outcomeEscape, outcomeInvalidLink:
		return mcpdomain.DirectoryEscape, nil
	default:
		return "", safeError("inspect MCP working directory", nil)
	}
}

func mcpDirectoryStates(ctx context.Context, root *os.Root, manifest harness.Manifest) (map[harness.PortableID]mcpdomain.DirectoryState, error) {
	states := make(map[harness.PortableID]mcpdomain.DirectoryState)
	for _, server := range manifest.MCP.Servers {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if server.Transport != harness.MCPTransportStdio || server.WorkingDirectory.Kind != harness.MCPWorkingDirectoryRelative {
			continue
		}
		state, err := directoryState(root, server.WorkingDirectory.Path)
		if err != nil {
			return nil, err
		}
		states[server.ID] = state
	}
	return states, nil
}
