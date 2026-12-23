package harness

import "strconv"

// LineLimit distinguishes omission, explicit null and a positive ceiling.
type LineLimit struct {
	Present bool
	Null    bool
	Value   int
}

// MarkdownPolicy is the resolved harness Markdown line-ceiling policy.
type MarkdownPolicy struct {
	Limit     LineLimit
	Overrides map[RelativePath]int
}

// ParsePositiveInteger parses a YAML-core integer token for a positive limit.
func ParsePositiveInteger(raw string) (int, bool) {
	if raw == "" {
		return 0, false
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, false
		}
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value <= 0 {
		return 0, false
	}
	return value, true
}

// LimitFor returns the effective ceiling and whether Markdown ceilings are enabled.
func (p MarkdownPolicy) LimitFor(rel RelativePath) (int, bool) {
	if p.Limit.Present && p.Limit.Null {
		return 0, false
	}
	limit := DefaultMarkdownMaxLines
	if p.Limit.Present {
		limit = p.Limit.Value
	}
	if override, ok := p.Overrides[rel]; ok {
		limit = override
	}
	return limit, true
}

// CountPhysicalLines counts physical lines with CRLF as one terminator and no
// phantom line for a final newline.
func CountPhysicalLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	lines := 0
	endedWithTerminator := false
	for i := 0; i < len(data); i++ {
		switch data[i] {
		case '\n':
			lines++
			endedWithTerminator = true
		case '\r':
			lines++
			endedWithTerminator = true
			if i+1 < len(data) && data[i+1] == '\n' {
				i++
			}
		default:
			endedWithTerminator = false
		}
	}
	if !endedWithTerminator {
		lines++
	}
	return lines
}
