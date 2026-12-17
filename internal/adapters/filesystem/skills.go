package filesystem

import (
	"os"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type skillScope struct {
	root  *os.Root
	state categoryState
}

func (l *loader) loadSkills() error {
	skills := l.snapshot.Manifest.Locations.Skills
	root, state, findings, err := openCategory(l.root, skills.Folder)
	if err != nil {
		return err
	}
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	if root != nil {
		defer func() { _ = root.Close() }()
	}
	if state == categoryInvalid {
		return nil
	}
	scopes := make(map[harness.PortableID]skillScope)
	if state == categoryPresent {
		for _, scopeID := range sortedScopes(skills.Scopes) {
			scopePath := skills.Scopes[scopeID]
			harnessScope, ok := skills.ScopeRootPath(scopeID)
			if !ok {
				continue
			}
			scopeRoot, scopeState, err := l.openScope(root, scopePath, string(harnessScope))
			if err != nil {
				return err
			}
			scopes[scopeID] = skillScope{root: scopeRoot, state: scopeState}
			if scopeRoot != nil {
				defer func(root *os.Root) { _ = root.Close() }(scopeRoot)
			}
		}
	}
	seen := make(map[string]bool)
	for _, entry := range skills.Entries {
		if entry.Source.Kind != harness.SkillSourceLocal {
			continue
		}
		if err := l.ctx.Err(); err != nil {
			return err
		}
		basePath, ok := skills.LocalSourcePath(entry)
		if !ok {
			continue
		}
		baseHarness := string(basePath)
		scope := scopes[entry.Scope]
		if state == categoryAbsent || scope.state == categoryAbsent {
			appendOutcomeFinding(&l.snapshot.Findings, outcomeMissing, baseHarness)
			continue
		}
		if scope.state == categoryInvalid || scope.root == nil {
			continue
		}
		if err := l.loadSkillSource(scope.root, entry.Source.Path, baseHarness, seen); err != nil {
			return err
		}
	}
	return nil
}

func (l *loader) loadSkillSource(scopeRoot *os.Root, sourcePath harness.RelativePath, baseHarness string, seen map[string]bool) error {
	info, outcome, err := statContained(scopeRoot, string(sourcePath))
	if outcome != outcomeOK {
		return l.recordOutcome(outcome, baseHarness, err)
	}
	if info.IsDir() {
		return l.walkSkillDirectory(scopeRoot, string(sourcePath), baseHarness, seen)
	}
	if !info.Mode().IsRegular() {
		appendOutcomeFinding(&l.snapshot.Findings, outcomeNotRegular, baseHarness)
		return nil
	}
	if !strings.HasSuffix(string(sourcePath), markdownExtension) {
		return nil
	}
	data, outcome, err := readContained(scopeRoot, string(sourcePath))
	if outcome != outcomeOK {
		return l.recordOutcome(outcome, baseHarness, err)
	}
	return l.addSkillMarkdown(baseHarness, data, seen)
}

func (l *loader) walkSkillDirectory(scopeRoot *os.Root, relDir, harnessDir string, seen map[string]bool) error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	directory, err := scopeRoot.Open(relDir)
	if err != nil {
		return safeError("open skill resource directory", err)
	}
	names, readErr := directory.Readdirnames(-1)
	_ = directory.Close()
	if readErr != nil {
		return safeError("list skill resource directory", readErr)
	}
	sort.Strings(names)
	for _, name := range names {
		if strings.HasPrefix(name, ".") {
			continue
		}
		childRel := relDir + "/" + name
		childHarness := harnessDir + "/" + name
		info, statErr := scopeRoot.Lstat(childRel)
		if statErr != nil {
			return safeError("inspect skill resource", statErr)
		}
		if info.IsDir() {
			if err := l.walkSkillDirectory(scopeRoot, childRel, childHarness, seen); err != nil {
				return err
			}
			continue
		}
		isMarkdown := strings.HasSuffix(name, markdownExtension)
		if info.Mode()&os.ModeSymlink != 0 {
			if isMarkdown {
				if err := l.readSkillMarkdown(scopeRoot, childRel, childHarness, seen); err != nil {
					return err
				}
			}
			continue
		}
		if info.Mode().IsRegular() {
			if isMarkdown {
				if err := l.readSkillMarkdown(scopeRoot, childRel, childHarness, seen); err != nil {
					return err
				}
			}
			continue
		}
		if isMarkdown {
			appendOutcomeFinding(&l.snapshot.Findings, outcomeNotRegular, childHarness)
		}
	}
	return nil
}

func (l *loader) readSkillMarkdown(scopeRoot *os.Root, childRel, childHarness string, seen map[string]bool) error {
	data, outcome, err := readContained(scopeRoot, childRel)
	if outcome != outcomeOK {
		return l.recordOutcome(outcome, childHarness, err)
	}
	return l.addSkillMarkdown(childHarness, data, seen)
}

func (l *loader) addSkillMarkdown(path string, data []byte, seen map[string]bool) error {
	if seen[path] {
		return nil
	}
	seen[path] = true
	l.addMarkdownResource(check.ResourceSkillMarkdown, path, data)
	return nil
}

func sortedScopes(scopes map[harness.PortableID]harness.RelativePath) []harness.PortableID {
	names := make([]harness.PortableID, 0, len(scopes))
	for name := range scopes {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	return names
}
