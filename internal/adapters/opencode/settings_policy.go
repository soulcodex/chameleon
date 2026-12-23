package opencode

import (
	"strings"

	"github.com/tailscale/hujson"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

type agentPolicy struct {
	Mode           string
	HasMode        bool
	Model          modelPolicy
	HasModel       bool
	Permissions    []permissionRule
	HasPermissions bool
}

type modelPolicy struct {
	Short    string
	Expanded *expandedModel
}

type expandedModel struct {
	ProviderID string
	Model      string
	Variant    string
	HasVariant bool
}

type permissionRule struct {
	Action   string
	Resource string
	Effect   string
}

func parseAgentPolicy(object *hujson.Object, path string) (agentPolicy, []diagnostic.Diagnostic) {
	if duplicateObjectNames(object) {
		return agentPolicy{}, []diagnostic.Diagnostic{duplicateSettingFinding(path)}
	}
	policy := agentPolicy{}
	for _, member := range object.Members {
		name, ok := stringLiteral(member.Name.Value)
		if !ok {
			return policy, []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		switch name {
		case fieldAgentMode:
			mode, ok := stringLiteral(member.Value.Value)
			if !ok || !validAgentMode(mode) {
				return policy, []diagnostic.Diagnostic{invalidSettingFinding(path)}
			}
			policy.Mode = mode
			policy.HasMode = true
		case fieldAgentModel:
			model, findings := parseModelValue(member.Value.Value, path)
			if len(findings) > 0 {
				return policy, findings
			}
			policy.Model = model
			policy.HasModel = true
		case fieldPermissions:
			permissions, findings := parsePermissions(member.Value.Value, path)
			if len(findings) > 0 {
				return policy, findings
			}
			policy.Permissions = permissions
			policy.HasPermissions = true
		default:
			return policy, []diagnostic.Diagnostic{unsupportedSettingFinding(path)}
		}
	}
	return policy, nil
}

func parseModelValue(value hujson.ValueTrimmed, path string) (modelPolicy, []diagnostic.Diagnostic) {
	if short, ok := stringLiteral(value); ok {
		if !validModelShort(short) {
			return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		return modelPolicy{Short: short}, nil
	}
	object, ok := value.(*hujson.Object)
	if !ok {
		return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
	}
	if duplicateObjectNames(object) {
		return modelPolicy{}, []diagnostic.Diagnostic{duplicateSettingFinding(path)}
	}
	expanded := expandedModel{}
	hasProvider := false
	hasModel := false
	for _, member := range object.Members {
		name, ok := stringLiteral(member.Name.Value)
		if !ok {
			return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		text, ok := stringLiteral(member.Value.Value)
		if !ok {
			return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		switch name {
		case fieldModelProviderID:
			if !validProviderID(text) {
				return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
			}
			expanded.ProviderID = text
			hasProvider = true
		case fieldModelModel:
			if !validHashFree(text) {
				return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
			}
			expanded.Model = text
			hasModel = true
		case fieldModelVariant:
			if !validHashFree(text) {
				return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
			}
			expanded.Variant = text
			expanded.HasVariant = true
		default:
			return modelPolicy{}, []diagnostic.Diagnostic{unsupportedSettingFinding(path)}
		}
	}
	if !hasProvider || !hasModel {
		return modelPolicy{}, []diagnostic.Diagnostic{invalidSettingFinding(path)}
	}
	return modelPolicy{Expanded: &expanded}, nil
}

func parsePermissions(value hujson.ValueTrimmed, path string) ([]permissionRule, []diagnostic.Diagnostic) {
	array, ok := value.(*hujson.Array)
	if !ok {
		return nil, []diagnostic.Diagnostic{invalidSettingFinding(path)}
	}
	rules := make([]permissionRule, 0, len(array.Elements))
	for _, element := range array.Elements {
		object, ok := element.Value.(*hujson.Object)
		if !ok {
			return nil, []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		rule, findings := parsePermissionRule(object, path)
		if len(findings) > 0 {
			return nil, findings
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

func parsePermissionRule(object *hujson.Object, path string) (permissionRule, []diagnostic.Diagnostic) {
	if duplicateObjectNames(object) {
		return permissionRule{}, []diagnostic.Diagnostic{duplicateSettingFinding(path)}
	}
	rule := permissionRule{}
	hasAction := false
	hasResource := false
	hasEffect := false
	for _, member := range object.Members {
		name, ok := stringLiteral(member.Name.Value)
		if !ok {
			return rule, []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		text, ok := stringLiteral(member.Value.Value)
		if !ok {
			return rule, []diagnostic.Diagnostic{invalidSettingFinding(path)}
		}
		switch name {
		case fieldPermissionAction:
			rule.Action = text
			hasAction = true
		case fieldPermissionResource:
			rule.Resource = text
			hasResource = true
		case fieldPermissionEffect:
			if !validPermissionEffect(text) {
				return rule, []diagnostic.Diagnostic{invalidSettingFinding(path)}
			}
			rule.Effect = text
			hasEffect = true
		default:
			return rule, []diagnostic.Diagnostic{unsupportedSettingFinding(path)}
		}
	}
	if !hasAction || !hasResource || !hasEffect {
		return rule, []diagnostic.Diagnostic{invalidSettingFinding(path)}
	}
	return rule, nil
}

func validAgentMode(mode string) bool {
	return mode == modePrimary || mode == modeSubagent || mode == modeAll
}

func validPermissionEffect(effect string) bool {
	return effect == effectAllow || effect == effectAsk || effect == effectDeny
}

func validProviderID(value string) bool {
	return value != "" && !strings.ContainsAny(value, "/#")
}

func validHashFree(value string) bool {
	return value != "" && !strings.Contains(value, "#")
}

func validModelShort(value string) bool {
	if strings.Count(value, "#") > 1 {
		return false
	}
	base := value
	if hash := strings.IndexByte(value, '#'); hash >= 0 {
		if !validHashFree(value[hash+1:]) {
			return false
		}
		base = value[:hash]
	}
	slash := strings.IndexByte(base, '/')
	if slash <= 0 || slash == len(base)-1 {
		return false
	}
	provider := base[:slash]
	model := base[slash+1:]
	return validProviderID(provider) && validHashFree(model)
}
