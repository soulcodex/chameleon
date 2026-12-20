package output

import (
	"errors"
	"fmt"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

type conflictJSON struct {
	Code    string `json:"code"`
	Path    string `json:"path"`
	Message string `json:"message"`
	Fix     string `json:"fix"`
}

type actionJSON struct {
	Kind   string `json:"kind"`
	Scope  string `json:"scope,omitempty"`
	Path   string `json:"path"`
	Target string `json:"target,omitempty"`
}

type initReportJSON struct {
	DryRun    bool           `json:"dry_run"`
	Conflicts []conflictJSON `json:"conflicts"`
	Warnings  []conflictJSON `json:"warnings,omitempty"`
	Proposed  []actionJSON   `json:"proposed"`
	Committed []actionJSON   `json:"committed"`
	Failed    []actionJSON   `json:"failed"`
	Remaining []actionJSON   `json:"remaining"`
}

// WriteInitReport renders an init or routing mutation report in the requested format.
func (r Renderer) WriteInitReport(report change.Report, format Format) error {
	var payload string
	var err error
	switch format {
	case FormatText:
		payload = renderInitText(report)
	case FormatJSON:
		payload, err = renderInitJSON(report)
		if err != nil {
			return fmt.Errorf(errEncodeReport, err)
		}
	default:
		return errors.New(errFormat)
	}
	return r.writePayload(payload)
}

func renderInitText(report change.Report) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Dry run: %t\n", report.DryRun)
	writeConflictSection(&builder, "Conflicts", report.Conflicts)
	if len(report.Warnings) > 0 {
		writeConflictSection(&builder, "Warnings", report.Warnings)
	}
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
		prefix := ""
		if action.Scope != "" {
			prefix = "[" + string(action.Scope) + "] "
		}
		if action.Target != "" {
			fmt.Fprintf(builder, "  - %s%s %s -> %s\n", prefix, action.Kind, action.Path, action.Target)
			continue
		}
		fmt.Fprintf(builder, "  - %s%s %s\n", prefix, action.Kind, action.Path)
	}
}

func renderInitJSON(report change.Report) (string, error) {
	var warnings []conflictJSON
	if len(report.Warnings) > 0 {
		warnings = conflictsJSON(report.Warnings)
	}
	return encodeJSON(initReportJSON{
		DryRun:    report.DryRun,
		Conflicts: conflictsJSON(report.Conflicts),
		Warnings:  warnings,
		Proposed:  actionsJSON(report.Proposed),
		Committed: actionsJSON(report.Committed),
		Failed:    actionsJSON(report.Failed),
		Remaining: actionsJSON(report.Remaining),
	})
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
		result = append(result, actionJSON{
			Kind: string(action.Kind), Scope: string(action.Scope), Path: action.Path, Target: action.Target,
		})
	}
	return result
}
