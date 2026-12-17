package filesystem

import (
	"context"
	"os"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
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
	manifestSnapshot, err := readMutationSnapshot(root, manifestName)
	if err != nil {
		return mcpapp.Snapshot{}, err
	}
	if !manifestSnapshot.Exists {
		return mcpapp.Snapshot{}, errRootManifest
	}
	snapshot := mcpapp.Snapshot{
		Root:             rootPath,
		ManifestSnapshot: manifestSnapshot,
		Findings:         make([]diagnostic.Diagnostic, 0),
		CwdStates:        make(map[harness.PortableID]mcpdomain.DirectoryState),
	}
	data := manifestSnapshot.Data
	if !manifestSnapshot.Regular {
		var outcome pathOutcome
		data, outcome, err = readContained(root, manifestName)
		if err != nil {
			return mcpapp.Snapshot{}, err
		}
		if outcome != outcomeOK {
			if err := recordOutcomeFinding(&snapshot.Findings, outcome, manifestName, nil); err != nil {
				return mcpapp.Snapshot{}, err
			}
			return snapshot, nil
		}
	}
	if err := parseMCPManifest(ctx, root, m.validator, data, &snapshot); err != nil {
		return mcpapp.Snapshot{}, err
	}
	return snapshot, nil
}

func parseMCPManifest(ctx context.Context, root *os.Root, validator *schema.Validator, data []byte, snapshot *mcpapp.Snapshot) error {
	node, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		snapshot.Findings = append(snapshot.Findings, parseFindings...)
		return nil
	}
	projection, projectionFindings := yaml.ProjectJSON(node, manifestName)
	if len(projectionFindings) > 0 {
		snapshot.Findings = append(snapshot.Findings, projectionFindings...)
		return nil
	}
	domainManifest, findings, err := manifestadapter.Parse(projection, manifestName, validator)
	if err != nil {
		return safeError(messageValidateManifest, err)
	}
	snapshot.Findings = append(snapshot.Findings, findings...)
	if diagnostic.HasErrors(findings) {
		return nil
	}
	states, err := mcpDirectoryStates(ctx, root, domainManifest)
	if err != nil {
		return err
	}
	snapshot.Manifest = domainManifest
	snapshot.ManifestValid = true
	snapshot.CwdStates = states
	return nil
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
	case outcomeFatal:
		return mcpapp.ImportFile{}, safeError(messageReadConfined, nil)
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
		if server.Transport != harness.MCPTransportStdio || !server.WorkingDirectory.Set || server.WorkingDirectory.Root {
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
