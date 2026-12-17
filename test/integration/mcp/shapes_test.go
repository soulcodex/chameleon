package mcp_test

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestAddRejectsInvalidImportShapesWithoutValueLeak(t *testing.T) {
	f := newFixture(t)
	testCases := []struct {
		name     string
		content  string
		marker   string
		wantCode string
	}{
		{
			name:     "missing transport",
			content:  "command: [example-mcp, SHAPE_MARKER_COMMAND]\n",
			marker:   "SHAPE_MARKER_COMMAND",
			wantCode: testSchemaInvalidCode,
		},
		{
			name: "mixed transport fields",
			content: "transport: stdio\ncommand: [example-mcp]\n" +
				"url: https://example.invalid/SHAPE_MARKER_URL\n",
			marker:   "SHAPE_MARKER_URL",
			wantCode: testSchemaInvalidCode,
		},
		{
			name:     "unknown property",
			content:  "transport: stdio\ncommand: [example-mcp]\nextra: SHAPE_MARKER_UNKNOWN\n",
			marker:   "SHAPE_MARKER_UNKNOWN",
			wantCode: testSchemaInvalidCode,
		},
		{
			name:     "unsupported transport",
			content:  "transport: SHAPE_MARKER_TRANSPORT\ncommand: [example-mcp]\n",
			marker:   "SHAPE_MARKER_TRANSPORT",
			wantCode: testSchemaInvalidCode,
		},
		{
			name: "http userinfo",
			content: "transport: streamable-http\n" +
				"url: https://user:SHAPE_MARKER_URL@example.invalid/mcp\n",
			marker:   "SHAPE_MARKER_URL",
			wantCode: testSchemaInvalidCode,
		},
		{
			name: "nonsecret credential header literal",
			content: "transport: streamable-http\nurl: https://example.invalid/mcp\n" +
				"headers:\n  Authorization: {literal: SHAPE_MARKER_HEADER}\n",
			marker:   "SHAPE_MARKER_HEADER",
			wantCode: testSchemaInvalidCode,
		},
		{
			name: "auth header literal",
			content: "transport: streamable-http\nurl: https://example.invalid/mcp\n" +
				"auth:\n  mode: headers\n  headers:\n    Authorization: {literal: SHAPE_MARKER_AUTH}\n",
			marker:   "SHAPE_MARKER_AUTH",
			wantCode: testSchemaInvalidCode,
		},
		{
			name: "unsupported auth mode",
			content: "transport: streamable-http\nurl: https://example.invalid/mcp\n" +
				"auth: {mode: SHAPE_MARKER_MODE}\n",
			marker:   "SHAPE_MARKER_MODE",
			wantCode: testSchemaInvalidCode,
		},
		{
			name:     "escaping cwd schema",
			content:  "transport: stdio\ncommand: [example-mcp]\ncwd: ../SHAPE_MARKER_CWD\n",
			marker:   "SHAPE_MARKER_CWD",
			wantCode: testSchemaInvalidCode,
		},
		{
			name:     "malformed yaml",
			content:  "transport: [\n# SHAPE_MARKER_SYNTAX\n",
			marker:   "SHAPE_MARKER_SYNTAX",
			wantCode: "yaml.syntax_invalid",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			f.write(testImportInvalid, testCase.content)
			before := f.tree()
			report, err := f.add(testTargetID, testImportInvalid, false)
			if err != nil {
				t.Fatalf("Add() error = %v", err)
			}
			if !report.HasConflicts() || !hasConflictCode(report.Conflicts, testCase.wantCode) {
				t.Fatalf("report = %#v, want conflict %s", report, testCase.wantCode)
			}
			rendered := fmt.Sprintf(debugFormat, report)
			if strings.Contains(rendered, testCase.marker) {
				t.Fatalf("conflict report leaked marker %q: %s", testCase.marker, rendered)
			}
			if f.read(testImportInvalid) != testCase.content {
				t.Fatal("invalid import file was rewritten")
			}
			if after := f.tree(); !reflect.DeepEqual(before, after) {
				t.Fatal("invalid import refusal changed harness tree")
			}
		})
	}
}
