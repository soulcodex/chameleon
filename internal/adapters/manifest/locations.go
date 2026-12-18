package manifest

import (
	"net/url"
	"strconv"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	messageLocationID   = "Configured location identifier must use the portable lower-case grammar."
	messageLocationPath = "Configured location path must be a safe relative path."
	messageAdapterEntry = "Configured adapter entry must use a portable id and safe relative path."
	fixLocationPath     = "Use a portable relative path for the declared location value."
	messageFolderValue  = "Configured folder must be one lower-case portable child component."
	fixFolderValue      = "Use a single lower-case child folder name with optional leading dot."
	messageSkillSource  = "Skill source declaration does not match the selected local or Git contract."
	fixSkillSource      = "Declare a local or sanitized HTTPS Git skill source with contained relative paths."
)

func (d *decoder) decodeLocations(root map[string]any) {
	locations, ok := root["locations"].(map[string]any)
	if !ok {
		return
	}
	if rules, ok := locations[ruleLocationKey].(map[string]any); ok {
		d.manifest.Locations.Rules = d.decodeCategory(rules, "/locations/rules", harness.DefaultRulesFolder)
	}
	if agents, ok := locations["agents"].(map[string]any); ok {
		d.manifest.Locations.Agents = d.decodeCategory(agents, "/locations/agents", harness.DefaultAgentsFolder)
	}
	if adapters, ok := locations["adapters"].(map[string]any); ok {
		d.decodeAdapters(adapters)
	}
	if skills, ok := locations["skills"].(map[string]any); ok {
		d.decodeSkills(skills)
	}
	if state, ok := locations["state"].(map[string]any); ok {
		d.manifest.Locations.State = d.folder(state, "/locations/state", harness.DefaultStateFolder)
	}
}

func (d *decoder) decodeCategory(raw map[string]any, pointer string, fallback harness.Folder) harness.CategoryLocation {
	result := harness.CategoryLocation{Folder: d.folder(raw, pointer, fallback)}
	entries, ok := raw["entries"].([]any)
	if !ok {
		return result
	}
	for index, item := range entries {
		entry, ok := item.(map[string]any)
		if !ok {
			continue
		}
		rawPath, ok := entry["path"].(string)
		if !ok {
			continue
		}
		rel, err := harness.ParseRelativePath(rawPath)
		if err != nil {
			d.add(pointer+"/entries/"+itoa(index)+"/path", messageLocationPath, fixLocationPath)
			continue
		}
		result.Entries = append(result.Entries, rel)
	}
	return result
}

func (d *decoder) decodeAdapters(raw map[string]any) {
	result := harness.AdapterLocation{Folder: d.folder(raw, "/locations/adapters", harness.DefaultAdaptersFolder)}
	entries, ok := raw["entries"].([]any)
	if ok {
		for index, item := range entries {
			entry, ok := item.(map[string]any)
			if !ok {
				continue
			}
			id, idErr := harness.ParsePortableID(stringValue(entry["id"]))
			path, pathErr := harness.ParseRelativePath(stringValue(entry["path"]))
			if idErr != nil || pathErr != nil {
				d.add("/locations/adapters/entries/"+itoa(index), messageAdapterEntry, fixLocationPath)
				continue
			}
			result.Entries = append(result.Entries, harness.AdapterEntry{ID: id, Path: path})
		}
	}
	d.manifest.Locations.Adapters = result
}

func (d *decoder) decodeSkills(raw map[string]any) {
	result := harness.SkillLocations{
		Folder:   d.folder(raw, "/locations/skills", harness.DefaultSkillsFolder),
		Scopes:   map[harness.PortableID]harness.RelativePath{},
		Profiles: map[harness.PortableID][]harness.PortableID{},
	}
	if defaultProfile, ok := raw["default_profile"].(string); ok {
		if id, err := harness.ParsePortableID(defaultProfile); err == nil {
			result.DefaultProfile = &id
		} else {
			d.add("/locations/skills/default_profile", messageLocationID, fixLocationPath)
		}
	}
	d.decodeScopes(raw, &result)
	d.decodeProfiles(raw, &result)
	d.decodeSkillEntries(raw, &result)
	d.manifest.Locations.Skills = result
}

func (d *decoder) decodeScopes(raw map[string]any, result *harness.SkillLocations) {
	scopes, ok := raw["scopes"].(map[string]any)
	if !ok {
		return
	}
	for rawID, rawScope := range scopes {
		scopeID, idErr := harness.ParsePortableID(rawID)
		scope, scopeOK := rawScope.(map[string]any)
		path, pathErr := harness.ParseRelativePath(stringValue(scope["path"]))
		if idErr != nil || pathErr != nil || !scopeOK {
			d.add("/locations/skills/scopes/"+rawID, messageLocationID, fixLocationPath)
			continue
		}
		result.Scopes[scopeID] = path
	}
}

