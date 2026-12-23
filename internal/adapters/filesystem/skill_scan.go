package filesystem

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"sort"
	"strings"
	"syscall"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	executableMask              = 0o111
	codeSkillDirectoryLink      = "skill.resource_directory_link"
	codeSkillResourceSpecial    = "skill.resource_special"
	codeSkillResourcePath       = "skill.resource_path"
	codeSkillMetadataMissing    = "skill.metadata_missing"
	messageSkillDirectoryLink   = "Skill payload contains a symbolic link to a directory."
	messageSkillResourceSpecial = "Skill payload resource must be a regular file or a contained regular link."
	messageSkillResourcePath    = "Skill payload contains an unsupported resource path."
	messageSkillMetadataMissing = "Skill tree requires a SKILL.md file at its root."
	fixSkillPayload             = "Keep only regular files or contained regular-file links under a real skill directory."
	fixSkillMetadataMissing     = "Add a contained SKILL.md file with a name and description at the skill tree root."
)

type rawMarkdown struct {
	Path string
	Raw  []byte
}

type scannedSkillTree struct {
	Digest          string
	DigestAvailable bool
	Missing         bool
	Resources       []skilldomain.PayloadResource
	Files           []skilldomain.PayloadFile
	Findings        []diagnostic.Diagnostic
	GenericMarkdown []rawMarkdown
}

type skillTreeWalker struct {
	ctx             context.Context
	scopeRoot       *os.Root
	sourcePath      string
	harnessBase     string
	policy          harness.MarkdownPolicy
	files           []skilldomain.PayloadFile
	findings        []diagnostic.Diagnostic
	digestAvailable bool
}

func scanSkillTree(ctx context.Context, scopeRoot *os.Root, relRoot harness.RelativePath, harnessBase string, policy harness.MarkdownPolicy) (scannedSkillTree, error) {
	result := scannedSkillTree{
		Findings:        make([]diagnostic.Diagnostic, 0),
		Resources:       make([]skilldomain.PayloadResource, 0),
		GenericMarkdown: make([]rawMarkdown, 0),
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	rootOK, missing, findings, err := verifySkillRoot(scopeRoot, relRoot, harnessBase)
	if err != nil {
		return result, err
	}
	result.Missing = missing
	result.Findings = append(result.Findings, findings...)
	if !rootOK {
		return result, nil
	}
	walker := skillTreeWalker{
		ctx:             ctx,
		scopeRoot:       scopeRoot,
		sourcePath:      string(relRoot),
		harnessBase:     harnessBase,
		policy:          policy,
		files:           make([]skilldomain.PayloadFile, 0),
		findings:        result.Findings,
		digestAvailable: true,
	}
	if err := walker.walkDir("", harnessBase); err != nil {
		return result, err
	}
	content, err := inspectPayloadContent(walker.files, harnessBase, policy, walker.digestAvailable, walker.findings)
	if err != nil {
		return result, safeError("hash skill payload", err)
	}
	result.Findings = append(walker.findings, content.Findings...)
	result.GenericMarkdown = content.Generic
	result.Resources = payloadResources(walker.files)
	result.Files = payloadFiles(walker.files)
	result.Digest = content.Digest
	result.DigestAvailable = content.DigestAvailable
	return result, nil
}

func payloadFiles(files []skilldomain.PayloadFile) []skilldomain.PayloadFile {
	ordered := append([]skilldomain.PayloadFile(nil), files...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	return ordered
}

func payloadResources(files []skilldomain.PayloadFile) []skilldomain.PayloadResource {
	resources := make([]skilldomain.PayloadResource, 0, len(files))
	for _, file := range files {
		resources = append(resources, skilldomain.PayloadResource{Path: file.Path, Executable: file.Executable})
	}
	sort.Slice(resources, func(i, j int) bool { return resources[i].Path < resources[j].Path })
	return resources
}

func verifySkillRoot(scopeRoot *os.Root, relRoot harness.RelativePath, harnessBase string) (bool, bool, []diagnostic.Diagnostic, error) {
	raw := string(relRoot)
	current := ""
	for _, segment := range strings.Split(raw, "/") {
		current = joinCategoryPath(current, segment)
		info, err := scopeRoot.Lstat(current)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
				findings := make([]diagnostic.Diagnostic, 0)
				appendOutcomeFinding(&findings, outcomeMissing, harnessBase)
				return false, true, findings, nil
			}
			return false, false, nil, safeError("inspect skill source root", err)
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, outcome, err := statContained(scopeRoot, current)
			if err != nil {
				return false, false, nil, err
			}
			if outcome != outcomeOK {
				findings := make([]diagnostic.Diagnostic, 0)
				appendOutcomeFinding(&findings, outcome, harnessBase)
				return false, outcome == outcomeMissing, findings, nil
			}
			if target.IsDir() {
				return false, false, []diagnostic.Diagnostic{diagnostic.NewError(
					codeSkillDirectoryLink, harnessBase, diagnostic.Position{}, messageSkillDirectoryLink, fixSkillPayload,
				)}, nil
			}
			findings := make([]diagnostic.Diagnostic, 0)
			appendOutcomeFinding(&findings, outcomeNotRegular, harnessBase)
			return false, false, findings, nil
		}
		if !info.IsDir() {
			findings := make([]diagnostic.Diagnostic, 0)
			appendOutcomeFinding(&findings, outcomeNotRegular, harnessBase)
			return false, false, findings, nil
		}
	}
	return true, false, nil, nil
}

