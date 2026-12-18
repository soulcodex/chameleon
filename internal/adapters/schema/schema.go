// Package schema compiles and validates against the embedded Chameleon schemas.
package schema

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/soulcodex/chameleon/schemas"
)

const resourceBase = "https://schemas.chameleon.local/"

const (
	manifestResource = "chameleon.schema.json"
	mcpResource      = "mcp-server.schema.json"
	lockResource     = "skills-lock.schema.json"
	ownedResource    = "skills-owned.schema.json"
)

// Issue is a redacted schema constraint finding without instance values.
type Issue struct {
	Keyword      string
	InstancePath []string
}

// Validator holds compiled canonical schema entrypoints.
type Validator struct {
	compiled map[string]*jsonschema.Schema
}

type denyLoader struct{}

func (denyLoader) Load(string) (any, error) {
	return nil, errors.New("schema resource loading is disabled")
}

// NewValidator compiles the embedded schema suite with a denied external loader.
func NewValidator() (*Validator, error) {
	compiler := jsonschema.NewCompiler()
	compiler.DefaultDraft(jsonschema.Draft2020)
	compiler.AssertFormat()
	compiler.UseLoader(denyLoader{})
	schemaFiles := schemas.Files()
	entries, err := fs.ReadDir(schemaFiles, ".")
	if err != nil {
		return nil, fmt.Errorf("list embedded schemas: %w", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		data, err := fs.ReadFile(schemaFiles, name)
		if err != nil {
			return nil, fmt.Errorf("read embedded schema %s: %w", name, err)
		}
		document, err := jsonschema.UnmarshalJSON(bytes.NewReader(data))
		if err != nil {
			return nil, fmt.Errorf("decode embedded schema %s: %w", name, err)
		}
		if err := compiler.AddResource(resourceBase+name, document); err != nil {
			return nil, fmt.Errorf("register embedded schema %s: %w", name, err)
		}
	}
	entrypoints := []string{manifestResource, mcpResource, lockResource, ownedResource}
	validator := &Validator{compiled: make(map[string]*jsonschema.Schema, len(entrypoints))}
	for _, name := range entrypoints {
		compiled, err := compiler.Compile(resourceBase + name)
		if err != nil {
			return nil, fmt.Errorf("compile embedded schema %s: %w", name, err)
		}
		validator.compiled[name] = compiled
	}
	return validator, nil
}

// ValidateManifest validates a projected chameleon.yaml instance.
func (v *Validator) ValidateManifest(value any) ([]Issue, error) {
	return v.validate(manifestResource, value)
}

// ValidateMCPServer validates a standalone MCP server declaration.
func (v *Validator) ValidateMCPServer(value any) ([]Issue, error) {
	return v.validate(mcpResource, value)
}

// ValidateLock validates a parsed skills lock instance.
func (v *Validator) ValidateLock(value any) ([]Issue, error) {
	return v.validate(lockResource, value)
}

// ValidateOwnership validates a parsed skills ownership receipt instance.
func (v *Validator) ValidateOwnership(value any) ([]Issue, error) {
	return v.validate(ownedResource, value)
}

func (v *Validator) validate(resource string, value any) ([]Issue, error) {
	compiled, ok := v.compiled[resource]
	if !ok {
		return nil, errors.New("schema entrypoint is not compiled")
	}
	err := compiled.Validate(value)
	if err == nil {
		return nil, nil
	}
	var validation *jsonschema.ValidationError
	if !errors.As(err, &validation) {
		return nil, errors.New("schema validation failed")
	}
	issues := make([]Issue, 0)
	collectIssues(validation, &issues)
	return normalizeIssues(issues), nil
}

func collectIssues(validation *jsonschema.ValidationError, issues *[]Issue) {
	if len(validation.Causes) > 0 {
		for _, cause := range validation.Causes {
			collectIssues(cause, issues)
		}
		return
	}
	*issues = append(*issues, Issue{
		Keyword:      keywordFor(validation),
		InstancePath: append([]string(nil), validation.InstanceLocation...),
	})
}

func keywordFor(validation *jsonschema.ValidationError) string {
	path := validation.ErrorKind.KeywordPath()
	for index := len(path) - 1; index >= 0; index-- {
		if path[index] != "" {
			return path[index]
		}
	}
	if slash := strings.LastIndex(validation.SchemaURL, "/"); slash >= 0 && slash+1 < len(validation.SchemaURL) {
		return validation.SchemaURL[slash+1:]
	}
	return "schema"
}

func normalizeIssues(issues []Issue) []Issue {
	unique := make(map[string]bool, len(issues))
	result := make([]Issue, 0, len(issues))
	for _, issue := range issues {
		key := issue.Keyword + "\x00" + joinPath(issue.InstancePath)
		if unique[key] {
			continue
		}
		unique[key] = true
		result = append(result, issue)
	}
	sort.Slice(result, func(i, j int) bool {
		left, right := joinPath(result[i].InstancePath), joinPath(result[j].InstancePath)
		if left != right {
			return left < right
		}
		return result[i].Keyword < result[j].Keyword
	})
	return result
}

func joinPath(tokens []string) string {
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(tokens)
	return buffer.String()
}
