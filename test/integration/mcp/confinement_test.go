package mcp_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	appmcp "github.com/soulcodex/chameleon/internal/application/mcp"
)

func TestAddRefusesDisallowedCwdAndAllowsContainedDirectory(t *testing.T) {
	f := newFixture(t)
	f.write("not-dir.txt", "FILE_SENTINEL\n")
	outsideDir := filepath.Join(f.base, "outside-dir")
	if err := os.MkdirAll(outsideDir, 0o755); err != nil {
		t.Fatalf("mkdir outside dir: %v", err)
	}
	outsideFile := filepath.Join(outsideDir, "keep.txt")
	if err := os.WriteFile(outsideFile, []byte("OUTSIDE_SENTINEL\n"), 0o644); err != nil {
		t.Fatalf("write outside sentinel: %v", err)
	}
	if err := os.Symlink(filepath.Join("..", "outside-dir"), filepath.Join(f.root, "escape-dir")); err != nil {
		t.Fatalf("symlink escaping cwd: %v", err)
	}
	cases := []struct {
		name     string
		cwd      string
		wantCode string
	}{
		{name: "missing directory", cwd: "missing-dir", wantCode: "mcp.cwd_missing"},
		{name: "not a directory", cwd: "not-dir.txt", wantCode: "mcp.cwd_not_directory"},
		{name: "escaping symlink", cwd: "escape-dir", wantCode: "mcp.cwd_escape"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f.write(testImportStdio, fmt.Sprintf(
				"transport: stdio\ncommand: [example-mcp]\ncwd: %s\n", testCase.cwd,
			))
			before := f.tree()
			report, err := f.add(testTargetID, testImportStdio, false)
			if err != nil {
				t.Fatalf("Add() error = %v", err)
			}
			if !report.HasConflicts() || !hasConflictCode(report.Conflicts, testCase.wantCode) {
				t.Fatalf("report = %#v, want conflict %s", report, testCase.wantCode)
			}
			if after := f.tree(); !reflect.DeepEqual(before, after) {
				t.Fatal("disallowed cwd refusal changed harness tree or created directory")
			}
			if got, err := os.ReadFile(outsideFile); err != nil || string(got) != "OUTSIDE_SENTINEL\n" {
				t.Fatalf("outside sentinel changed: %q err=%v", got, err)
			}
		})
	}
	t.Run("contained relative directory", func(t *testing.T) {
		if err := os.MkdirAll(filepath.Join(f.root, "tools", "work"), 0o755); err != nil {
			t.Fatalf("mkdir contained cwd: %v", err)
		}
		f.write(testImportStdio, "transport: stdio\ncommand: [example-mcp]\ncwd: tools/work\n")
		report, err := f.add("contained", testImportStdio, false)
		if err != nil || report.HasConflicts() || len(report.Committed) != 1 {
			t.Fatalf("contained cwd add report=%#v err=%v", report, err)
		}
		snapshot := f.load()
		server := snapshot.Manifest.MCP.Servers[0]
		if server.ID != "contained" || !server.WorkingDirectory.Set || server.WorkingDirectory.Root ||
			server.WorkingDirectory.Path != "tools/work" {
			t.Fatalf("typed contained cwd = %#v", server)
		}
		if checkReport := f.check(); checkReport.HasErrors() {
			t.Fatalf("check after contained cwd = %#v", checkReport)
		}
	})
}

func TestAddRefusesImportPathConfinement(t *testing.T) {
	f := newFixture(t)
	outsidePath := filepath.Join(f.base, "outside.yaml")
	outsideText := "transport: stdio\ncommand: [example-mcp]\n"
	if err := os.WriteFile(outsidePath, []byte(outsideText), 0o644); err != nil {
		t.Fatalf("write outside import: %v", err)
	}
	before := f.tree()
	for _, raw := range []string{outsidePath, "../outside.yaml", "imports/../outside.yaml", "~/outside.yaml", ""} {
		report, err := f.add(testTargetID, raw, false)
		if !errors.Is(err, appmcp.ErrImportPath) {
			t.Fatalf("Add(--file %q) report=%#v err=%v, want ErrImportPath", raw, report, err)
		}
		if after := f.tree(); !reflect.DeepEqual(before, after) {
			t.Fatalf("invalid import path %q changed tree", raw)
		}
	}
	if err := os.MkdirAll(filepath.Join(f.root, testImportsDir), 0o755); err != nil {
		t.Fatalf("mkdir imports: %v", err)
	}
	if err := os.Symlink(filepath.Join("..", "..", "outside.yaml"), filepath.Join(f.root, testImportsDir, "escape.yaml")); err != nil {
		t.Fatalf("symlink escaping import: %v", err)
	}
	before = f.tree()
	for _, testCase := range []struct {
		rel      string
		wantCode string
	}{
		{rel: "imports/missing.yaml", wantCode: "mcp.import_missing"},
		{rel: testImportsDir, wantCode: "mcp.import_not_regular"},
		{rel: "imports/escape.yaml", wantCode: "mcp.import_escape"},
	} {
		report, err := f.add(testTargetID, testCase.rel, false)
		if err != nil {
			t.Fatalf("Add(%s) error = %v", testCase.rel, err)
		}
		if !report.HasConflicts() || !hasConflictCode(report.Conflicts, testCase.wantCode) {
			t.Fatalf("Add(%s) report=%#v, want %s", testCase.rel, report, testCase.wantCode)
		}
		if after := f.tree(); !reflect.DeepEqual(before, after) {
			t.Fatalf("import refusal %s changed tree", testCase.rel)
		}
		if got, err := os.ReadFile(outsidePath); err != nil || string(got) != outsideText {
			t.Fatalf("outside import changed: %q err=%v", got, err)
		}
	}
}
