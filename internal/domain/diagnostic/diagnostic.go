// Package diagnostic defines stable validation findings shared across layers.
package diagnostic

// Severity classifies report findings without changing process exit rules.
type Severity string

const (
	// Error is a manifest, resource or policy finding that fails validation.
	Error Severity = "error"
	// Warning is an advisory or inactive-content report that does not fail validation on its own.
	Warning Severity = "warning"
)

// Position is a one-based YAML or Markdown source position. Zero values are unknown.
type Position struct {
	Line   int
	Column int
}

// Diagnostic is one stable, redacted report finding.
type Diagnostic struct {
	Code     string
	Severity Severity
	Path     string
	Line     int
	Column   int
	Message  string
	Fix      string
}

// NewError constructs an error diagnostic at an optional source position.
func NewError(code, path string, pos Position, message, fix string) Diagnostic {
	return Diagnostic{
		Code:     code,
		Severity: Error,
		Path:     path,
		Line:     pos.Line,
		Column:   pos.Column,
		Message:  message,
		Fix:      fix,
	}
}

// NewWarning constructs a warning diagnostic at an optional source position.
func NewWarning(code, path string, pos Position, message, fix string) Diagnostic {
	return Diagnostic{
		Code:     code,
		Severity: Warning,
		Path:     path,
		Line:     pos.Line,
		Column:   pos.Column,
		Message:  message,
		Fix:      fix,
	}
}

// Errors returns error findings in input order without normalization or sorting.
func Errors(findings []Diagnostic) []Diagnostic {
	errors := make([]Diagnostic, 0)
	for _, finding := range findings {
		if finding.Severity == Error {
			errors = append(errors, finding)
		}
	}
	return errors
}

// HasErrors reports whether any finding has error severity.
func HasErrors(findings []Diagnostic) bool {
	for _, finding := range findings {
		if finding.Severity == Error {
			return true
		}
	}
	return false
}
