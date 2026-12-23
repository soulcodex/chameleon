package markdown

import (
	"fmt"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
)

const (
	fieldType           = "type"
	fieldStatus         = "status"
	messageFieldType    = "Frontmatter field %s has an unexpected type."
	messageListType     = "Frontmatter field %s must be a list of strings."
	fixMetadataType     = "Use the documented YAML type for the field or remove it."
	fixMetadataListType = "Use a YAML list of strings for the declared Chameleon field."
)

func extractType(root *yamlv4.Node, path string, meta *guidance.Metadata, findings *[]diagnostic.Diagnostic) {
	node, ok := yaml.MappingValue(root, fieldType)
	if !ok {
		return
	}
	meta.TypePos = shiftPosition(yaml.PositionOf(node))
	scalar, err := yaml.DecodeScalar(node)
	if err != nil {
		meta.TypeInvalid = true
		addFieldFinding(findings, diagnostic.Error, path, meta.TypePos, fieldType, messageFieldType, fixMetadataType)
		return
	}
	switch scalar.Kind {
	case yaml.ScalarNull:
		meta.TypePresent = false
		meta.Type = ""
	case yaml.ScalarString:
		meta.TypePresent = true
		meta.Type = scalar.String
	default:
		meta.TypeInvalid = true
		addFieldFinding(findings, diagnostic.Error, path, meta.TypePos, fieldType, messageFieldType, fixMetadataType)
	}
}

func extractStatus(root *yamlv4.Node, path string, meta *guidance.Metadata, findings *[]diagnostic.Diagnostic) {
	node, ok := yaml.MappingValue(root, fieldStatus)
	if !ok {
		return
	}
	meta.StatusPos = shiftPosition(yaml.PositionOf(node))
	scalar, err := yaml.DecodeScalar(node)
	if err != nil {
		meta.Status = guidance.StatusUnknown
		meta.StatusInvalid = true
		addFieldFinding(findings, diagnostic.Warning, path, meta.StatusPos, fieldStatus, messageFieldType, fixMetadataType)
		return
	}
	switch scalar.Kind {
	case yaml.ScalarNull:
		meta.Status = guidance.StatusStable
	case yaml.ScalarString:
		meta.StatusRaw = scalar.String
		meta.Status = guidance.StatusFor(scalar.String, true)
	default:
		meta.Status = guidance.StatusUnknown
		meta.StatusInvalid = true
		addFieldFinding(findings, diagnostic.Warning, path, meta.StatusPos, fieldStatus, messageFieldType, fixMetadataType)
	}
}

func extractOptionalString(root *yamlv4.Node, key, path string, meta *guidance.Metadata, findings *[]diagnostic.Diagnostic, description bool) {
	node, ok := yaml.MappingValue(root, key)
	if !ok {
		return
	}
	pos := shiftPosition(yaml.PositionOf(node))
	scalar, err := yaml.DecodeScalar(node)
	if err != nil {
		addFieldFinding(findings, diagnostic.Warning, path, pos, key, messageFieldType, fixMetadataType)
		return
	}
	if scalar.Kind == yaml.ScalarNull {
		return
	}
	if scalar.Kind != yaml.ScalarString {
		addFieldFinding(findings, diagnostic.Warning, path, pos, key, messageFieldType, fixMetadataType)
		return
	}
	if description {
		meta.Description = scalar.String
		meta.DescriptionPos = pos
		return
	}
	meta.Title = scalar.String
}

func extractID(root *yamlv4.Node, meta *guidance.Metadata) {
	node, ok := yaml.MappingValue(root, "id")
	if !ok {
		return
	}
	meta.IDPresent = true
	meta.IDPos = shiftPosition(yaml.PositionOf(node))
	scalar, err := yaml.DecodeScalar(node)
	if err == nil && scalar.Kind == yaml.ScalarString {
		meta.ID = scalar.String
		meta.IDIsString = true
	}
}

func extractStringList(root *yamlv4.Node, key, path string, meta *guidance.Metadata, findings *[]diagnostic.Diagnostic, when bool) {
	node, ok := yaml.MappingValue(root, key)
	if !ok {
		return
	}
	pos := shiftPosition(yaml.PositionOf(node))
	setPosition(meta, when, pos)
	items, isSequence := yaml.SequenceItems(node)
	if !isSequence {
		scalar, err := yaml.DecodeScalar(node)
		if err == nil && scalar.Kind == yaml.ScalarNull {
			return
		}
		setInvalid(meta, when)
		addFieldFinding(findings, diagnostic.Error, path, pos, key, messageListType, fixMetadataListType)
		return
	}
	setPresent(meta, when, true)
	values := make([]string, 0, len(items))
	for _, item := range items {
		scalar, err := yaml.DecodeScalar(item)
		if err != nil || scalar.Kind != yaml.ScalarString {
			setInvalid(meta, when)
			addFieldFinding(findings, diagnostic.Error, path, pos, key, messageListType, fixMetadataListType)
			return
		}
		values = append(values, scalar.String)
	}
	setValues(meta, when, values)
}

func setPresent(meta *guidance.Metadata, when, present bool) {
	if when {
		meta.WhenPresent = present
		return
	}
	meta.UnlessPresent = present
}

func setPosition(meta *guidance.Metadata, when bool, pos diagnostic.Position) {
	if when {
		meta.WhenPos = pos
		return
	}
	meta.UnlessPos = pos
}

func setInvalid(meta *guidance.Metadata, when bool) {
	if when {
		meta.WhenInvalid = true
		return
	}
	meta.UnlessInvalid = true
}

func setValues(meta *guidance.Metadata, when bool, values []string) {
	if when {
		meta.When = values
		return
	}
	meta.Unless = values
}

func addFieldFinding(findings *[]diagnostic.Diagnostic, severity diagnostic.Severity, path string, pos diagnostic.Position, field, messageTemplate, fix string) {
	message := fmt.Sprintf(messageTemplate, field)
	if severity == diagnostic.Error {
		*findings = append(*findings, diagnostic.NewError(codeMetadataType, path, pos, message, fix))
		return
	}
	*findings = append(*findings, diagnostic.NewWarning(codeMetadataType, path, pos, message, fix))
}
