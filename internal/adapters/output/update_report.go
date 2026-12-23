package output

import (
	"errors"
	"fmt"
	"strings"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const updateSectionFormat = "%s (%d):\n"

type updateItemJSON struct {
	Scope     string `json:"scope"`
	ID        string `json:"id"`
	Source    string `json:"source"`
	Current   string `json:"current"`
	Candidate string `json:"candidate"`
	Status    string `json:"status"`
}

type updateReportJSON struct {
	DryRun    bool             `json:"dry_run"`
	Items     []updateItemJSON `json:"items"`
	Conflicts []conflictJSON   `json:"conflicts"`
	Proposed  []actionJSON     `json:"proposed"`
	Committed []actionJSON     `json:"committed"`
	Failed    []actionJSON     `json:"failed"`
	Remaining []actionJSON     `json:"remaining"`
}

// WriteUpdateReport renders skill update statuses and mutation results in the requested format.
func (r Renderer) WriteUpdateReport(report skillapp.UpdateReport, format Format) error {
	var payload string
	var err error
	switch format {
	case FormatText:
		payload = renderUpdateText(report)
	case FormatJSON:
		payload, err = renderUpdateJSON(report)
		if err != nil {
			return fmt.Errorf(errEncodeReport, err)
		}
	default:
		return errors.New(errFormat)
	}
	return r.writePayload(payload)
}

func renderUpdateText(report skillapp.UpdateReport) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "Dry run: %t\n", report.DryRun)
	writeUpdateItemSection(&builder, report.Items)
	writeConflictSection(&builder, "Conflicts", report.Conflicts)
	writeActionSection(&builder, "Proposed", report.Proposed)
	writeActionSection(&builder, "Committed", report.Committed)
	writeActionSection(&builder, "Failed", report.Failed)
	writeActionSection(&builder, "Remaining", report.Remaining)
	return builder.String()
}

func writeUpdateItemSection(builder *strings.Builder, items []skillapp.UpdateItem) {
	fmt.Fprintf(builder, updateSectionFormat, "Skills", len(items))
	if len(items) == 0 {
		builder.WriteString(reportEmptyLine)
		return
	}
	for _, item := range items {
		fmt.Fprintf(builder, "  - %s/%s status=%s source=%s current=%s candidate=%s\n",
			item.Scope, item.ID, item.Status, item.Source, item.Current, item.Candidate,
		)
	}
}

func renderUpdateJSON(report skillapp.UpdateReport) (string, error) {
	items := make([]updateItemJSON, 0, len(report.Items))
	for _, item := range report.Items {
		items = append(items, updateItemJSON{
			Scope:     item.Scope,
			ID:        item.ID,
			Source:    item.Source,
			Current:   item.Current,
			Candidate: item.Candidate,
			Status:    item.Status,
		})
	}
	return encodeJSON(updateReportJSON{
		DryRun:    report.DryRun,
		Items:     items,
		Conflicts: conflictsJSON(report.Conflicts),
		Proposed:  actionsJSON(report.Proposed),
		Committed: actionsJSON(report.Committed),
		Failed:    actionsJSON(report.Failed),
		Remaining: actionsJSON(report.Remaining),
	})
}
