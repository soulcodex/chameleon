package filesystem

import (
	"strings"

	markdownadapter "github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	codeSkillPayloadCase     = "skill.resource_case_collision"
	messageSkillPayloadCase  = "Skill payload contains paths that collide by case."
	fixSkillPayloadCase      = "Rename payload resources so every path prefix is distinct ignoring case."
	skillMarkdownExtension   = ".md"
	skillSKILLMarkdownName   = skilldomain.SkillFileName
	skillHiddenSegmentPrefix = "."
)

type payloadContentResult struct {
	Digest          string
	DigestAvailable bool
	Findings        []diagnostic.Diagnostic
	Generic         []rawMarkdown
}

func inspectPayloadContent(files []skilldomain.PayloadFile, harnessBase string, policy harness.MarkdownPolicy, digestAllowed bool, existing []diagnostic.Diagnostic) (payloadContentResult, error) {
	result := payloadContentResult{
		Findings: make([]diagnostic.Diagnostic, 0),
		Generic:  make([]rawMarkdown, 0),
	}
	var skillData []byte
	skillPresent := false
	for _, file := range files {
		harnessPath := harnessBase + "/" + file.Path
		if strings.HasSuffix(file.Path, skillMarkdownExtension) {
			result.Findings = append(result.Findings, harness.MarkdownBudgetFindings(policy, harnessPath, file.Content)...)
			if !payloadPathHidden(file.Path) {
				result.Generic = append(result.Generic, rawMarkdown{Path: harnessPath, Raw: file.Content})
			}
		}
		if file.Path == skillSKILLMarkdownName {
			skillData = file.Content
			skillPresent = true
		}
	}
	if digestAllowed {
		digest, err := skilldomain.PayloadSHA256(files)
		if err != nil {
			return payloadContentResult{}, err
		}
		result.Digest = digest
		result.DigestAvailable = true
	}
	skillMDPath := harnessBase + "/" + skillSKILLMarkdownName
	if !skillPresent {
		if !hasFindingAtPath(existing, skillMDPath) {
			result.Findings = append(result.Findings, diagnostic.NewError(
				codeSkillMetadataMissing, skillMDPath, diagnostic.Position{}, messageSkillMetadataMissing, fixSkillMetadataMissing,
			))
		}
		return result, nil
	}
	metadata, ok, findings := markdownadapter.ParseSkill(skillData, skillMDPath)
	if !ok {
		result.Findings = append(result.Findings, findings...)
		return result, nil
	}
	result.Findings = append(result.Findings, findings...)
	result.Findings = append(result.Findings, skilldomain.CheckMetadata(metadata, skillMDPath)...)
	return result, nil
}

func hasFindingAtPath(findings []diagnostic.Diagnostic, path string) bool {
	for _, finding := range findings {
		if finding.Path == path {
			return true
		}
	}
	return false
}

func payloadPathHidden(path string) bool {
	for _, segment := range strings.Split(path, "/") {
		if strings.HasPrefix(segment, skillHiddenSegmentPrefix) {
			return true
		}
	}
	return false
}

func validatePayloadPaths(files []skilldomain.PayloadFile, harnessBase string) ([]diagnostic.Diagnostic, bool) {
	findings := make([]diagnostic.Diagnostic, 0)
	valid := true
	seen := make(map[string]payloadPathOwner, len(files))
	for _, file := range files {
		harnessPath := harnessBase + "/" + file.Path
		if !skilldomain.ValidResourcePath(file.Path) {
			findings = append(findings, diagnostic.NewError(
				codeSkillResourcePath, harnessBase, diagnostic.Position{}, messageSkillResourcePath, fixSkillPayload,
			))
			valid = false
			continue
		}
		segments := strings.Split(file.Path, "/")
		for index := 1; index <= len(segments); index++ {
			prefix := strings.Join(segments[:index], "/")
			directory := index < len(segments)
			if finding := recordPayloadPath(seen, prefix, directory, harnessPath); finding != nil {
				findings = append(findings, *finding)
				valid = false
			}
		}
	}
	return findings, valid
}

type payloadPathOwner struct {
	exact     string
	directory bool
}

func recordPayloadPath(seen map[string]payloadPathOwner, path string, directory bool, harnessPath string) *diagnostic.Diagnostic {
	key := strings.ToLower(path)
	if previous, exists := seen[key]; exists {
		if previous.exact != path || previous.directory != directory {
			finding := diagnostic.NewError(
				codeSkillPayloadCase, harnessPath, diagnostic.Position{}, messageSkillPayloadCase, fixSkillPayloadCase,
			)
			return &finding
		}
		if !directory {
			finding := diagnostic.NewError(
				codeSkillResourcePath, harnessPath, diagnostic.Position{}, messageSkillResourcePath, fixSkillPayload,
			)
			return &finding
		}
		return nil
	}
	seen[key] = payloadPathOwner{exact: path, directory: directory}
	return nil
}
