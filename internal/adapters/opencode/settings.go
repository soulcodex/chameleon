package opencode

import (
	"unicode/utf8"

	"github.com/tailscale/hujson"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type parsedSettings struct {
	Schema    string
	HasSchema bool
	Agents    map[harness.PortableID]agentPolicy
}

func parseSettings(
	data []byte,
	path string,
	declared map[harness.PortableID]bool,
) (parsedSettings, []diagnostic.Diagnostic) {
	result := parsedSettings{Agents: make(map[harness.PortableID]agentPolicy)}
	if !utf8.Valid(data) {
		return result, []diagnostic.Diagnostic{invalidSettingsFinding(path)}
	}
	value, err := hujson.Parse(data)
	if err != nil {
		return result, []diagnostic.Diagnostic{invalidSettingsFinding(path)}
	}
	root, ok := value.Value.(*hujson.Object)
	if !ok {
		return result, []diagnostic.Diagnostic{invalidSettingsFinding(path)}
	}
	if duplicateObjectNames(root) {
		return result, []diagnostic.Diagnostic{duplicateSettingFinding(path)}
	}
	for _, member := range root.Members {
		name, ok := stringLiteral(member.Name.Value)
		if !ok {
			return result, []diagnostic.Diagnostic{invalidSettingsFinding(path)}
		}
		switch name {
		case fieldSchema:
			schema, ok := stringLiteral(member.Value.Value)
			if !ok {
				return result, []diagnostic.Diagnostic{invalidSettingFinding(path)}
			}
			result.Schema = schema
			result.HasSchema = true
		case fieldAgents:
			agents, ok := member.Value.Value.(*hujson.Object)
			if !ok {
				return result, []diagnostic.Diagnostic{invalidSettingFinding(path)}
			}
			if findings := parseAgents(agents, path, declared, &result); len(findings) > 0 {
				return result, findings
			}
		default:
			return result, []diagnostic.Diagnostic{unsupportedSettingFinding(path)}
		}
	}
	return result, nil
}

func parseAgents(
	agents *hujson.Object,
	path string,
	declared map[harness.PortableID]bool,
	result *parsedSettings,
) []diagnostic.Diagnostic {
	if duplicateObjectNames(agents) {
		return []diagnostic.Diagnostic{duplicateSettingFinding(path)}
	}
	for _, member := range agents.Members {
		name, ok := stringLiteral(member.Name.Value)
		if !ok {
			return []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		id, err := harness.ParsePortableID(name)
		if err != nil {
			return []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		if !declared[id] {
			return []diagnostic.Diagnostic{undeclaredAgentFinding(path)}
		}
		policyObject, ok := member.Value.Value.(*hujson.Object)
		if !ok {
			return []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		policy, findings := parseAgentPolicy(policyObject, path)
		if len(findings) > 0 {
			return findings
		}
		result.Agents[id] = policy
	}
	return nil
}

func duplicateObjectNames(object *hujson.Object) bool {
	seen := make(map[string]bool, len(object.Members))
	for _, member := range object.Members {
		literal, ok := member.Name.Value.(hujson.Literal)
		if !ok || literal.Kind() != '"' {
			return true
		}
		name := literal.String()
		if seen[name] {
			return true
		}
		seen[name] = true
	}
	return false
}

func stringLiteral(value hujson.ValueTrimmed) (string, bool) {
	literal, ok := value.(hujson.Literal)
	if !ok || literal.Kind() != '"' {
		return "", false
	}
	return literal.String(), true
}

func invalidSettingsFinding(path string) diagnostic.Diagnostic {
	return settingFinding(path, codeInvalidSettings, messageInvalidSettings, fixFixSettings)
}

func invalidSettingFinding(path string) diagnostic.Diagnostic {
	return settingFinding(path, codeInvalidSettingValue, messageInvalidSettingValue, fixFixSettings)
}

func duplicateSettingFinding(path string) diagnostic.Diagnostic {
	return settingFinding(path, codeDuplicateSetting, messageDuplicateSetting, fixRemoveDuplicate)
}

func unsupportedSettingFinding(path string) diagnostic.Diagnostic {
	return settingFinding(path, codeUnsupportedSetting, messageUnsupportedSetting, fixFixSettings)
}

func undeclaredAgentFinding(path string) diagnostic.Diagnostic {
	return settingFinding(path, codeUndeclaredAgent, messageUndeclaredAgent, fixDeclareAgent)
}

func settingFinding(path, code, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}
