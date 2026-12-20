package opencode

import (
	"bytes"
	"context"
	"errors"
	"github.com/soulcodex/chameleon/internal/application/source"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	yamlv4 "go.yaml.in/yaml/v4"
)

const maxAgentAliasDepth = 64

type occurrence struct {
	id   string
	path string
}

func ignoredOpenCodeDirectory(name string) bool {
	switch name {
	case "node_modules", ".git", ".venv", "venv", "__pycache__":
		return true
	default:
		return false
	}
}

func followedInfo(reader source.RootReader, rel string) (source.FileInfo, error) {
	info, err := reader.Lstat(rel)
	if err != nil {
		return source.FileInfo{}, err
	}
	if !info.Exists || !info.IsSymlink {
		return info, nil
	}
	return reader.Stat(rel)
}

type agentScanner struct {
	ctx         context.Context
	reader      source.RootReader
	occurrences []occurrence
	findings    []diagnostic.Diagnostic
}

func scanAgentOccurrences(ctx context.Context, reader source.RootReader) ([]occurrence, []diagnostic.Diagnostic, error) {
	scanner := agentScanner{ctx: ctx, reader: reader, occurrences: make([]occurrence, 0), findings: make([]diagnostic.Diagnostic, 0)}
	for _, root := range []string{"agent", "agents"} {
		if err := scanner.scanRecursive(root, 0); err != nil {
			return nil, nil, err
		}
	}
	for _, root := range []string{"mode", "modes"} {
		if err := scanner.scanFlat(root); err != nil {
			return nil, nil, err
		}
	}
	return scanner.occurrences, scanner.findings, nil
}

func (s *agentScanner) scanRecursive(rel string, depth int) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	if depth > maxAgentAliasDepth {
		return nil
	}
	info, err := followedInfo(s.reader, rel)
	if err != nil {
		if errors.Is(err, source.ErrPathEscape) {
			s.findings = append(s.findings, targetError(
				codePathConflict, rel, messagePathConflict, fixPathConflict,
			))
			return nil
		}
		if errors.Is(err, source.ErrNotFound) {
			return nil
		}
		return err
	}
	if !info.Exists || !info.IsDir {
		return nil
	}
	return s.walkAgentDir(rel, depth)
}