func (w *skillTreeWalker) walkDir(treeRel, harnessDir string) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	accessDir := w.sourcePath
	if treeRel != "" {
		accessDir = w.sourcePath + "/" + treeRel
	}
	directory, err := w.scopeRoot.Open(accessDir)
	if err != nil {
		return safeError("open skill payload directory", err)
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return safeError("list skill payload directory", readErr)
	}
	if closeErr != nil {
		return safeError("close skill payload directory", closeErr)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := w.ctx.Err(); err != nil {
			return err
		}
		if !skilldomain.ValidResourcePath(name) {
			w.findings = append(w.findings, diagnostic.NewError(
				codeSkillResourcePath, harnessDir, diagnostic.Position{}, messageSkillResourcePath, fixSkillPayload,
			))
			w.digestAvailable = false
			continue
		}
		childTreeRel := name
		if treeRel != "" {
			childTreeRel = treeRel + "/" + name
		}
		accessRel := w.sourcePath + "/" + childTreeRel
		harnessPath := harnessDir + "/" + name
		info, err := w.scopeRoot.Lstat(accessRel)
		if err != nil {
			outcome, safe := classifyPathError(err, "inspect skill payload resource")
			if outcome == outcomeFatal {
				return safe
			}
			appendOutcomeFinding(&w.findings, outcome, harnessPath)
			w.digestAvailable = false
			continue
		}
		if err := w.scanEntry(childTreeRel, accessRel, harnessPath, info); err != nil {
			return err
		}
	}
	return nil
}

func (w *skillTreeWalker) scanEntry(treePath, accessPath, harnessPath string, info fs.FileInfo) error {
	if info.Mode()&os.ModeSymlink != 0 {
		target, outcome, err := statContained(w.scopeRoot, accessPath)
		if err != nil {
			return err
		}
		if outcome != outcomeOK {
			appendOutcomeFinding(&w.findings, outcome, harnessPath)
			w.digestAvailable = false
			return nil
		}
		if target.IsDir() {
			w.findings = append(w.findings, diagnostic.NewError(
				codeSkillDirectoryLink, harnessPath, diagnostic.Position{}, messageSkillDirectoryLink, fixSkillPayload,
			))
			w.digestAvailable = false
			return nil
		}
		if !target.Mode().IsRegular() {
			w.addSpecialFinding(harnessPath)
			return nil
		}
		return w.readRegular(treePath, accessPath, harnessPath, target.Mode().Perm()&executableMask != 0)
	}
	if info.IsDir() {
		return w.walkDir(treePath, harnessPath)
	}
	if info.Mode().IsRegular() {
		return w.readRegular(treePath, accessPath, harnessPath, info.Mode().Perm()&executableMask != 0)
	}
	w.addSpecialFinding(harnessPath)
	return nil
}

func (w *skillTreeWalker) readRegular(treePath, accessPath, harnessPath string, executable bool) error {
	data, outcome, err := readContained(w.scopeRoot, accessPath)
	if err != nil {
		return err
	}
	if outcome != outcomeOK {
		appendOutcomeFinding(&w.findings, outcome, harnessPath)
		w.digestAvailable = false
		return nil
	}
	w.files = append(w.files, skilldomain.PayloadFile{Path: treePath, Content: data, Executable: executable})
	return nil
}

func (w *skillTreeWalker) addSpecialFinding(harnessPath string) {
	w.findings = append(w.findings, diagnostic.NewError(
		codeSkillResourceSpecial, harnessPath, diagnostic.Position{}, messageSkillResourceSpecial, fixSkillPayload,
	))
	w.digestAvailable = false
}