func (d *decoder) decodeProfiles(raw map[string]any, result *harness.SkillLocations) {
	profiles, ok := raw["profiles"].(map[string]any)
	if !ok {
		return
	}
	for rawID, rawProfile := range profiles {
		profileID, idErr := harness.ParsePortableID(rawID)
		profile, profileOK := rawProfile.(map[string]any)
		if idErr != nil || !profileOK {
			d.add("/locations/skills/profiles/"+rawID, messageLocationID, fixLocationPath)
			continue
		}
		items, _ := profile["scopes"].([]any)
		scopes := make([]harness.PortableID, 0, len(items))
		for _, item := range items {
			scopeID, err := harness.ParsePortableID(stringValue(item))
			if err != nil {
				d.add("/locations/skills/profiles/"+rawID+"/scopes", messageLocationID, fixLocationPath)
				continue
			}
			scopes = append(scopes, scopeID)
		}
		result.Profiles[profileID] = scopes
	}
}

func (d *decoder) decodeSkillEntries(raw map[string]any, result *harness.SkillLocations) {
	entries, ok := raw["entries"].([]any)
	if !ok {
		return
	}
	for index, item := range entries {
		entryMap, ok := item.(map[string]any)
		if !ok {
			continue
		}
		entry, valid := d.decodeSkillEntry(entryMap, "/locations/skills/entries/"+itoa(index))
		if valid {
			result.Entries = append(result.Entries, entry)
		}
	}
}

func (d *decoder) decodeSkillEntry(raw map[string]any, pointer string) (harness.SkillEntry, bool) {
	id, idErr := harness.ParsePortableID(stringValue(raw["id"]))
	scope, scopeErr := harness.ParsePortableID(stringValue(raw["scope"]))
	sourceMap, sourceOK := raw["source"].(map[string]any)
	if idErr != nil || scopeErr != nil || !sourceOK {
		d.add(pointer, messageLocationID, fixLocationPath)
		return harness.SkillEntry{}, false
	}
	entry := harness.SkillEntry{ID: id, Scope: scope, Enabled: true}
	if enabled, ok := raw[keyEnabled].(bool); ok {
		entry.Enabled = enabled
	}
	if destination, ok := raw["destination"].(string); ok {
		rel, err := harness.ParseRelativePath(destination)
		if err != nil {
			d.add(pointer+"/destination", messageLocationPath, fixLocationPath)
			return harness.SkillEntry{}, false
		}
		entry.Destination = &rel
	}
	source, valid := d.decodeSource(sourceMap, pointer+"/source")
	if !valid {
		return harness.SkillEntry{}, false
	}
	entry.Source = source
	return entry, true
}

func (d *decoder) decodeSource(raw map[string]any, pointer string) (harness.SkillSource, bool) {
	kind := stringValue(raw["type"])
	switch kind {
	case string(harness.SkillSourceLocal):
		rel, err := harness.ParseRelativePath(stringValue(raw["path"]))
		if err != nil {
			d.add(pointer+"/path", messageSkillSource, fixSkillSource)
			return harness.SkillSource{}, false
		}
		return harness.SkillSource{Kind: harness.SkillSourceLocal, Path: rel}, true
	case string(harness.SkillSourceGit):
		repository := stringValue(raw["repository"])
		skillPath, pathErr := harness.ParseRepositoryPath(stringValue(raw["skill_path"]))
		if pathErr != nil || !validRepository(repository) {
			d.add(pointer, messageSkillSource, fixSkillSource)
			return harness.SkillSource{}, false
		}
		source := harness.SkillSource{
			Kind:       harness.SkillSourceGit,
			Repository: repository,
			SkillPath:  skillPath,
		}
		source.Ref = stringValue(raw["ref"])
		source.TokenEnv = stringValue(raw["token_env"])
		return source, true
	default:
		d.add(pointer, messageSkillSource, fixSkillSource)
		return harness.SkillSource{}, false
	}
}

func validRepository(raw string) bool {
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Host == "" || parsed.User != nil {
		return false
	}
	return parsed.RawQuery == "" && parsed.Fragment == ""
}

func (d *decoder) folder(raw map[string]any, pointer string, fallback harness.Folder) harness.Folder {
	value, exists := raw["folder"]
	if !exists {
		return fallback
	}
	folder, err := harness.ParseFolder(stringValue(value))
	if err != nil {
		d.add(pointer+"/folder", messageFolderValue, fixFolderValue)
		return fallback
	}
	return folder
}

func stringValue(value any) string {
	text, _ := value.(string)
	return text
}

func itoa(value int) string {
	return strconv.Itoa(value)
}
