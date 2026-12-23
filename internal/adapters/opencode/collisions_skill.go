package opencode

import (
	"context"
	"errors"
	"github.com/soulcodex/chameleon/internal/application/source"
	"net/url"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/tailscale/hujson"
)

const maxSkillScanDepth = 6

type skillQueueItem struct {
	rel   string
	depth int
}

func scanImplicitSkillOccurrences(ctx context.Context, reader source.RootReader, skip skipMatcher) ([]occurrence, []diagnostic.Diagnostic, error) {
	occurrences := make([]occurrence, 0)
	findings := make([]diagnostic.Diagnostic, 0)
	for _, root := range []string{"skill", fieldSkills} {
		occs, rootFindings, err := scanSkillRoot(ctx, reader, root, root, skip)
		if err != nil {
			return nil, nil, err
		}
		occurrences = append(occurrences, occs...)
		findings = append(findings, rootFindings...)
	}
	return occurrences, findings, nil
}

func scanSkillRoot(
	ctx context.Context,
	reader source.RootReader,
	rootRel string,
	targetRoot string,
	skip skipMatcher,
) ([]occurrence, []diagnostic.Diagnostic, error) {
	queue := []skillQueueItem{{rel: rootRel, depth: 0}}
	occurrences := make([]occurrence, 0)
	findings := make([]diagnostic.Diagnostic, 0)
	for len(queue) > 0 {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		item := queue[0]
		queue = queue[1:]
		if skip.skip(item.rel) {
			continue
		}
		conflict, err := parentPathConflict(reader, item.rel)
		if err != nil {
			return nil, nil, err
		}
		if conflict {
			findings = append(findings, targetError(
				codePathConflict, item.rel, messagePathConflict, fixPathConflict,
			))
			continue
		}
		rootInfo, err := reader.Lstat(item.rel)
		if err != nil {
			if errors.Is(err, source.ErrPathEscape) {
				findings = append(findings, targetError(
					codePathConflict, item.rel, messagePathConflict, fixPathConflict,
				))
				continue
			}
			if errors.Is(err, source.ErrNotFound) {
				continue
			}
			return nil, nil, err
		}
		if !rootInfo.Exists {
			continue
		}
		if rootInfo.IsSymlink {
			findings = append(findings, targetError(
				codePathConflict, item.rel, messagePathConflict, fixPathConflict,
			))
			continue
		}
		if !rootInfo.IsDir {
			continue
		}
		names, err := reader.ReadDir(item.rel)
		if err != nil {
			if errors.Is(err, source.ErrPathEscape) {
				findings = append(findings, targetError(
					codePathConflict, item.rel, messagePathConflict, fixPathConflict,
				))
				continue
			}
			if errors.Is(err, source.ErrNotFound) || errors.Is(err, source.ErrNotDirectory) {
				continue
			}
			return nil, nil, err
		}
		sort.Strings(names)
		children := make([]skillChild, 0, len(names))
		for _, name := range names {
			if strings.HasPrefix(name, ".") || ignoredOpenCodeDirectory(name) {
				continue
			}
			childRel := joinRel(item.rel, name)
			if skip.skip(childRel) {
				continue
			}
			info, err := reader.Lstat(childRel)
			if err != nil {
				if errors.Is(err, source.ErrPathEscape) {
					findings = append(findings, targetError(
						codePathConflict, childRel, messagePathConflict, fixPathConflict,
					))
					continue
				}
				if errors.Is(err, source.ErrNotFound) {
					continue
				}
				return nil, nil, err
			}
			if !info.Exists {
				continue
			}
			if info.IsSymlink {
				findings = append(findings, targetError(
					codePathConflict, childRel, messagePathConflict, fixPathConflict,
				))
				continue
			}
			children = append(children, skillChild{name: name, rel: childRel, isDir: info.IsDir, isFile: info.IsRegular})
		}
		foundSkill := false
		for _, child := range children {
			if child.isFile && child.name == "SKILL.md" {
				id := skillDirectoryID(item.rel, targetRoot)
				occurrences = append(occurrences, occurrence{id: id, path: child.rel})
				foundSkill = true
				break
			}
		}
		if foundSkill {
			continue
		}
		if item.depth == 0 {
			for _, child := range children {
				if child.isFile && strings.HasSuffix(child.name, agentMarkdownExt) {
					occurrences = append(occurrences, occurrence{
						id:   strings.TrimSuffix(child.name, agentMarkdownExt),
						path: child.rel,
					})
				}
			}
		}
		if item.depth >= maxSkillScanDepth {
			continue
		}
		for _, child := range children {
			if child.isDir {
				queue = append(queue, skillQueueItem{rel: child.rel, depth: item.depth + 1})
			}
		}
	}
	return occurrences, findings, nil
}

