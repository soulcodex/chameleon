// Package opencode renders and reconciles OpenCode configuration views.
package opencode

import (
	"errors"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

var errAgentMarkdownEncode = errors.New("encode native agent Markdown")

const agentFrontmatterOverhead = 8

type agentFrontmatter struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Mode        *string           `yaml:"mode,omitempty"`
	Model       *string           `yaml:"model,omitempty"`
	Permissions *[]permissionYAML `yaml:"permissions,omitempty"`
}

type agentExpandedFrontmatter struct {
	Name        string            `yaml:"name"`
	Description string            `yaml:"description"`
	Mode        *string           `yaml:"mode,omitempty"`
	Model       expandedModelYAML `yaml:"model"`
	Permissions *[]permissionYAML `yaml:"permissions,omitempty"`
}

type permissionYAML struct {
	Action   string `yaml:"action"`
	Resource string `yaml:"resource"`
	Effect   string `yaml:"effect"`
}

type expandedModelYAML struct {
	ProviderID string `yaml:"providerID"`
	Model      string `yaml:"model"`
	Variant    string `yaml:"variant,omitempty"`
}

func renderAgentMarkdown(agent synchronize.AgentSource, policy agentPolicy) ([]byte, error) {
	mode, permissions := agentPolicyYAML(policy)
	var encoded []byte
	var err error
	if policy.HasModel && policy.Model.Expanded != nil {
		model := expandedModelYAML{
			ProviderID: policy.Model.Expanded.ProviderID,
			Model:      policy.Model.Expanded.Model,
		}
		if policy.Model.Expanded.HasVariant {
			model.Variant = policy.Model.Expanded.Variant
		}
		encoded, err = yamlv4.Marshal(agentExpandedFrontmatter{
			Name:        string(agent.ID),
			Description: agent.Description,
			Mode:        mode,
			Model:       model,
			Permissions: permissions,
		})
	} else {
		var model *string
		if policy.HasModel {
			short := policy.Model.Short
			model = &short
		}
		encoded, err = yamlv4.Marshal(agentFrontmatter{
			Name:        string(agent.ID),
			Description: agent.Description,
			Mode:        mode,
			Model:       model,
			Permissions: permissions,
		})
	}
	if err != nil {
		return nil, errAgentMarkdownEncode
	}
	data := make([]byte, 0, len(encoded)+len(agent.Body)+agentFrontmatterOverhead)
	data = append(data, frontmatterDelimiter...)
	data = append(data, encoded...)
	data = append(data, frontmatterDelimiter...)
	data = append(data, agent.Body...)
	return data, nil
}

func agentPolicyYAML(policy agentPolicy) (*string, *[]permissionYAML) {
	var mode *string
	if policy.HasMode {
		value := policy.Mode
		mode = &value
	}
	if !policy.HasPermissions {
		return mode, nil
	}
	permissions := make([]permissionYAML, 0, len(policy.Permissions))
	for _, rule := range policy.Permissions {
		permissions = append(permissions, permissionYAML(rule))
	}
	return mode, &permissions
}

func policyFor(settings parsedSettings, id harness.PortableID) agentPolicy {
	policy, ok := settings.Agents[id]
	if !ok {
		return agentPolicy{}
	}
	return policy
}
