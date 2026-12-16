// Package markdown adapts exact OKF frontmatter framing and metadata parsing.
package markdown

import (
	"bytes"
	"unicode/utf8"

	yamlv4 "go.yaml.in/yaml/v4"

	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
)

const (
	delimiter            = "---"
	frontmatterLineShift = 1
	crlfWidth            = 2
	codeUnclosed         = "okf.frontmatter_unclosed"
	codeMappingRequired  = "okf.frontmatter_mapping_required"
	codeInvalidUTF8      = "markdown.invalid_utf8"
	codeMetadataType     = "okf.metadata_type"
	messageUnclosed      = "Frontmatter opening delimiter has no closing delimiter line."
	messageMapping       = "Frontmatter must parse as a YAML mapping."
	messageInvalidUTF8   = "Markdown source is not valid UTF-8."
	fixFrontmatter       = "Use exact --- delimiter lines and a YAML 1.2 core mapping."
	fixUTF8              = "Save the Markdown source as valid UTF-8."
)

// Parse frames exact OKF frontmatter and interprets selected metadata.
func Parse(data []byte, path string) (check.Document, []diagnostic.Diagnostic) {
	document := check.Document{
		Body: data,
		Metadata: guidance.Metadata{
			Status: guidance.StatusStable,
		},
	}
	if !utf8.Valid(data) {
		return document, []diagnostic.Diagnostic{diagnostic.NewError(
			codeInvalidUTF8, path, diagnostic.Position{}, messageInvalidUTF8, fixUTF8,
		)}
	}
	frontmatter, body, hasFrontmatter, closed := scanFrontmatter(data)
	document.HasFrontmatter = hasFrontmatter
	document.Body = body
	if !hasFrontmatter {
		document.ParseOK = true
		return document, nil
	}
	document.RawFrontmatter = frontmatter
	document.Metadata.HasFrontmatter = true
	if !closed {
		return document, []diagnostic.Diagnostic{diagnostic.NewError(
			codeUnclosed, path, diagnostic.Position{Line: 1, Column: 1}, messageUnclosed, fixFrontmatter,
		)}
	}
	node, findings := yaml.Parse(frontmatter, path)
	findings = shiftFindings(findings)
	if len(findings) > 0 {
		return document, findings
	}
	root := yaml.Root(node)
	if root == nil {
		document.ParseOK = true
		return document, nil
	}
	if !yaml.IsMapping(root) {
		return document, []diagnostic.Diagnostic{diagnostic.NewError(
			codeMappingRequired, path, shiftPosition(yaml.PositionOf(root)), messageMapping, fixFrontmatter,
		)}
	}
	extractMetadata(root, path, &document.Metadata, &findings)
	document.ParseOK = true
	return document, findings
}

func scanFrontmatter(data []byte) (frontmatter, body []byte, hasFrontmatter, closed bool) {
	if len(data) < len(delimiter) {
		return nil, data, false, false
	}
	end, next := lineAt(data, 0)
	if !bytes.Equal(data[:end], []byte(delimiter)) {
		return nil, data, false, false
	}
	position := next
	for position < len(data) {
		lineEnd, lineNext := lineAt(data, position)
		if bytes.Equal(data[position:lineEnd], []byte(delimiter)) {
			return data[next:position], data[lineNext:], true, true
		}
		if lineNext == position {
			break
		}
		position = lineNext
	}
	return nil, data, true, false
}

func lineAt(data []byte, start int) (end, next int) {
	index := start
	for index < len(data) && data[index] != '\n' && data[index] != '\r' {
		index++
	}
	end = index
	if index == len(data) {
		return end, end
	}
	if data[index] == '\r' && index+1 < len(data) && data[index+1] == '\n' {
		return end, index + crlfWidth
	}
	return end, index + 1
}

func shiftFindings(findings []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	shifted := make([]diagnostic.Diagnostic, len(findings))
	for index, finding := range findings {
		if finding.Line > 0 {
			finding.Line += frontmatterLineShift
		}
		shifted[index] = finding
	}
	return shifted
}

func shiftPosition(pos diagnostic.Position) diagnostic.Position {
	if pos.Line > 0 {
		pos.Line += frontmatterLineShift
	}
	return pos
}

func extractMetadata(root *yamlv4.Node, path string, meta *guidance.Metadata, findings *[]diagnostic.Diagnostic) {
	extractType(root, path, meta, findings)
	extractStatus(root, path, meta, findings)
	extractOptionalString(root, "title", path, meta, findings, false)
	extractOptionalString(root, "description", path, meta, findings, true)
	extractID(root, meta)
	extractStringList(root, "x-chameleon-when", path, meta, findings, true)
	extractStringList(root, "x-chameleon-unless", path, meta, findings, false)
}
