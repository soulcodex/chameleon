package filesystem

import (
	"os"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func (l *loader) loadSkills() error {
	skills := l.snapshot.Manifest.Locations.Skills
	root, state, err := l.openCategory(skills.Folder)
	if err != nil {
		return err
	}
	if root != nil {
		defer func() { _ = root.Close() }()
	}
	if state == categoryInvalid {
		return nil
	}
	scopeRoots := make(map[harness.PortableID]*os.Root)
	scopeStates := make(map[harness.PortableID]categoryState)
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
			scopeStates[scopeID] = scopeState
			if scopeRoot != nil {
				scopeRoots[scopeID] = scopeRoot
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
		if state == categoryAbsent || scopeStates[entry.Scope] == categoryAbsent {
			l.addError(codeResourceMissing, baseHarness, messageMissing, fixMissing)
			continue
		}
		if state == categoryInvalid || scopeStates[entry.Scope] == categoryInvalid {
			continue
		}
		scopeRoot := scopeRoots[entry.Scope]
		if scopeRoot == nil {
			continue
		}
		if err := l.loadSkillSource(scopeRoot, entry.Source.Path, baseHarness, seen); err != nil {
			return err
		}
	}
	return nil
}

func (l *loader) loadSkillSource(scopeRoot *os.Root, sourcePath harness.RelativePath, baseHarness string, seen map[string]bool) error {
	info, outcome, err := statContained(scopeRoot, string(sourcePath))
	if outcome != outcomeOK {
		if outcome == outcomeFatal {
			return err
		}
		return l.recordOutcome(outcome, baseHarness, err)
	}
	if info.IsDir() {
		return l.walkSkillDirectory(scopeRoot, string(sourcePath), baseHarness, seen)
	}
	if !info.Mode().IsRegular() {
		l.addError(codeResourceType, baseHarness, messageNotRegular, fixNotRegular)
		return nil
	}
	if !strings.HasSuffix(string(sourcePath), ".md") {
		return nil
	}
	data, outcome, err := readContained(scopeRoot, string(sourcePath))
	if outcome != outcomeOK {
		if outcome == outcomeFatal {
			return err
		}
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
		isMarkdown := strings.HasSuffix(name, ".md")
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
			l.addError(codeResourceType, childHarness, messageNotRegular, fixNotRegular)
		}
	}
	return nil
}

func (l *loader) readSkillMarkdown(scopeRoot *os.Root, childRel, childHarness string, seen map[string]bool) error {
	data, outcome, err := readContained(scopeRoot, childRel)
	if outcome != outcomeOK {
		if outcome == outcomeFatal {
			return err
		}
		return l.recordOutcome(outcome, childHarness, err)
	}
	return l.addSkillMarkdown(childHarness, data, seen)
}

func (l *loader) addSkillMarkdown(path string, data []byte, seen map[string]bool) error {
	if seen[path] {
		return nil
	}
	seen[path] = true
	document, findings := markdown.Parse(data, path)
	l.snapshot.Findings = append(l.snapshot.Findings, findings...)
	l.snapshot.Resources = append(l.snapshot.Resources, check.Resource{
		Kind:     check.ResourceSkillMarkdown,
		Path:     path,
		Raw:      data,
		Document: &document,
	})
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
