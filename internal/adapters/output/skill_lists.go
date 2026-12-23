package output

import (
	"errors"
	"fmt"
	"strings"
	"text/tabwriter"

	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	scopeListHeader   = "ID\tPATH"
	profileListHeader = "ID\tSCOPES"
	listPadding       = 2
)

type scopeSummaryJSON struct {
	ID   string `json:"id"`
	Path string `json:"path"`
}

type profileSummaryJSON struct {
	ID     string   `json:"id"`
	Scopes []string `json:"scopes"`
}

// WriteScopeList renders safe ordered scope summaries in text or JSON.
func (r Renderer) WriteScopeList(summaries []skilldomain.ScopeSummary, format Format) error {
	var payload string
	var err error
	switch format {
	case FormatText:
		payload, err = renderScopeListText(summaries)
	case FormatJSON:
		payload, err = renderScopeListJSON(summaries)
	default:
		return errors.New(errFormat)
	}
	if err != nil {
		return fmt.Errorf(errEncodeReport, err)
	}
	return r.writePayload(payload)
}

// WriteProfileList renders safe ordered skill profile summaries in text or JSON.
func (r Renderer) WriteProfileList(summaries []skilldomain.ProfileSummary, format Format) error {
	var payload string
	var err error
	switch format {
	case FormatText:
		payload, err = renderProfileListText(summaries)
	case FormatJSON:
		payload, err = renderProfileListJSON(summaries)
	default:
		return errors.New(errFormat)
	}
	if err != nil {
		return fmt.Errorf(errEncodeReport, err)
	}
	return r.writePayload(payload)
}

func renderScopeListText(summaries []skilldomain.ScopeSummary) (string, error) {
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 0, listPadding, ' ', 0)
	if _, err := fmt.Fprintln(writer, scopeListHeader); err != nil {
		return "", err
	}
	for _, summary := range summaries {
		if _, err := fmt.Fprintf(writer, "%s\t%s\n", summary.ID, summary.Path); err != nil {
			return "", err
		}
	}
	if err := writer.Flush(); err != nil {
		return "", err
	}
	return builder.String(), nil
}

func renderProfileListText(summaries []skilldomain.ProfileSummary) (string, error) {
	var builder strings.Builder
	writer := tabwriter.NewWriter(&builder, 0, 0, listPadding, ' ', 0)
	if _, err := fmt.Fprintln(writer, profileListHeader); err != nil {
		return "", err
	}
	for _, summary := range summaries {
		scopes := make([]string, 0, len(summary.Scopes))
		for _, scope := range summary.Scopes {
			scopes = append(scopes, string(scope))
		}
		if _, err := fmt.Fprintf(writer, "%s\t%s\n", summary.ID, strings.Join(scopes, ",")); err != nil {
			return "", err
		}
	}
	if err := writer.Flush(); err != nil {
		return "", err
	}
	return builder.String(), nil
}

func renderScopeListJSON(summaries []skilldomain.ScopeSummary) (string, error) {
	items := make([]scopeSummaryJSON, 0, len(summaries))
	for _, summary := range summaries {
		items = append(items, scopeSummaryJSON{ID: string(summary.ID), Path: string(summary.Path)})
	}
	return encodeJSON(items)
}

func renderProfileListJSON(summaries []skilldomain.ProfileSummary) (string, error) {
	items := make([]profileSummaryJSON, 0, len(summaries))
	for _, summary := range summaries {
		scopes := make([]string, 0, len(summary.Scopes))
		for _, scope := range summary.Scopes {
			scopes = append(scopes, string(scope))
		}
		items = append(items, profileSummaryJSON{ID: string(summary.ID), Scopes: scopes})
	}
	return encodeJSON(items)
}
