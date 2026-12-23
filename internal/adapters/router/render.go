// Package router renders lazy-routing tables and owned AGENTS sections.
package router

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/harness"
	domainrouting "github.com/soulcodex/chameleon/internal/domain/routing"
)

const (
	routerHeading          = "# Chameleon Router"
	routerIntro            = "Load only the guidance that applies to the current task. Paths are relative to the harness root."
	nativeHarnessRootIntro = "Native copied harness root: "
	tableHeader            = "| Path | Description | When | Unless |"
	tableRule              = "| --- | --- | --- | --- |"
	noneCell               = "none"
	missingAgentsHeading   = "# AGENTS"
)

// Renderer implements lazy-router rendering and AGENTS section ownership formatting.
type Renderer struct{}

// New constructs the routing renderer.
func New() Renderer {
	return Renderer{}
}

// LineEnding selects the dominant line ending of existing content or LF.
func (Renderer) LineEnding(existing []byte) string {
	crlf := bytes.Count(existing, []byte("\r\n"))
	lf := bytes.Count(existing, []byte("\n")) - crlf
	if crlf > lf {
		return "\r\n"
	}
	return "\n"
}

// RenderRouterFile renders the complete ROUTER.md document.
func (Renderer) RenderRouterFile(plan domainrouting.Plan, eol string) []byte {
	eol = normalizedEOL(eol)
	lines := []string{routerHeading, "", routerIntro, ""}
	lines = append(lines, renderTableLines(plan)...)
	return []byte(strings.Join(lines, eol) + eol)
}

// RenderAgents renders minimal or updated AGENTS content preserving outside bytes.
func (Renderer) RenderAgents(existing []byte, missing bool, mode harness.RouterMode, plan domainrouting.Plan, eol string) []byte {
	eol = normalizedEOL(eol)
	sectionLines := renderSectionLines(mode, plan, eol)
	block := strings.Join(sectionLines, eol)
	if missing {
		return []byte(missingAgentsHeading + eol + eol + block + eol)
	}
	lines := scanLines(existing)
	startIndex, endIndex, present := locateSection(lines)
	if present {
		prefix := existing[:lines[startIndex].start]
		suffix := existing[lines[endIndex].contentEnd:]
		result := make([]byte, 0, len(prefix)+len(block)+len(suffix))
		result = append(result, prefix...)
		result = append(result, block...)
		result = append(result, suffix...)
		return result
	}
	result := append([]byte(nil), existing...)
	if len(result) > 0 && !endsWithLineTerminator(result) {
		result = append(result, eol...)
	}
	result = append(result, block...)
	result = append(result, eol...)
	return result
}

// BindNativeHarnessRoot defines the copied harness root inside one managed routing section.
func (Renderer) BindNativeHarnessRoot(existing []byte, harnessRoot string) ([]byte, bool) {
	if harnessRoot == "" {
		return nil, false
	}
	section, ok := parseSection(existing)
	if !ok || !section.Present {
		return nil, false
	}
	lines := scanLines(existing)
	startIndex, _, present := locateSection(lines)
	if !present || startIndex+1 >= len(lines) {
		return nil, false
	}
	lineStart := lines[startIndex+1].start
	newline := existing[lines[startIndex].contentEnd:lineStart]
	if len(newline) == 0 {
		return nil, false
	}
	definition := []byte(nativeHarnessRootIntro + "`" + harnessRoot + "`.")
	result := make([]byte, 0, len(existing)+len(newline)+len(definition))
	result = append(result, existing[:lineStart]...)
	result = append(result, definition...)
	result = append(result, newline...)
	result = append(result, existing[lineStart:]...)
	return result, true
}

func renderSectionLines(mode harness.RouterMode, plan domainrouting.Plan, eol string) []string {
	if mode == harness.RouterInline {
		tableLines := renderTableLines(plan)
		tableData := []byte(strings.Join(tableLines, eol) + eol)
		lines := []string{startMarker, routerIntro, ""}
		lines = append(lines, tableLines...)
		lines = append(lines, modeLine(mode), digestLine(sha256Hex(tableData)), endMarker)
		return lines
	}
	digest := sha256Hex(resolveRouterFile(plan, eol))
	return []string{
		startMarker,
		"Read [ROUTER.md](ROUTER.md) from the harness root and load only guidance that applies to the current task.",
		modeLine(harness.RouterFile),
		digestLine(digest),
		endMarker,
	}
}

func resolveRouterFile(plan domainrouting.Plan, eol string) []byte {
	return Renderer{}.RenderRouterFile(plan, eol)
}

func renderTableLines(plan domainrouting.Plan) []string {
	lines := []string{tableHeader, tableRule}
	for _, entry := range plan.Entries {
		path := string(entry.Path)
		link := "[" + path + "](" + path + ")"
		when := joinCells(entry.When)
		unless := noneCell
		if len(entry.Unless) > 0 {
			unless = joinCells(entry.Unless)
		}
		lines = append(lines, "| "+link+" | "+escapeCell(entry.Description)+" | "+when+" | "+unless+" |")
	}
	return lines
}

func joinCells(values []string) string {
	parts := make([]string, 0, len(values))
	for _, value := range values {
		parts = append(parts, escapeCell(value))
	}
	return strings.Join(parts, ", ")
}

func escapeCell(value string) string {
	normalized := strings.Join(strings.Fields(value), " ")
	normalized = strings.ReplaceAll(normalized, `\`, `\\`)
	normalized = strings.ReplaceAll(normalized, "|", `\|`)
	return normalized
}

func normalizedEOL(eol string) string {
	if eol == "" {
		return "\n"
	}
	return eol
}

func endsWithLineTerminator(data []byte) bool {
	if len(data) == 0 {
		return false
	}
	last := data[len(data)-1]
	return last == '\n' || last == '\r'
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
