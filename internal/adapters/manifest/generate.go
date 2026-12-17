package manifest

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	jsonadapter "github.com/soulcodex/chameleon/internal/adapters/json"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
)

const (
	schemaHeaderPrefix = "# yaml-language-server: $schema="
	schemaRawBase      = "https://raw.githubusercontent.com/soulcodex/chameleon/"
	manifestSchemaPath = "/schemas/chameleon.schema.json"
	lockSchemaVersion  = 1
	manifestIndent     = "  "
	emptyEntriesLine   = "entries: []"
	messageFreshLock   = "validate fresh lock"
)

var (
	// ErrSchemaIdentity reports an unconfigured or invalid immutable schema source.
	ErrSchemaIdentity = errors.New("schema identity is not configured as a strict release tag or full verified commit")
	errGeneratedYAML  = errors.New("generated manifest failed contract validation")
)

// Generator renders fresh validated Chameleon scaffolds for one immutable schema source.
type Generator struct {
	schemaSource string
	validator    *schema.Validator
}

// NewGenerator constructs a fresh scaffold generator bound to an immutable schema source.
func NewGenerator(schemaSource string, validator *schema.Validator) *Generator {
	return &Generator{schemaSource: schemaSource, validator: validator}
}

// FreshManifest renders a complete fresh manifest with a version-pinned schema header.
func (g *Generator) FreshManifest(mode harness.RouterMode) ([]byte, error) {
	if !buildversion.ValidSchemaSource(g.schemaSource) {
		return nil, ErrSchemaIdentity
	}
	if mode != harness.RouterFile && mode != harness.RouterInline {
		return nil, fmt.Errorf("unsupported router mode %q", mode)
	}
	data := renderFreshManifest(mode, schemaHeaderPrefix+schemaRawBase+g.schemaSource+manifestSchemaPath)
	if err := g.validateManifest(data, mode); err != nil {
		return nil, err
	}
	return data, nil
}

func renderFreshManifest(mode harness.RouterMode, header string) []byte {
	var builder strings.Builder
	writeLine := func(indent, line string) {
		builder.WriteString(indent)
		builder.WriteString(line)
		builder.WriteByte('\n')
	}
	writeLine("", header)
	writeLine("", "api_version: "+harness.APIVersion)
	writeLine("", "markdown:")
	writeLine(manifestIndent, fmt.Sprintf("max_lines: %d", harness.DefaultMarkdownMaxLines))
	writeLine("", "router:")
	writeLine(manifestIndent, "mode: "+string(mode))
	writeLine("", "locations:")
	writeLocation(&builder, manifestIndent, ruleLocationKey, harness.DefaultRulesFolder, emptyEntriesLine)
	writeLocation(&builder, manifestIndent, "agents", harness.DefaultAgentsFolder, emptyEntriesLine)
	writeSkillsLocation(&builder)
	writeLocation(&builder, manifestIndent, "adapters", harness.DefaultAdaptersFolder, emptyEntriesLine)
	builder.WriteString(manifestIndent + "state:\n")
	builder.WriteString(manifestIndent + manifestIndent + "folder: " + string(harness.DefaultStateFolder) + "\n")
	builder.WriteString("mcp:\n")
	builder.WriteString(manifestIndent + "servers: []\n")
	return []byte(builder.String())
}

func writeLocation(builder *strings.Builder, indent, name string, folder harness.Folder, tail string) {
	builder.WriteString(indent + name + ":\n")
	builder.WriteString(indent + manifestIndent + "folder: " + string(folder) + "\n")
	builder.WriteString(indent + manifestIndent + tail + "\n")
}

func writeSkillsLocation(builder *strings.Builder) {
	indent := manifestIndent
	child := indent + manifestIndent
	leaf := child + manifestIndent
	builder.WriteString(indent + "skills:\n")
	builder.WriteString(child + "folder: " + string(harness.DefaultSkillsFolder) + "\n")
	builder.WriteString(child + "default_profile: default\n")
	builder.WriteString(child + "scopes:\n")
	builder.WriteString(leaf + "shared: {path: shared}\n")
	builder.WriteString(child + "profiles:\n")
	builder.WriteString(leaf + "default: {scopes: [shared]}\n")
	builder.WriteString(child + emptyEntriesLine + "\n")
}

func (g *Generator) validateManifest(data []byte, mode harness.RouterMode) error {
	if g.validator == nil {
		return errGeneratedYAML
	}
	node, parseFindings := yaml.Parse(data, harness.ManifestFileName)
	if len(parseFindings) > 0 {
		return errGeneratedYAML
	}
	projection, projectionFindings := yaml.ProjectJSON(node, harness.ManifestFileName)
	if len(projectionFindings) > 0 {
		return errGeneratedYAML
	}
	parsed, findings, err := Parse(projection, harness.ManifestFileName, g.validator)
	if err != nil || diagnostic.HasErrors(findings) || parsed.Router != mode {
		return errGeneratedYAML
	}
	return nil
}

type freshLock struct {
	SchemaVersion int   `json:"schema_version"`
	Entries       []any `json:"entries"`
}

// FreshLock renders the validated empty skills lock.
func (g *Generator) FreshLock() ([]byte, error) {
	data, err := json.Marshal(freshLock{SchemaVersion: lockSchemaVersion, Entries: []any{}})
	if err != nil {
		return nil, errors.New("encode fresh lock")
	}
	data = append(data, '\n')
	if g.validator == nil {
		return nil, errors.New(messageFreshLock)
	}
	value, decodeErr := jsonadapter.Decode(data)
	if decodeErr != nil {
		return nil, errors.New(messageFreshLock)
	}
	issues, validateErr := g.validator.ValidateLock(value)
	if validateErr != nil || len(issues) > 0 {
		return nil, errors.New(messageFreshLock)
	}
	return data, nil
}
