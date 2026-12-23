// Package manifest adapts projected manifest values to typed domain policy.
package manifest

import (
	"encoding/json"
	"fmt"
	"strings"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

const (
	codeSchemaInvalid = "manifest.schema_invalid"
	codeInvalidValue  = "manifest.invalid_value"
	ruleLocationKey   = "rules"
	keyEnabled        = "enabled"
	fixSchema         = "Update the indicated manifest field to satisfy schemas/chameleon.schema.json."
	fixInvalidValue   = "Use the documented value type and range for the manifest field."
)

// ParseManifest parses, projects and validates one YAML manifest document.
func ParseManifest(data []byte, path string, validator *schema.Validator) (harness.Manifest, []diagnostic.Diagnostic, error) {
	document, parseFindings := yaml.Parse(data, path)
	if len(parseFindings) > 0 {
		return harness.Manifest{}, parseFindings, nil
	}
	return interpretDocument(document, path, validator)
}

func interpretDocument(document *yamlv4.Node, path string, validator *schema.Validator) (harness.Manifest, []diagnostic.Diagnostic, error) {
	projection, projectionFindings := yaml.ProjectJSON(document, path)
	if len(projectionFindings) > 0 {
		return harness.Manifest{}, projectionFindings, nil
	}
	return Parse(projection, path, validator)
}

// Parse validates and converts a projected manifest to the typed domain model.
func Parse(projection yaml.Projection, path string, validator *schema.Validator) (harness.Manifest, []diagnostic.Diagnostic, error) {
	issues, err := validator.ValidateManifest(projection.Value)
	if err != nil {
		return harness.Manifest{}, nil, err
	}
	if len(issues) > 0 {
		findings := make([]diagnostic.Diagnostic, 0, len(issues))
		for _, issue := range issues {
			pos := positionFor(projection.Positions, issue.InstancePath)
			findings = append(findings, diagnostic.NewError(
				codeSchemaInvalid, path, pos,
				fmt.Sprintf("Manifest violates the embedded JSON Schema constraint %s.", issue.Keyword),
				fixSchema,
			))
		}
		return harness.Manifest{}, findings, nil
	}
	root, ok := projection.Value.(map[string]any)
	if !ok {
		return harness.Manifest{}, []diagnostic.Diagnostic{diagnostic.NewError(
			codeSchemaInvalid, path, diagnostic.Position{}, "Manifest root must be a mapping.", fixSchema,
		)}, nil
	}
	decoder := decoder{
		path:      path,
		positions: projection.Positions,
		manifest:  harness.DefaultManifest(),
	}
	decoder.decodePolicy(root)
	decoder.decodeLocations(root)
	decoder.decodeMCP(root)
	if diagnostic.HasErrors(decoder.findings) {
		return decoder.manifest, decoder.findings, nil
	}
	decoder.findings = append(decoder.findings, decoder.manifest.Validate()...)
	decoder.findings = append(decoder.findings, mcpdomain.Validate(decoder.manifest.MCP)...)
	return decoder.manifest, decoder.findings, nil
}

type decoder struct {
	path        string
	positions   map[string]diagnostic.Position
	manifest    harness.Manifest
	invalidCode string
	findings    []diagnostic.Diagnostic
}

func (d *decoder) add(pointer, message, fix string) {
	code := d.invalidCode
	if code == "" {
		code = codeInvalidValue
	}
	d.findings = append(d.findings, diagnostic.NewError(
		code, d.path, positionForPointer(d.positions, pointer), message, fix,
	))
}

func (d *decoder) decodePolicy(root map[string]any) {
	if markdown, ok := root["markdown"].(map[string]any); ok {
		d.decodeMarkdown(markdown, "/markdown")
	}
	if router, ok := root["router"].(map[string]any); ok {
		if mode, ok := router["mode"].(string); ok {
			d.manifest.Router = harness.RouterMode(mode)
		}
	}
	if integration, ok := root["integration"].(map[string]any); ok {
		if mode, ok := integration["mode"].(string); ok {
			d.manifest.Integration.Mode = harness.IntegrationMode(mode)
		}
	}
}

func (d *decoder) decodeMarkdown(markdown map[string]any, pointer string) {
	if raw, exists := markdown["max_lines"]; exists {
		d.manifest.Markdown.Limit.Present = true
		if raw == nil {
			d.manifest.Markdown.Limit.Null = true
		} else {
			d.decodeLimit(raw, pointer+"/max_lines", &d.manifest.Markdown.Limit)
		}
	}
	overrides, ok := markdown["overrides"].(map[string]any)
	if !ok {
		return
	}
	for rawPath, rawValue := range overrides {
		pathPointer := yaml.Pointer([]string{"markdown", "overrides", rawPath})
		rel, err := harness.ParseRelativePath(rawPath)
		if err != nil {
			d.add(pathPointer, "Markdown override key must be a safe harness-relative path.", fixInvalidValue)
			continue
		}
		value, valid := decodePositive(rawValue)
		if !valid {
			d.add(pathPointer, "Markdown override must be a positive integer.", fixInvalidValue)
			continue
		}
		d.manifest.Markdown.Overrides[rel] = value
	}
}

func (d *decoder) decodeLimit(raw any, pointer string, limit *harness.LineLimit) {
	value, valid := decodePositive(raw)
	if !valid {
		d.add(pointer, "Markdown max_lines must be a positive integer or null.", fixInvalidValue)
		return
	}
	limit.Value = value
}

func decodePositive(raw any) (int, bool) {
	number, ok := raw.(json.Number)
	if !ok {
		return 0, false
	}
	return harness.ParsePositiveInteger(number.String())
}

func positionFor(positions map[string]diagnostic.Position, tokens []string) diagnostic.Position {
	for length := len(tokens); length >= 0; length-- {
		pointer := yaml.Pointer(tokens[:length])
		if pos, ok := positions[pointer]; ok {
			return pos
		}
	}
	return diagnostic.Position{}
}

func positionForPointer(positions map[string]diagnostic.Position, pointer string) diagnostic.Position {
	for {
		if pos, ok := positions[pointer]; ok {
			return pos
		}
		if pointer == "" {
			return diagnostic.Position{}
		}
		index := strings.LastIndex(pointer, "/")
		if index <= 0 {
			pointer = ""
			continue
		}
		pointer = pointer[:index]
	}
}
