package markdown_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
)

const markdownFixturePath = "rules/source.md"

func TestParsePreservesUnknownMetadataAndBody(t *testing.T) {
	body := []byte("\r\n# Heading\r\n\r\nBody with  trailing spaces  \r\n")
	frontmatter := []byte(
		"type: Guidance\r\n" +
			"status: stable\r\n" +
			"title: \"Rule title\"\r\n" +
			"description: Rule summary\r\n" +
			"id: architect\r\n" +
			"x-chameleon-when: [testing, review]\r\n" +
			"x-chameleon-unless: [deploy]\r\n" +
			"x-acme-note: {literal: \"unknown secret marker\"}\r\n" +
			"last_modified: 2001-12-15\r\n" +
			"weird: .inf\r\n" +
			"? [x, y]\r\n" +
			": complex unknown metadata\r\n",
	)
	input := append([]byte("---\r\n"), frontmatter...)
	input = append(input, []byte("---\r\n")...)
	input = append(input, body...)

	document, findings := markdown.Parse(input, markdownFixturePath)
	if len(findings) != 0 {
		t.Fatalf("unexpected findings: %#v", findings)
	}
	if !document.ParseOK || !document.HasFrontmatter {
		t.Fatalf("document parse state = (%v, %v), want parsed frontmatter", document.ParseOK, document.HasFrontmatter)
	}
	if !bytes.Equal(document.RawFrontmatter, frontmatter) {
		t.Fatalf("frontmatter bytes changed: %q", document.RawFrontmatter)
	}
	if !bytes.Equal(document.Body, body) {
		t.Fatalf("body bytes = %q, want %q", document.Body, body)
	}
	meta := document.Metadata
	if meta.Type != "Guidance" || meta.Status != guidance.StatusStable || meta.Title != "Rule title" ||
		meta.Description != "Rule summary" || meta.ID != "architect" || !meta.IDIsString ||
		len(meta.When) != 2 || meta.When[1] != "review" || len(meta.Unless) != 1 || meta.Unless[0] != "deploy" {
		t.Fatalf("metadata = %#v", meta)
	}
}

func TestParseFrontmatterDiagnostics(t *testing.T) {
	testCases := []struct {
		name     string
		data     []byte
		wantCode string
		wantLine int
	}{
		{name: "unclosed delimiter", data: []byte("---\ntype: Guidance\nbody\n"), wantCode: "okf.frontmatter_unclosed", wantLine: 1},
		{name: "duplicate key", data: []byte("---\ntype: Guidance\ntype: Agent\n---\nbody\n"), wantCode: "yaml.duplicate_key", wantLine: 3},
		{name: "mapping required", data: []byte("---\n- item\n---\nbody\n"), wantCode: "okf.frontmatter_mapping_required"},
		{name: "type field type", data: []byte("---\ntype: [Guidance]\n---\nbody\n"), wantCode: "okf.metadata_type", wantLine: 2},
		{name: "invalid utf8", data: []byte{0xff, 0xfe}, wantCode: "markdown.invalid_utf8"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			_, findings := markdown.Parse(testCase.data, markdownFixturePath)
			if len(findings) == 0 {
				t.Fatal("expected frontmatter finding")
			}
			if findings[0].Code != testCase.wantCode {
				t.Fatalf("code = %q, want %q", findings[0].Code, testCase.wantCode)
			}
			if testCase.wantLine > 0 && findings[0].Line != testCase.wantLine {
				t.Fatalf("line = %d, want %d", findings[0].Line, testCase.wantLine)
			}
			if findings[0].Path != markdownFixturePath {
				t.Fatalf("path = %q, want %q", findings[0].Path, markdownFixturePath)
			}
		})
	}
}

func TestParseStatusMetadataAndAdvisories(t *testing.T) {
	cases := []struct {
		name       string
		front      string
		wantStatus guidance.Status
		wantError  bool
	}{
		{name: "absent means stable", front: "type: Guidance\n", wantStatus: guidance.StatusStable},
		{name: "null status means stable", front: "type: Guidance\nstatus: null\n", wantStatus: guidance.StatusStable},
		{name: "unknown status preserved non-active", front: "type: Guidance\nstatus: paused\n", wantStatus: guidance.StatusUnknown},
		{name: "status wrong type is warning", front: "type: Guidance\nstatus: 7\n", wantStatus: guidance.StatusUnknown},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			data := []byte("---\n" + testCase.front + "---\nbody\n")
			document, findings := markdown.Parse(data, markdownFixturePath)
			if document.Metadata.Status != testCase.wantStatus {
				t.Fatalf("status = %q, want %q", document.Metadata.Status, testCase.wantStatus)
			}
			hasError := false
			for _, finding := range findings {
				if finding.Severity == diagnostic.Error {
					hasError = true
				}
			}
			if hasError != testCase.wantError {
				t.Fatalf("hasError = %v, want %v, findings %#v", hasError, testCase.wantError, findings)
			}
		})
	}
	_, findings := markdown.Parse([]byte("---\ntype: Guidance\nstatus: 7\n---\nbody\n"), markdownFixturePath)
	if len(findings) != 1 || findings[0].Code != "okf.metadata_type" || !strings.Contains(findings[0].Message, "status") {
		t.Fatalf("status type findings = %#v", findings)
	}
}