func (s *agentScanner) walkAgentDir(rel string, depth int) error {
	names, err := s.reader.ReadDir(rel)
	if err != nil {
		if errors.Is(err, source.ErrPathEscape) {
			s.findings = append(s.findings, targetError(
				codePathConflict, rel, messagePathConflict, fixPathConflict,
			))
			return nil
		}
		if errors.Is(err, source.ErrNotFound) || errors.Is(err, source.ErrNotDirectory) {
			return nil
		}
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		if err := s.ctx.Err(); err != nil {
			return err
		}
		if ignoredOpenCodeDirectory(name) {
			continue
		}
		child := rel + "/" + name
		info, err := followedInfo(s.reader, child)
		if err != nil {
			if errors.Is(err, source.ErrPathEscape) {
				s.findings = append(s.findings, targetError(
					codePathConflict, child, messagePathConflict, fixPathConflict,
				))
				continue
			}
			if errors.Is(err, source.ErrNotFound) {
				continue
			}
			return err
		}
		if !info.Exists {
			continue
		}
		if info.IsDir {
			if err := s.walkAgentDir(child, depth+1); err != nil {
				return err
			}
			continue
		}
		if info.IsRegular && strings.HasSuffix(name, agentMarkdownExt) {
			if err := s.addAgent(child); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *agentScanner) scanFlat(root string) error {
	if err := s.ctx.Err(); err != nil {
		return err
	}
	info, err := followedInfo(s.reader, root)
	if err != nil {
		if errors.Is(err, source.ErrPathEscape) {
			s.findings = append(s.findings, targetError(
				codePathConflict, root, messagePathConflict, fixPathConflict,
			))
			return nil
		}
		if errors.Is(err, source.ErrNotFound) {
			return nil
		}
		return err
	}
	if !info.Exists || !info.IsDir {
		return nil
	}
	names, err := s.reader.ReadDir(root)
	if err != nil {
		if errors.Is(err, source.ErrPathEscape) {
			s.findings = append(s.findings, targetError(
				codePathConflict, root, messagePathConflict, fixPathConflict,
			))
			return nil
		}
		if errors.Is(err, source.ErrNotFound) || errors.Is(err, source.ErrNotDirectory) {
			return nil
		}
		return err
	}
	sort.Strings(names)
	for _, name := range names {
		if !strings.HasSuffix(name, agentMarkdownExt) {
			continue
		}
		child := root + "/" + name
		childInfo, err := followedInfo(s.reader, child)
		if err != nil {
			if errors.Is(err, source.ErrPathEscape) {
				s.findings = append(s.findings, targetError(
					codePathConflict, child, messagePathConflict, fixPathConflict,
				))
				continue
			}
			if errors.Is(err, source.ErrNotFound) {
				continue
			}
			return err
		}
		if childInfo.Exists && childInfo.IsRegular {
			if err := s.addAgent(child); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *agentScanner) addAgent(rel string) error {
	data, err := s.reader.ReadFile(rel)
	if err != nil {
		if errors.Is(err, source.ErrPathEscape) || errors.Is(err, source.ErrNotRegular) {
			s.findings = append(s.findings, targetError(
				codePathConflict, rel, messagePathConflict, fixPathConflict,
			))
			return nil
		}
		if errors.Is(err, source.ErrNotFound) {
			return nil
		}
		return err
	}
	id, ok := explicitAgentName(data)
	if !ok {
		id = fallbackAgentID(rel)
	}
	s.occurrences = append(s.occurrences, occurrence{id: id, path: rel})
	return nil
}

func fallbackAgentID(rel string) string {
	if slash := strings.IndexByte(rel, '/'); slash >= 0 {
		rel = rel[slash+1:]
	}
	return strings.TrimSuffix(rel, agentMarkdownExt)
}

func explicitAgentName(content []byte) (string, bool) {
	header, ok := markdownFrontmatter(content)
	if !ok {
		return "", false
	}
	var document yamlv4.Node
	if err := yamlv4.Unmarshal(header, &document); err != nil {
		return "", false
	}
	root := &document
	if root.Kind == yamlv4.DocumentNode && len(root.Content) > 0 {
		root = root.Content[0]
	}
	if root.Kind != yamlv4.MappingNode {
		return "", false
	}
	for index := 0; index+1 < len(root.Content); index += 2 {
		key := root.Content[index]
		value := root.Content[index+1]
		if key.Kind != yamlv4.ScalarNode || key.Value != "name" {
			continue
		}
		if value.Kind == yamlv4.ScalarNode &&
			(value.Tag == "" || value.Tag == "!!str" || strings.HasSuffix(value.Tag, ":str")) {
			return value.Value, true
		}
		return "", false
	}
	return "", false
}

func markdownFrontmatter(content []byte) ([]byte, bool) {
	var prefix string
	switch {
	case bytes.HasPrefix(content, []byte(frontmatterDelimiter)):
		prefix = frontmatterDelimiter
	case bytes.HasPrefix(content, []byte(frontmatterDelimiterCRLF)):
		prefix = frontmatterDelimiterCRLF
	default:
		return nil, false
	}
	start := len(prefix)
	offset := start
	for offset <= len(content) {
		lineEnd := bytes.IndexByte(content[offset:], '\n')
		end := len(content)
		if lineEnd >= 0 {
			end = offset + lineEnd
		}
		line := strings.TrimSuffix(string(content[offset:end]), "\r")
		if line == "---" || line == "..." {
			return content[start:offset], true
		}
		if lineEnd < 0 {
			break
		}
		offset = end + 1
	}
	return nil, false
}
