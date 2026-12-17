package mcp_test

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	appmcp "github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestAddRefusesDisallowedCwdAndAllowsContainedDirectory(t *testing.T) {
	f := newFixture(t)
	f.write("not-dir.txt", "FILE_SENTINEL\n")
	outsideDir := filepath.Join(f.base, "outside-dir")
	require.NoError(t, os.MkdirAll(outsideDir, 0o755))
	outsideFile := filepath.Join(outsideDir, "keep.txt")
	require.NoError(t, os.WriteFile(outsideFile, []byte("OUTSIDE_SENTINEL\n"), 0o644))
	require.NoError(t, os.Symlink(filepath.Join("..", "outside-dir"), filepath.Join(f.root, "escape-dir")))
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
			require.NoError(t, err)
			assert.True(t, report.HasConflicts(), "report = %#v, want conflict %s", report, testCase.wantCode)
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode))
			assert.Equal(t, before, f.tree(), "disallowed cwd refusal changed harness tree or created directory")
			got, err := os.ReadFile(outsideFile)
			require.NoError(t, err)
			assert.Equal(t, "OUTSIDE_SENTINEL\n", string(got))
		})
	}
	t.Run("contained relative directory", func(t *testing.T) {
		require.NoError(t, os.MkdirAll(filepath.Join(f.root, "tools", "work"), 0o755))
		f.write(testImportStdio, "transport: stdio\ncommand: [example-mcp]\ncwd: tools/work\n")
		report, err := f.add("contained", testImportStdio, false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "contained cwd add report=%#v", report)
		require.Len(t, report.Committed, 1)
		snapshot := f.load()
		server := snapshot.Manifest.MCP.Servers[0]
		assert.Equal(t, harness.PortableID("contained"), server.ID)
		assert.True(t, server.WorkingDirectory.Set)
		assert.False(t, server.WorkingDirectory.Root)
		assert.Equal(t, harness.RelativePath("tools/work"), server.WorkingDirectory.Path)
		checkReport := f.check()
		assert.False(t, checkReport.HasErrors(), "check after contained cwd = %#v", checkReport)
	})
}

func TestAddRefusesImportPathConfinement(t *testing.T) {
	f := newFixture(t)
	outsidePath := filepath.Join(f.base, "outside.yaml")
	outsideText := "transport: stdio\ncommand: [example-mcp]\n"
	require.NoError(t, os.WriteFile(outsidePath, []byte(outsideText), 0o644))
	before := f.tree()
	for _, raw := range []string{outsidePath, "../outside.yaml", "imports/../outside.yaml", "~/outside.yaml", ""} {
		report, err := f.add(testTargetID, raw, false)
		assert.True(t, errors.Is(err, appmcp.ErrImportPath), "Add(--file %q) report=%#v err=%v, want ErrImportPath", raw, report, err)
		assert.Equal(t, before, f.tree(), "invalid import path %q changed tree", raw)
	}
	require.NoError(t, os.MkdirAll(filepath.Join(f.root, testImportsDir), 0o755))
	require.NoError(t, os.Symlink(filepath.Join("..", "..", "outside.yaml"), filepath.Join(f.root, testImportsDir, "escape.yaml")))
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
		require.NoError(t, err)
		assert.True(t, report.HasConflicts(), "Add(%s) report=%#v, want %s", testCase.rel, report, testCase.wantCode)
		assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode))
		assert.Equal(t, before, f.tree(), "import refusal %s changed tree", testCase.rel)
		got, err := os.ReadFile(outsidePath)
		require.NoError(t, err)
		assert.Equal(t, outsideText, string(got))
	}
}
