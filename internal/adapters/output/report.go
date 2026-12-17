package output

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// Format identifies a supported report rendering format.
type Format string

const (
	// FormatText is the default human-readable report format.
	FormatText Format = "text"
	// FormatJSON is the stable machine-readable report format.
	FormatJSON Format = "json"
)

const (
	errFormat           = "format must be text or json"
	errWriteReport      = "write report: %w"
	errEncodeReport     = "encode report: %w"
	reportSectionFormat = "%s (%d):\n"
	reportEmptyLine     = "  none\n"
)

// ParseFormat maps an invocation format string to a supported report format.
func ParseFormat(raw string) (Format, error) {
	switch Format(raw) {
	case FormatText:
		return FormatText, nil
	case FormatJSON:
		return FormatJSON, nil
	default:
		return "", errors.New(errFormat)
	}
}

// WriteReport renders a check report in the requested format.
func (r Renderer) WriteReport(report check.Report, format Format) error {
	switch format {
	case FormatText:
		if _, err := io.WriteString(r.out, renderText(report)); err != nil {
			return fmt.Errorf(errWriteReport, err)
		}
		return nil
	case FormatJSON:
		payload, err := renderJSON(report)
		if err != nil {
			return fmt.Errorf(errEncodeReport, err)
		}
		if _, err := io.WriteString(r.out, payload); err != nil {
			return fmt.Errorf(errWriteReport, err)
		}
		return nil
	default:
		return errors.New(errFormat)
	}
}

func renderText(report check.Report) string {
	var builder strings.Builder
	writeTextSection(&builder, "Errors", report.Errors)
	writeTextSection(&builder, "Warnings", report.Warnings)
	return builder.String()
}

func writeTextSection(builder *strings.Builder, title string, findings []diagnostic.Diagnostic) {
	fmt.Fprintf(builder, reportSectionFormat, title, len(findings))
	if len(findings) == 0 {
		builder.WriteString(reportEmptyLine)
		return
	}
	for _, finding := range findings {
		location := formatLocation(finding)
		if location == "" {
			fmt.Fprintf(builder, "  - [%s] %s: %s\n", finding.Code, finding.Path, finding.Message)
		} else {
			fmt.Fprintf(builder, "  - [%s] %s (%s): %s\n", finding.Code, finding.Path, location, finding.Message)
		}
		fmt.Fprintf(builder, "    Fix: %s\n", finding.Fix)
	}
}

func formatLocation(finding diagnostic.Diagnostic) string {
	if finding.Line <= 0 {
		return ""
	}
	if finding.Column <= 0 {
		return fmt.Sprintf("line %d", finding.Line)
	}
	return fmt.Sprintf("line %d, column %d", finding.Line, finding.Column)
}

type diagnosticJSON struct {
	Code     string `json:"code"`
	Severity string `json:"severity"`
	Path     string `json:"path"`
	Location string `json:"location"`
	Message  string `json:"message"`
	Fix      string `json:"fix"`
}

type reportJSON struct {
	Errors   []diagnosticJSON `json:"errors"`
	Warnings []diagnosticJSON `json:"warnings"`
}

func renderJSON(report check.Report) (string, error) {
	payload := reportJSON{
		Errors:   diagnosticsJSON(report.Errors),
		Warnings: diagnosticsJSON(report.Warnings),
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

func diagnosticsJSON(findings []diagnostic.Diagnostic) []diagnosticJSON {
	result := make([]diagnosticJSON, 0, len(findings))
	for _, finding := range findings {
		result = append(result, diagnosticJSON{
			Code:     finding.Code,
			Severity: string(finding.Severity),
			Path:     finding.Path,
			Location: formatLocation(finding),
			Message:  finding.Message,
			Fix:      finding.Fix,
		})
	}
	return result
}
