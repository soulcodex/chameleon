package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	mcpdomain "github.com/soulcodex/chameleon/internal/domain/mcp"
)

const (
	mcpListHeader  = "ID\tTRANSPORT\tENABLED"
	mcpListPadding = 2
)

type mcpSummaryJSON struct {
	ID        string `json:"id"`
	Transport string `json:"transport"`
	Enabled   bool   `json:"enabled"`
}

// WriteMCPList renders safe ordered MCP summaries in text or JSON.
func (r Renderer) WriteMCPList(summaries []mcpdomain.Summary, format Format) error {
	var payload string
	var err error
	switch format {
	case FormatText:
		payload, err = renderMCPListText(summaries)
	case FormatJSON:
		payload, err = renderMCPListJSON(summaries)
	default:
		return errors.New(errFormat)
	}
	if err != nil {
		return fmt.Errorf(errEncodeReport, err)
	}
	if _, err := io.WriteString(r.out, payload); err != nil {
		return fmt.Errorf(errWriteReport, err)
	}
	return nil
}

func renderMCPListText(summaries []mcpdomain.Summary) (string, error) {
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 0, mcpListPadding, ' ', 0)
	if _, err := fmt.Fprintln(writer, mcpListHeader); err != nil {
		return "", err
	}
	for _, summary := range summaries {
		if _, err := fmt.Fprintf(writer, "%s\t%s\t%t\n", summary.ID, summary.Transport, summary.Enabled); err != nil {
			return "", err
		}
	}
	if err := writer.Flush(); err != nil {
		return "", err
	}
	return builder.String(), nil
}

func renderMCPListJSON(summaries []mcpdomain.Summary) (string, error) {
	items := make([]mcpSummaryJSON, 0, len(summaries))
	for _, summary := range summaries {
		items = append(items, mcpSummaryJSON{
			ID:        string(summary.ID),
			Transport: string(summary.Transport),
			Enabled:   summary.Enabled,
		})
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(items); err != nil {
		return "", err
	}
	return buffer.String(), nil
}
