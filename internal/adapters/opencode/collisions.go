package opencode

import (
	"context"
	"github.com/soulcodex/chameleon/internal/application/source"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/tailscale/hujson"
)

type skipMatcher struct {
	files map[string]bool
	dirs  []string
}

func newSkipMatcher(files, dirs []string) skipMatcher {
	fileSet := make(map[string]bool, len(files))
	for _, file := range files {
		fileSet[file] = true
	}
	return skipMatcher{files: fileSet, dirs: append([]string(nil), dirs...)}
}

func (m skipMatcher) skip(path string) bool {
	if m.files[path] {
		return true
	}
	for _, directory := range m.dirs {
		if path == directory || strings.HasPrefix(path, directory+"/") {
			return true
		}
	}
	return false
}

type collisionFilter struct {
	agentIDs      map[string]bool
	skillIDs      map[string]bool
	skip          skipMatcher
	managedSkills bool
}

func scanCollisions(
	ctx context.Context,
	reader source.RootReader,
	targetRoot string,
	config *configFile,
	filter collisionFilter,
) ([]diagnostic.Diagnostic, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	seen := make(map[string]bool)
	add := func(finding diagnostic.Diagnostic) {
		key := finding.Code + "\x00" + finding.Path
		if seen[key] {
			return
		}
		seen[key] = true
		findings = append(findings, finding)
	}
	agentOccurrences, agentFindings, err := scanAgentOccurrences(ctx, reader, filter.skip)
	if err != nil {
		return nil, err
	}
	appendCollisions(agentOccurrences, filter.agentIDs, filter.skip, add)
	for _, finding := range agentFindings {
		add(finding)
	}
	aliasOccurrences, aliasFindings, err := configAgentAliasOccurrences(config)
	if err != nil {
		return nil, err
	}
	for _, finding := range aliasFindings {
		add(finding)
	}
	appendCollisions(aliasOccurrences, filter.agentIDs, skipMatcher{}, add)

	skillOccurrences, skillFindings, err := scanImplicitSkillOccurrences(ctx, reader, filter.skip)
	if err != nil {
		return nil, err
	}
	extraOccurrences, unvisited, extraFindings, err := scanExtraSkillOccurrences(ctx, reader, targetRoot, config, filter.skip)
	if err != nil {
		return nil, err
	}
	skillOccurrences = append(skillOccurrences, extraOccurrences...)
	appendCollisions(skillOccurrences, filter.skillIDs, filter.skip, add)
	for _, finding := range skillFindings {
		add(finding)
	}
	for _, finding := range extraFindings {
		add(finding)
	}
	if unvisited && filter.managedSkills && config != nil {
		add(targetWarning(
			codeSkillSourceShadow,
			configKey(config.filename, fieldSkills),
			messageSkillSourceShadow,
			fixSkillSourceShadow,
		))
	}
	return findings, nil
}

func appendCollisions(
	occurrences []occurrence,
	expected map[string]bool,
	skip skipMatcher,
	add func(diagnostic.Diagnostic),
) {
	for _, item := range occurrences {
		if !expected[item.id] || skip.skip(item.path) {
			continue
		}
		add(targetError(codeCollision, item.path, messageCollision, fixCollision))
	}
}

func configAgentAliasOccurrences(config *configFile) ([]occurrence, []diagnostic.Diagnostic, error) {
	if config == nil {
		return nil, nil, nil
	}
	entries, ok := objectMemberMap(config.root)
	if !ok {
		return nil, []diagnostic.Diagnostic{configUnsupported(config.filename)}, nil
	}
	occurrences := make([]occurrence, 0)
	findings := make([]diagnostic.Diagnostic, 0)
	for _, field := range []string{"agents", "agent", "mode"} {
		entry, found := entries[field]
		if !found {
			continue
		}
		object, ok := entry.value.Value.(*hujson.Object)
		if !ok {
			continue
		}
		aliases, ok := objectMemberMap(object)
		if !ok {
			findings = append(findings, configUnsupported(configKey(config.filename, field)))
			continue
		}
		for name := range aliases {
			occurrences = append(occurrences, occurrence{
				id:   name,
				path: configKey(config.filename, field+"."+name),
			})
		}
	}
	return occurrences, findings, nil
}

func idSet(values []string) map[string]bool {
	result := make(map[string]bool, len(values))
	for _, value := range values {
		result[value] = true
	}
	return result
}
