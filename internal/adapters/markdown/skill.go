package markdown

import (
	"unicode/utf8"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	skillFieldName        = "name"
	skillFieldDescription = "description"
	codeSkillUnclosed     = "skill.frontmatter_unclosed"
	codeSkillMapping      = "skill.frontmatter_mapping_required"
	messageSkillUnclosed  = "Skill frontmatter opening delimiter has no closing delimiter line."
	messageSkillMapping   = "Skill frontmatter must parse as a YAML mapping."
	fixSkillFrontmatter   = "Use exact --- delimiter lines and a YAML 1.2 core mapping."
)

// ParseSkill frames portable SKILL.md metadata without OKF concept rules.
func ParseSkill(data []byte, path string) (skilldomain.Metadata, bool, []diagnostic.Diagnostic) {
	if !utf8.Valid(data) {
		return skilldomain.Metadata{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeInvalidUTF8, path, diagnostic.Position{}, messageInvalidUTF8, fixUTF8,
		)}
	}
	frontmatter, _, hasFrontmatter, closed := scanFrontmatter(data)
	if !hasFrontmatter {
		return skilldomain.Metadata{}, true, nil
	}
	if !closed {
		return skilldomain.Metadata{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeSkillUnclosed, path, diagnostic.Position{Line: 1, Column: 1}, messageSkillUnclosed, fixSkillFrontmatter,
		)}
	}
	node, findings := yaml.Parse(frontmatter, path)
	findings = shiftFindings(findings)
	if len(findings) > 0 {
		return skilldomain.Metadata{}, false, findings
	}
	root := yaml.Root(node)
	if root == nil {
		return skilldomain.Metadata{}, true, nil
	}
	if !yaml.IsMapping(root) {
		return skilldomain.Metadata{}, false, []diagnostic.Diagnostic{diagnostic.NewError(
			codeSkillMapping, path, shiftPosition(yaml.PositionOf(root)), messageSkillMapping, fixSkillFrontmatter,
		)}
	}
	metadata := skilldomain.Metadata{}
	extractSkillString(root, skillFieldName, &metadata.Name, &metadata.NamePresent, &metadata.NameString)
	extractSkillString(root, skillFieldDescription, &metadata.Description, &metadata.DescriptionPresent, &metadata.DescriptionString)
	return metadata, true, nil
}

func extractSkillString(root *yamlv4.Node, field string, value *string, present, isString *bool) {
	node, ok := yaml.MappingValue(root, field)
	if !ok {
		return
	}
	*present = true
	scalar, err := yaml.DecodeScalar(node)
	if err != nil || scalar.Kind != yaml.ScalarString {
		return
	}
	*value = scalar.String
	*isString = true
}
