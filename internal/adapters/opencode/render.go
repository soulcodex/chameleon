package opencode

import (
	"bytes"
	"path/filepath"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	routeradapter "github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/application/synchronize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Renderer renders complete capability-checked native OpenCode V2 files.
type Renderer struct{}

// NewRenderer constructs the native OpenCode view renderer.
func NewRenderer() *Renderer {
	return &Renderer{}
}

type builtFile struct {
	path       string
	origin     string
	data       []byte
	executable bool
	markdown   bool
}

type renderedConfig struct {
	Filename         string
	Data             []byte
	InstructionPath  string
	InstructionValue string
	MCPServers       []renderedConfigServer
}

type renderedConfigServer struct {
	ID    harness.PortableID
	Value []byte
}

// Render validates settings, agents, skills, MCP declarations and final Markdown budgets.
func (r *Renderer) Render(input synchronize.RenderInput) (synchronize.RenderResult, error) {
	result, _, err := r.render(input)
	return result, err
}

func (r *Renderer) render(input synchronize.RenderInput) (synchronize.RenderResult, *renderedConfig, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	settings := parsedSettings{Agents: make(map[harness.PortableID]agentPolicy)}
	if input.HasSettings {
		settingsPath := string(input.SettingsPath)
		if settingsPath == "" {
			settingsPath = harness.ManifestFileName
		}
		parsed, settingFindings := parseSettings(input.Settings, settingsPath, declaredAgentSet(input))
		if len(settingFindings) > 0 {
			return synchronize.RenderResult{Findings: settingFindings}, nil, nil
		}
		settings = parsed
	}
	if input.RouterMode != harness.RouterFile && input.RouterMode != harness.RouterInline {
		findings = append(findings, outputFinding(harness.ManifestFileName))
	}
	built := make([]builtFile, 0)
	outputRoot := input.OutputRoot
	nativeRoot := filepath.ToSlash(filepath.Join(outputRoot, chameleonFolderName, harnessFolderName))
	nativeAgents, bound := routeradapter.Renderer{}.BindNativeHarnessRoot(input.AgentsDocument, nativeRoot)
	if bound {
		built = append(built, builtFile{
			path:     harnessPrefix + harness.AgentsFileName,
			origin:   harness.AgentsFileName,
			data:     nativeAgents,
			markdown: true,
		})
	} else {
		findings = append(findings, outputFinding(harness.AgentsFileName))
	}
	if input.RouterMode == harness.RouterFile {
		if input.RouterDocument == nil {
			findings = append(findings, outputFinding(harness.RouterFileName))
		} else {
			built = append(built, builtFile{
				path:     harnessPrefix + harness.RouterFileName,
				origin:   harness.RouterFileName,
				data:     append([]byte(nil), input.RouterDocument...),
				markdown: true,
			})
		}
	}
	built = append(built, renderRules(input.Rules, &findings)...)
	agentFiles, err := renderAgents(input.Agents, settings, &findings)
	if err != nil {
		return synchronize.RenderResult{}, nil, err
	}
	built = append(built, agentFiles...)
	built = append(built, renderSkills(input.Skills, &findings)...)
	servers, mcpFindings := convertMCPServers(input.MCP, input.HarnessRoot)
	findings = append(findings, mcpFindings...)
	var ownershipConfig *renderedConfig
	if len(mcpFindings) == 0 {
		configData := renderConfigDocument(outputRoot, settings, servers)
		built = append(built, builtFile{path: configFileName, data: configData})
		configServers := make([]renderedConfigServer, 0, len(servers))
		for _, server := range servers {
			configServers = append(configServers, renderedConfigServer{
				ID:    server.ID,
				Value: renderServerValue(server),
			})
		}
		ownershipConfig = &renderedConfig{
			Filename:         configFileName,
			Data:             configData,
			InstructionPath:  harnessPrefix + harness.AgentsFileName,
			InstructionValue: configInstructionValue(outputRoot),
			MCPServers:       configServers,
		}
	}
	findings = append(findings, markdownBudgetFindings(input.Manifest.Markdown, built)...)
	if diagnostic.HasErrors(findings) {
		return synchronize.RenderResult{Findings: findings}, nil, nil
	}
	sort.SliceStable(built, func(i, j int) bool { return built[i].path < built[j].path })
	files := make([]synchronize.RenderedFile, 0, len(built))
	for _, file := range built {
		files = append(files, synchronize.RenderedFile{
			Path:       file.path,
			Data:       file.data,
			Executable: file.executable,
		})
	}
	return synchronize.RenderResult{Files: files}, ownershipConfig, nil
}

func declaredAgentSet(input synchronize.RenderInput) map[harness.PortableID]bool {
	declared := make(map[harness.PortableID]bool, len(input.DeclaredAgents)+len(input.Agents))
	for _, id := range input.DeclaredAgents {
		declared[id] = true
	}
	for _, agent := range input.Agents {
		declared[agent.ID] = true
	}
	return declared
}

func renderRules(rules []synchronize.RuleSource, findings *[]diagnostic.Diagnostic) []builtFile {
	files := make([]builtFile, 0, len(rules))
	for _, rule := range rules {
		path := string(rule.Path)
		if path == "" || !skilldomain.ValidResourcePath(path) {
			*findings = append(*findings, outputFinding(path))
			continue
		}
		files = append(files, builtFile{
			path:     harnessPrefix + path,
			origin:   path,
			data:     append([]byte(nil), rule.Raw...),
			markdown: true,
		})
	}
	return files
}

func renderAgents(
	agents []synchronize.AgentSource,
	settings parsedSettings,
	findings *[]diagnostic.Diagnostic,
) ([]builtFile, error) {
	files := make([]builtFile, 0, len(agents))
	seen := make(map[harness.PortableID]bool, len(agents))
	for _, agent := range agents {
		origin := string(agent.OriginPath)
		if origin == "" {
			origin = harness.ManifestFileName
		}
		if !harness.ValidPortableID(string(agent.ID)) || seen[agent.ID] ||
			strings.TrimSpace(agent.Description) == "" ||
			len(bytes.TrimSpace(agent.Body)) == 0 {
			*findings = append(*findings, agentFinding(origin))
			continue
		}
		seen[agent.ID] = true
		data, err := renderAgentMarkdown(agent, policyFor(settings, agent.ID))
		if err != nil {
			return nil, err
		}
		files = append(files, builtFile{
			path:     agentsPrefix + string(agent.ID) + agentMarkdownExt,
			origin:   origin,
			data:     data,
			markdown: true,
		})
	}
	return files, nil
}

func renderSkills(skills []synchronize.SkillView, findings *[]diagnostic.Diagnostic) []builtFile {
	files := make([]builtFile, 0)
	seenIDs := make(map[harness.PortableID]bool, len(skills))
	for _, skill := range skills {
		if !harness.ValidPortableID(string(skill.ID)) || seenIDs[skill.ID] || len(skill.Files) == 0 {
			*findings = append(*findings, skillFinding("skills/"+string(skill.ID)))
			continue
		}
		seenIDs[skill.ID] = true
		skillMD, origin, ok := validateSkillFiles(skill, findings)
		if !ok {
			continue
		}
		metadata, parsed, parseFindings := markdown.ParseSkill(skillMD, origin)
		entries := diagnostic.Errors(parseFindings)
		if parsed {
			entries = append(entries, diagnostic.Errors(skilldomain.CheckMetadata(metadata, origin))...)
		}
		if len(entries) > 0 {
			*findings = append(*findings, entries...)
			continue
		}
		for _, file := range skill.Files {
			files = append(files, builtFile{
				path:       skillsPrefix + string(skill.ID) + "/" + file.Path,
				origin:     string(file.OriginPath),
				data:       append([]byte(nil), file.Content...),
				executable: file.Executable,
				markdown:   strings.HasSuffix(file.Path, markdownExt),
			})
		}
	}
	return files
}

func validateSkillFiles(
	skill synchronize.SkillView,
	findings *[]diagnostic.Diagnostic,
) ([]byte, string, bool) {
	seen := make(map[string]bool, len(skill.Files))
	var skillMD []byte
	skillOrigin := ""
	for _, file := range skill.Files {
		if !skilldomain.ValidResourcePath(file.Path) || seen[strings.ToLower(file.Path)] {
			*findings = append(*findings, skillFinding("skills/"+string(skill.ID)+"/"+file.Path))
			return nil, "", false
		}
		seen[strings.ToLower(file.Path)] = true
		if file.Path == skillFileName {
			skillMD = file.Content
			skillOrigin = string(file.OriginPath)
		}
	}
	if skillMD == nil {
		*findings = append(*findings, skillFinding("skills/"+string(skill.ID)+"/"+skillFileName))
		return nil, "", false
	}
	if skillOrigin == "" {
		skillOrigin = "skills/" + string(skill.ID) + "/" + skillFileName
	}
	return skillMD, skillOrigin, true
}

func markdownBudgetFindings(policy harness.MarkdownPolicy, files []builtFile) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	for _, file := range files {
		if !file.markdown {
			continue
		}
		findings = append(findings, harness.MarkdownBudgetFindings(policy, file.origin, file.data)...)
	}
	return findings
}

func outputFinding(path string) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeInvalidOutput, path, diagnostic.Position{}, messageInvalidOutput, fixFixOutput,
	)
}

func agentFinding(path string) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeInvalidAgent, path, diagnostic.Position{}, messageInvalidAgent, fixFixAgent,
	)
}

func skillFinding(path string) diagnostic.Diagnostic {
	return diagnostic.NewError(
		codeInvalidSkill, path, diagnostic.Position{}, messageInvalidSkill, fixFixSkill,
	)
}
