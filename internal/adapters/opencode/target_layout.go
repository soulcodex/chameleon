package opencode

import (
	"errors"
	"io/fs"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
)

var errUnsupportedRenderedPath = errors.New("rendered OpenCode output path is unsupported")

type desiredFile struct {
	Path string
	Data []byte
	Mode fs.FileMode
}

type desiredLayout struct {
	Files        []desiredFile
	OwnedDirs    []string
	RequiredDirs []string
}

func layoutFromRendered(rendered synchronize.RenderResult, config *renderedConfig) (desiredLayout, error) {
	fileMap := make(map[string]synchronize.RenderedFile, len(rendered.Files))
	required := make(map[string]bool)
	owned := make(map[string]bool)
	for _, file := range rendered.Files {
		if file.Path == config.Filename {
			continue
		}
		if _, duplicate := fileMap[file.Path]; duplicate {
			return desiredLayout{}, errUnsupportedRenderedPath
		}
		if !supportedRenderedPath(file.Path) {
			return desiredLayout{}, errUnsupportedRenderedPath
		}
		fileMap[file.Path] = file
		segments := strings.Split(file.Path, "/")
		for index := 1; index < len(segments); index++ {
			prefix := strings.Join(segments[:index], "/")
			required[prefix] = true
			if ownedPrefix(prefix) {
				owned[prefix] = true
			}
		}
	}
	files := make([]desiredFile, 0, len(fileMap))
	for path, file := range fileMap {
		mode := change.FileModeRegular
		if file.Executable {
			mode = change.FileModeExecutable
		}
		files = append(files, desiredFile{Path: path, Data: file.Data, Mode: mode})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return desiredLayout{
		Files:        files,
		OwnedDirs:    sortedKeys(owned),
		RequiredDirs: sortedKeys(required),
	}, nil
}

func supportedRenderedPath(path string) bool {
	return strings.HasPrefix(path, "chameleon/harness/") ||
		strings.HasPrefix(path, "agents/") ||
		strings.HasPrefix(path, "skills/")
}

func ownedPrefix(prefix string) bool {
	if prefix == "chameleon/harness" || strings.HasPrefix(prefix, "chameleon/harness/") {
		return true
	}
	return strings.HasPrefix(prefix, "skills/")
}

func sortedKeys(values map[string]bool) []string {
	result := make([]string, 0, len(values))
	for value := range values {
		result = append(result, value)
	}
	sort.Strings(result)
	return result
}

func desiredApplyFrom(
	layout desiredLayout,
	config *renderedConfig,
	renderInput synchronize.RenderInput,
	selectedProfile string,
) desiredApply {
	agentIDs := make([]string, 0, len(renderInput.Agents))
	seenAgents := make(map[string]bool)
	for _, agent := range renderInput.Agents {
		id := string(agent.ID)
		if !seenAgents[id] {
			seenAgents[id] = true
			agentIDs = append(agentIDs, id)
		}
	}
	sort.Strings(agentIDs)
	skillIDs := make([]string, 0, len(renderInput.Skills))
	seenSkills := make(map[string]bool)
	for _, skill := range renderInput.Skills {
		id := string(skill.ID)
		if !seenSkills[id] {
			seenSkills[id] = true
			skillIDs = append(skillIDs, id)
		}
	}
	sort.Strings(skillIDs)
	servers := make([]mcpValue, 0, len(config.MCPServers))
	for _, server := range config.MCPServers {
		servers = append(servers, mcpValue{
			ID:    server.ID,
			Value: append([]byte(nil), server.Value...),
		})
	}
	skipFiles := make([]string, 0, len(layout.Files))
	for _, file := range layout.Files {
		skipFiles = append(skipFiles, file.Path)
	}
	return desiredApply{
		Profile:          selectedProfile,
		AgentIDs:         agentIDs,
		SkillIDs:         skillIDs,
		InstructionPath:  config.InstructionPath,
		InstructionValue: config.InstructionValue,
		MCPServers:       servers,
		SkipFiles:        skipFiles,
		SkipDirs:         append([]string(nil), layout.OwnedDirs...),
	}
}
