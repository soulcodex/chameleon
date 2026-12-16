package router

import (
	"bytes"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	startMarker         = "<!-- chameleon:router:start -->"
	endMarker           = "<!-- chameleon:router:end -->"
	modePrefix          = "<!-- chameleon:router:mode: "
	modeSuffix          = " -->"
	digestPrefix        = "<!-- chameleon:router:digest: sha256:"
	digestSuffix        = " -->"
	digestHexLength     = 64
	crlfWidth           = 2
	inlineTableOffset   = 3
	inlineTableMinLines = 2
)

type sourceLine struct {
	start      int
	contentEnd int
	content    string
}

func modeLine(mode harness.RouterMode) string {
	return modePrefix + string(mode) + modeSuffix
}

func digestLine(digest string) string {
	return digestPrefix + digest + digestSuffix
}

// ParseAgentsSection detects malformed markers and extracts managed ownership metadata.
func (Renderer) ParseAgentsSection(data []byte) initialize.AgentsSection {
	section, ok := parseSection(data)
	if !ok {
		return initialize.AgentsSection{Malformed: true}
	}
	return section
}

func parseSection(data []byte) (initialize.AgentsSection, bool) {
	lines := scanLines(data)
	startExact, endExact := countExactMarkers(lines)
	startTokens := bytes.Count(data, []byte(startMarker))
	endTokens := bytes.Count(data, []byte(endMarker))
	if startTokens == 0 && endTokens == 0 && startExact == 0 && endExact == 0 {
		return initialize.AgentsSection{}, true
	}
	if startTokens != startExact || endTokens != endExact || startExact != 1 || endExact != 1 {
		return initialize.AgentsSection{}, false
	}
	startIndex, endIndex, present := locateSection(lines)
	if !present || startIndex >= endIndex {
		return initialize.AgentsSection{}, false
	}
	section := initialize.AgentsSection{Present: true}
	modeSeen := false
	digestSeen := false
	modeIndex := -1
	digestIndex := -1
	for index := startIndex + 1; index < endIndex; index++ {
		line := lines[index].content
		if strings.Contains(line, "chameleon:router:mode:") {
			if modeSeen || !strings.HasPrefix(line, modePrefix) || !strings.HasSuffix(line, modeSuffix) {
				return initialize.AgentsSection{}, false
			}
			value := strings.TrimSuffix(strings.TrimPrefix(line, modePrefix), modeSuffix)
			if value != string(harness.RouterFile) && value != string(harness.RouterInline) {
				return initialize.AgentsSection{}, false
			}
			section.Mode = harness.RouterMode(value)
			modeSeen = true
			modeIndex = index
			continue
		}
		if strings.Contains(line, "chameleon:router:digest:") {
			if digestSeen || !strings.HasPrefix(line, digestPrefix) || !strings.HasSuffix(line, digestSuffix) {
				return initialize.AgentsSection{}, false
			}
			value := strings.TrimSuffix(strings.TrimPrefix(line, digestPrefix), digestSuffix)
			if !validDigest(value) {
				return initialize.AgentsSection{}, false
			}
			section.Digest = value
			digestSeen = true
			digestIndex = index
			continue
		}
	}
	if !modeSeen || !digestSeen {
		return initialize.AgentsSection{}, false
	}
	if section.Mode == harness.RouterInline {
		if modeIndex < startIndex+inlineTableOffset+inlineTableMinLines ||
			digestIndex != modeIndex+1 || endIndex != digestIndex+1 ||
			lines[startIndex+1].content != routerIntro || lines[startIndex+2].content != "" {
			return initialize.AgentsSection{}, false
		}
		section.InlinePayload = data[lines[startIndex+inlineTableOffset].start:lines[modeIndex].start]
	}
	return section, true
}

func validDigest(value string) bool {
	if len(value) != digestHexLength {
		return false
	}
	for index := 0; index < len(value); index++ {
		ch := value[index]
		if ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' {
			continue
		}
		return false
	}
	return true
}

func countExactMarkers(lines []sourceLine) (int, int) {
	startCount := 0
	endCount := 0
	for _, line := range lines {
		switch line.content {
		case startMarker:
			startCount++
		case endMarker:
			endCount++
		}
	}
	return startCount, endCount
}

func locateSection(lines []sourceLine) (int, int, bool) {
	startIndex := -1
	endIndex := -1
	for index, line := range lines {
		if line.content == startMarker && startIndex < 0 {
			startIndex = index
		}
		if line.content == endMarker && endIndex < 0 {
			endIndex = index
		}
	}
	if startIndex < 0 || endIndex < 0 || startIndex >= endIndex {
		return -1, -1, false
	}
	return startIndex, endIndex, true
}

func scanLines(data []byte) []sourceLine {
	lines := make([]sourceLine, 0)
	for position := 0; position < len(data); {
		index := position
		for index < len(data) && data[index] != '\n' && data[index] != '\r' {
			index++
		}
		contentEnd := index
		end := index
		if index < len(data) {
			if data[index] == '\r' && index+1 < len(data) && data[index+1] == '\n' {
				end = index + crlfWidth
			} else {
				end = index + 1
			}
		}
		lines = append(lines, sourceLine{
			start:      position,
			contentEnd: contentEnd,
			content:    string(data[position:contentEnd]),
		})
		position = end
	}
	return lines
}