type skillChild struct {
	name   string
	rel    string
	isDir  bool
	isFile bool
}

func joinRel(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "/" + name
}

func skillDirectoryID(rel, targetRoot string) string {
	if rel != "" {
		return path.Base(rel)
	}
	return filepath.Base(targetRoot)
}

func scanExtraSkillOccurrences(
	ctx context.Context,
	reader source.RootReader,
	targetRoot string,
	config *configFile,
	skip skipMatcher,
) ([]occurrence, bool, []diagnostic.Diagnostic, error) {
	sources, malformed := extraSkillSourceStrings(config)
	occurrences := make([]occurrence, 0)
	findings := make([]diagnostic.Diagnostic, 0)
	unvisited := malformed
	for _, source := range sources {
		if source == "" || strings.HasPrefix(source, "~/") || isHTTPURL(source) {
			unvisited = true
			continue
		}
		if !filepath.IsAbs(source) {
			unvisited = true
			continue
		}
		rel, ok := confinedSourcePath(targetRoot, source)
		if !ok {
			unvisited = true
			continue
		}
		occs, rootFindings, err := scanSkillRoot(ctx, reader, rel, targetRoot, skip)
		if err != nil {
			return nil, false, nil, err
		}
		occurrences = append(occurrences, occs...)
		findings = append(findings, rootFindings...)
	}
	return occurrences, unvisited, findings, nil
}

func extraSkillSourceStrings(config *configFile) ([]string, bool) {
	if config == nil {
		return nil, false
	}
	entry, found := config.member(fieldSkills)
	if !found {
		return nil, false
	}
	switch value := entry.value.Value.(type) {
	case *hujson.Array:
		var nonString bool
		sources := stringElements(value, &nonString)
		return sources, nonString
	case *hujson.Object:
		entries, ok := objectMemberMap(value)
		if !ok {
			return nil, true
		}
		sources := make([]string, 0)
		malformed := false
		for _, key := range []string{"paths", "urls"} {
			field, exists := entries[key]
			if !exists {
				continue
			}
			array, ok := field.value.Value.(*hujson.Array)
			if !ok {
				malformed = true
				continue
			}
			var nonString bool
			sources = append(sources, stringElements(array, &nonString)...)
			if nonString {
				malformed = true
			}
		}
		return sources, malformed
	default:
		return nil, true
	}
}

func stringElements(array *hujson.Array, nonString *bool) []string {
	sources := make([]string, 0, len(array.Elements))
	for _, element := range array.Elements {
		text, ok := literalString(element.Value)
		if !ok {
			if nonString != nil {
				*nonString = true
			}
			continue
		}
		sources = append(sources, text)
	}
	return sources
}

func isHTTPURL(source string) bool {
	parsed, err := url.Parse(source)
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}

func confinedSourcePath(targetRoot, source string) (string, bool) {
	cleaned := filepath.Clean(source)
	rel, err := filepath.Rel(filepath.Clean(targetRoot), cleaned)
	if err != nil || filepath.IsAbs(rel) || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", false
	}
	if rel == "." {
		return "", true
	}
	return filepath.ToSlash(rel), true
}
