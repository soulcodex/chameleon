package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

type conflictJSON struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
}

type actionJSON struct {
	Kind string `json:"kind"`
	Path string `json:"path"`
}

type initReportJSON struct {
	DryRun    bool           `json:"dry_run"`
	Conflicts []conflictJSON `json:"conflicts"`
	Proposed  []actionJSON   `json:"proposed"`
	Committed []actionJSON   `json:"committed"`
	Failed    []actionJSON   `json:"failed"`
	Remaining []actionJSON   `json:"remaining"`
}

// WriteInitReport renders an init or routing mutation report in the requested format.
func (r Renderer) WriteInitReport(report initialize.Report, format Format) error {
	var payload string
	var err error
	switch format {
	case FormatText:
		payload = renderInitText(report)
	case FormatJSON:
		payload, err = renderInitJSON(report)
		if err != nil {
			return fmt.Errorf("encode report: %w", err)
		}
	default:
		return errors.New(errFormat)
	}
	if _, err := io.WriteString(r.out, payload); err != nil {
		return fmt.Errorf(errWriteReport, err)
	}
	return nil
}

func renderInitText(report initialize.Report) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Dry run: %t\n", report.DryRun)
	writeConflictSection(&builder, "Conflicts", report.Conflicts)
	writeActionSection(&builder, "Proposed", report.Proposed)
	writeActionSection(&builder, "Committed", report.Committed)
	writeActionSection(&builder, "Failed", report.Failed)
	writeActionSection(&builder, "Remaining", report.Remaining)
	return builder.String()
}

func writeConflictSection(builder *strings.Builder, title string, conflicts []diagnostic.Diagnostic) {
	fmt.Fprintf(builder, reportSectionFormat, title, len(conflicts))
	if len(conflicts) == 0 {
		builder.WriteString(reportEmptyLine)
		return
	}
	for _, finding := range conflicts {
		fmt.Fprintf(builder, "  - [%s] %s: %s\n", finding.Code, finding.Path, finding.Message)
		fmt.Fprintf(builder, "    Fix: %s\n", finding.Fix)
	}
}

func writeActionSection(builder *strings.Builder, title string, actions []change.Summary) {
	fmt.Fprintf(builder, reportSectionFormat, title, len(actions))
	if len(actions) == 0 {
		builder.WriteString(reportEmptyLine)
		return
	}
	for _, action := range actions {
		fmt.Fprintf(builder, "  - %s %s\n", action.Kind, action.Path)
	}
}

func renderInitJSON(report initialize.Report) (string, error) {
	payload := initReportJSON{
		DryRun:    report.DryRun,
		Conflicts: conflictsJSON(report.Conflicts),
		Proposed:  actionsJSON(report.Proposed),
		Committed: actionsJSON(report.Committed),
		Failed:    actionsJSON(report.Failed),
		Remaining: actionsJSON(report.Remaining),
	}
	var buffer bytes.Buffer
	encoder := json.NewEncoder(&buffer)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(payload); err != nil {
		return "", err
	}
	return buffer.String(), nil
}

func conflictsJSON(conflicts []diagnostic.Diagnostic) []conflictJSON {
	result := make([]conflictJSON, 0, len(conflicts))
	for _, finding := range conflicts {
		result = append(result, conflictJSON{
			Code:    finding.Code,
			Path:    finding.Path,
			Message: finding.Message,
			Fix:     finding.Fix,
		})
	}
	return result
}

func actionsJSON(actions []change.Summary) []actionJSON {
	result := make([]actionJSON, 0, len(actions))
	for _, action := range actions {
		result = append(result, actionJSON{Kind: string(action.Kind), Path: action.Path})
	}
	return result
}
