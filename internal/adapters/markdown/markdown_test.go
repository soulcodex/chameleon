package markdown_test

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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
	require.Empty(t, findings)
	assert.True(t, document.ParseOK)
	assert.True(t, document.HasFrontmatter)
	assert.True(t, bytes.Equal(document.RawFrontmatter, frontmatter), "frontmatter bytes changed: %q", document.RawFrontmatter)
	assert.True(t, bytes.Equal(document.Body, body), "body bytes = %q, want %q", document.Body, body)
	meta := document.Metadata
	assert.Equal(t, "Guidance", meta.Type)
	assert.Equal(t, guidance.StatusStable, meta.Status)
	assert.Equal(t, "Rule title", meta.Title)
	assert.Equal(t, "Rule summary", meta.Description)
	assert.Equal(t, "architect", meta.ID)
	assert.True(t, meta.IDIsString)
	require.Len(t, meta.When, 2)
	assert.Equal(t, "review", meta.When[1])
	require.Len(t, meta.Unless, 1)
	assert.Equal(t, "deploy", meta.Unless[0])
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
			require.NotEmpty(t, findings, "expected frontmatter finding")
			assert.Equal(t, testCase.wantCode, findings[0].Code)
			if testCase.wantLine > 0 {
				assert.Equal(t, testCase.wantLine, findings[0].Line)
			}
			assert.Equal(t, markdownFixturePath, findings[0].Path)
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
			assert.Equal(t, testCase.wantStatus, document.Metadata.Status)
			hasError := false
			for _, finding := range findings {
				if finding.Severity == diagnostic.Error {
					hasError = true
				}
			}
			assert.Equal(t, testCase.wantError, hasError)
		})
	}
	_, findings := markdown.Parse([]byte("---\ntype: Guidance\nstatus: 7\n---\nbody\n"), markdownFixturePath)
	require.Len(t, findings, 1)
	assert.Equal(t, "okf.metadata_type", findings[0].Code)
	assert.Contains(t, findings[0].Message, "status")
}
