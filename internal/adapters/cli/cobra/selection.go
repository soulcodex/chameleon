package cobra

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

const maxSelectionInputBytes = 4096

var (
	errSelectionCanceled = errors.New("skill selection canceled")
	errSelectionInput    = errors.New("skill selection input is invalid or too long")
)

func (c *CLI) terminalInput() bool {
	if c.stdin == nil {
		return false
	}
	file, ok := c.stdin.(*os.File)
	if !ok || file == nil {
		return false
	}
	return isTerminalFile(file)
}

func (c *CLI) selectCandidates(candidates []string) ([]string, error) {
	return promptCandidateSelection(c.stdin, c.stdout, candidates)
}

func promptCandidateSelection(input io.Reader, output io.Writer, candidates []string) ([]string, error) {
	if input == nil {
		return nil, errSelectionInput
	}
	var prompt strings.Builder
	prompt.WriteString("Multiple skills were found:\n")
	for index, candidate := range candidates {
		fmt.Fprintf(&prompt, "  %d. %s\n", index+1, candidate)
	}
	prompt.WriteString("Select one or more numbers, all, or cancel: ")
	if _, err := io.WriteString(output, prompt.String()); err != nil {
		return nil, err
	}
	line, err := readSelectionLine(bufio.NewReader(input))
	if err != nil {
		return nil, err
	}
	return parseSelectionLine(line, candidates)
}

func readSelectionLine(reader *bufio.Reader) (string, error) {
	line := make([]byte, 0)
	for {
		character, err := reader.ReadByte()
		if err != nil {
			if errors.Is(err, io.EOF) {
				return "", errSelectionCanceled
			}
			return "", err
		}
		if character == '\n' {
			return string(line), nil
		}
		if len(line) >= maxSelectionInputBytes {
			return "", errSelectionInput
		}
		line = append(line, character)
	}
}

func parseSelectionLine(line string, candidates []string) ([]string, error) {
	normalized := strings.ToLower(strings.TrimSpace(line))
	if normalized == "" {
		return nil, errSelectionInput
	}
	if normalized == "cancel" {
		return nil, errSelectionCanceled
	}
	if normalized == "all" {
		return append([]string(nil), candidates...), nil
	}
	tokens := strings.FieldsFunc(normalized, func(character rune) bool {
		return character == ',' || character == ' ' || character == '\t'
	})
	if len(tokens) == 0 {
		return nil, errSelectionInput
	}
	seen := make(map[int]bool, len(tokens))
	selected := make([]string, 0, len(tokens))
	for _, token := range tokens {
		index, err := strconv.Atoi(token)
		if err != nil || index < 1 || index > len(candidates) {
			return nil, errSelectionInput
		}
		if seen[index] {
			continue
		}
		seen[index] = true
		selected = append(selected, candidates[index-1])
	}
	return selected, nil
}
