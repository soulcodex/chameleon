package output

import (
	"errors"
	"fmt"
	"strings"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type querySourceJSON struct {
	Type           string `json:"type"`
	Path           string `json:"path,omitempty"`
	Repository     string `json:"repository,omitempty"`
	SkillPath      string `json:"skill_path,omitempty"`
	Ref            string `json:"ref,omitempty"`
	RequestedRef   string `json:"requested_ref,omitempty"`
	ResolvedCommit string `json:"resolved_commit,omitempty"`
}

type queryLockJSON struct {
	Present bool `json:"present"`
	Valid   bool `json:"valid"`
	Entry   bool `json:"entry"`
}

type queryProvenanceJSON struct {
	DeclarationSHA256 string          `json:"declaration_sha256"`
	ContentSHA256     string          `json:"content_sha256"`
	Destination       string          `json:"destination"`
	Source            querySourceJSON `json:"source"`
}

type queryResourceJSON struct {
	Path       string `json:"path"`
	Executable bool   `json:"executable"`
}

type queryEntryJSON struct {
	Scope       string               `json:"scope"`
	ID          string               `json:"id"`
	Enabled     bool                 `json:"enabled"`
	Source      querySourceJSON      `json:"source"`
	Destination string               `json:"destination"`
	Path        string               `json:"path"`
	Status      string               `json:"status"`
	Lock        queryLockJSON        `json:"lock"`
	Provenance  *queryProvenanceJSON `json:"provenance"`
	Drift       bool                 `json:"drift"`
}

type queryListJSON struct {
	Entries  []queryEntryJSON `json:"entries"`
	Errors   []diagnosticJSON `json:"errors"`
	Warnings []diagnosticJSON `json:"warnings"`
}

type queryInspectJSON struct {
	Entry     *queryEntryJSON     `json:"entry"`
	Resources []queryResourceJSON `json:"resources"`
	Errors    []diagnosticJSON    `json:"errors"`
	Warnings  []diagnosticJSON    `json:"warnings"`
}

// WriteSkillList renders safe ordered skill summaries and findings in text or JSON.
func (r Renderer) WriteSkillList(report skillapp.ListReport, format Format) error {
	return r.writeSkillQuery(format, func() string {
		return renderSkillListText(report)
	}, func() (string, error) {
		return renderSkillListJSON(report)
	})
}

// WriteSkillInspect renders one selected skill's safe detail and findings in text or JSON.
func (r Renderer) WriteSkillInspect(report skillapp.InspectReport, format Format) error {
	return r.writeSkillQuery(format, func() string {
		return renderSkillInspectText(report)
	}, func() (string, error) {
		return renderSkillInspectJSON(report)
	})
}

func (r Renderer) writeSkillQuery(format Format, renderText func() string, renderJSON func() (string, error)) error {
	switch format {
	case FormatText:
		return r.writePayload(renderText())
	case FormatJSON:
		payload, err := renderJSON()
		if err != nil {
			return fmt.Errorf(errEncodeReport, err)
		}
		return r.writePayload(payload)
	default:
		return errors.New(errFormat)
	}
}

func renderSkillListJSON(report skillapp.ListReport) (string, error) {
	entries := make([]queryEntryJSON, 0, len(report.Entries))
	for _, entry := range report.Entries {
		entries = append(entries, toQueryEntryJSON(entry))
	}
	errorsList, warningsList := splitQueryFindings(report.Findings)
	return encodeJSON(queryListJSON{
		Entries:  entries,
		Errors:   diagnosticsJSON(errorsList),
		Warnings: diagnosticsJSON(warningsList),
	})
}

func renderSkillInspectJSON(report skillapp.InspectReport) (string, error) {
	errorsList, warningsList := splitQueryFindings(report.Findings)
	payload := queryInspectJSON{
		Resources: make([]queryResourceJSON, 0),
		Errors:    diagnosticsJSON(errorsList),
		Warnings:  diagnosticsJSON(warningsList),
	}
	if report.Found {
		entry := toQueryEntryJSON(report.Entry)
		payload.Entry = &entry
		for _, resource := range report.Entry.Resources {
			payload.Resources = append(payload.Resources, queryResourceJSON{
				Path: resource.Path, Executable: resource.Executable,
			})
		}
	}
	return encodeJSON(payload)
}

func toQueryEntryJSON(entry skillapp.EntrySummary) queryEntryJSON {
	result := queryEntryJSON{
		Scope:       string(entry.Scope),
		ID:          string(entry.ID),
		Enabled:     entry.Enabled,
		Source:      toQuerySourceJSON(entry),
		Destination: string(entry.Destination),
		Path:        string(entry.Path),
		Status:      string(entry.Condition),
		Lock: queryLockJSON{
			Present: entry.LockPresent,
			Valid:   entry.LockValid,
			Entry:   entry.HasLockEntry,
		},
		Drift: entry.Drift,
	}
	if entry.HasLockEntry {
		result.Provenance = &queryProvenanceJSON{
			DeclarationSHA256: entry.LockEntry.DeclarationSHA256,
			ContentSHA256:     entry.LockEntry.ContentSHA256,
			Destination:       string(entry.LockEntry.Destination),
			Source:            toQueryLockSourceJSON(entry.LockEntry.Source),
		}
	}
	return result
}

func toQuerySourceJSON(entry skillapp.EntrySummary) querySourceJSON {
	return querySourceJSON{
		Type:       string(entry.Source.Kind),
		Path:       string(entry.Source.Path),
		Repository: entry.Source.Repository,
		SkillPath:  string(entry.Source.SkillPath),
		Ref:        entry.Source.Ref,
	}
}

func toQueryLockSourceJSON(source skilldomain.Source) querySourceJSON {
	return querySourceJSON{
		Type:           string(source.Type),
		Path:           string(source.Path),
		Repository:     source.Repository,
		SkillPath:      string(source.SkillPath),
		RequestedRef:   source.RequestedRef,
		ResolvedCommit: source.ResolvedCommit,
	}
}

func splitQueryFindings(findings []diagnostic.Diagnostic) ([]diagnostic.Diagnostic, []diagnostic.Diagnostic) {
	errorsList := make([]diagnostic.Diagnostic, 0)
	warningsList := make([]diagnostic.Diagnostic, 0)
	for _, finding := range findings {
		if finding.Severity == diagnostic.Warning {
			warningsList = append(warningsList, finding)
			continue
		}
		errorsList = append(errorsList, finding)
	}
	return errorsList, warningsList
}

func renderSkillListText(report skillapp.ListReport) string {
	errorsList, warningsList := splitQueryFindings(report.Findings)
	var builder strings.Builder
	fmt.Fprintf(&builder, "Entries (%d):\n", len(report.Entries))
	if len(report.Entries) == 0 {
		builder.WriteString(reportEmptyLine)
	}
	for _, entry := range report.Entries {
		fmt.Fprintf(
			&builder,
			"  - %s/%s enabled=%t source=%s path=%s status=%s lock=%s drift=%t provenance=%s\n",
			entry.Scope, entry.ID, entry.Enabled, querySourceText(entry), entry.Path,
			entry.Condition, queryLockText(entry), entry.Drift, queryProvenanceText(entry),
		)
	}
	writeTextSection(&builder, reportErrorsTitle, errorsList)
	writeTextSection(&builder, reportWarningsTitle, warningsList)
	return builder.String()
}

func renderSkillInspectText(report skillapp.InspectReport) string {
	errorsList, warningsList := splitQueryFindings(report.Findings)
	var builder strings.Builder
	if !report.Found {
		builder.WriteString("Skill: none\n")
		writeQueryResources(&builder, nil)
	} else {
		entry := report.Entry
		fmt.Fprintf(&builder,
			"Skill %s/%s\n  enabled: %t\n  source: %s\n  destination: %s\n  path: %s\n"+
				"  status: %s\n  lock: present=%t valid=%t entry=%t\n  provenance: %s\n  drift: %t\n",
			entry.Scope, entry.ID, entry.Enabled, querySourceText(entry), entry.Destination,
			entry.Path, entry.Condition, entry.LockPresent, entry.LockValid, entry.HasLockEntry,
			queryProvenanceDetailText(entry), entry.Drift,
		)
		writeQueryResources(&builder, entry.Resources)
	}
	writeTextSection(&builder, reportErrorsTitle, errorsList)
	writeTextSection(&builder, reportWarningsTitle, warningsList)
	return builder.String()
}

func querySourceText(entry skillapp.EntrySummary) string {
	if entry.Source.Kind == harness.SkillSourceLocal {
		return "local:" + string(entry.Source.Path)
	}
	text := "git:" + entry.Source.Repository + "#" + string(entry.Source.SkillPath)
	if entry.Source.Ref != "" {
		text += "@" + entry.Source.Ref
	}
	return text
}

func queryLockText(entry skillapp.EntrySummary) string {
	if !entry.LockPresent {
		return "absent"
	}
	if !entry.LockValid {
		return "invalid"
	}
	if !entry.HasLockEntry {
		return "entry_missing"
	}
	return "entry"
}

func queryProvenanceText(entry skillapp.EntrySummary) string {
	if !entry.HasLockEntry {
		return "none"
	}
	if entry.LockEntry.Source.Type != harness.SkillSourceLocal && entry.LockEntry.Source.ResolvedCommit != "" {
		return "commit:" + entry.LockEntry.Source.ResolvedCommit
	}
	return "content:" + entry.LockEntry.ContentSHA256
}

func queryProvenanceDetailText(entry skillapp.EntrySummary) string {
	if !entry.HasLockEntry {
		return "none"
	}
	source := entry.LockEntry.Source
	sourceText := "local:" + string(source.Path)
	if source.Type != harness.SkillSourceLocal {
		sourceText = "git:" + source.Repository + "#" + string(source.SkillPath)
		if source.RequestedRef != "" {
			sourceText += "@" + source.RequestedRef
		}
		sourceText += " commit=" + source.ResolvedCommit
	}
	return fmt.Sprintf(
		"source=%s declaration_sha256=%s content_sha256=%s destination=%s",
		sourceText, entry.LockEntry.DeclarationSHA256, entry.LockEntry.ContentSHA256,
		entry.LockEntry.Destination,
	)
}

func writeQueryResources(builder *strings.Builder, resources []skilldomain.PayloadResource) {
	fmt.Fprintf(builder, "Resources (%d):\n", len(resources))
	if len(resources) == 0 {
		builder.WriteString(reportEmptyLine)
		return
	}
	for _, resource := range resources {
		fmt.Fprintf(builder, "  - %s executable=%t\n", resource.Path, resource.Executable)
	}
}
