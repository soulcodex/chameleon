package skill_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/sys/unix"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	importSourceName    = "external-skill"
	importSkillContent  = "---\nname: external-skill\ndescription: Imported fixture\nx-custom: keep-exact\n---\n# Imported\n"
	importScriptContent = "#!/bin/sh\necho imported\n"
	importNeighborData  = "neighbor sentinel\n"
)

func writeExternal(t *testing.T, root, rel string, data []byte, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), testSkillDirMode))
	require.NoError(t, os.WriteFile(path, data, mode))
	require.NoError(t, os.Chmod(path, mode))
}

func TestImportCopiesExternalTreeAndPreservesSource(t *testing.T) {
	f := prepareResourceFixture(t)
	sourceDir := filepath.Join(f.base, importSourceName)
	binaryData := []byte{0, 1, 255, 10}
	sharedNote := []byte("shared note\n")
	writeExternal(t, sourceDir, fixtureSkillFileName, []byte(importSkillContent), testFileMode)
	writeExternal(t, sourceDir, testImportSharedNotePath, sharedNote, testFileMode)
	writeExternal(t, sourceDir, "docs/note.txt", []byte("# Note\n"), testFileMode)
	writeExternal(t, sourceDir, testImportScriptPath, []byte(importScriptContent), testExecMode)
	writeExternal(t, sourceDir, testImportBinaryPath, binaryData, testFileMode)
	writeExternal(t, sourceDir, ".private/info.txt", []byte("hidden\n"), testFileMode)
	require.NoError(t, os.Symlink("../shared-note.txt", filepath.Join(sourceDir, "docs", "shared-link.txt")))
	neighbor := filepath.Join(f.base, "neighbor.txt")
	require.NoError(t, os.WriteFile(neighbor, []byte(importNeighborData), testFileMode))
	beforeSource := treeSnapshot(t, sourceDir)
	beforeNeighbor := readBytes(t, neighbor)

	beforeDry := f.tree()
	dryReport, err := f.importDirectory(skillapp.ImportRequest{
		Path: sourceDir, Scope: testSharedScope, DryRun: true,
	})
	require.NoError(t, err)
	assert.True(t, dryReport.DryRun)
	assert.False(t, dryReport.HasConflicts(), "dry import report=%#v", dryReport)
	assert.Equal(t, beforeDry, f.tree(), "dry import changed harness tree")

	report, err := f.importDirectory(skillapp.ImportRequest{Path: sourceDir, Scope: testSharedScope})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "import report=%#v", report)
	assert.Equal(t, beforeSource, treeSnapshot(t, sourceDir), "import changed source tree")
	assert.Equal(t, beforeNeighbor, readBytes(t, neighbor))
	copied := "skills/shared/" + importSourceName
	assert.Equal(t, importSkillContent, f.read(copied+"/SKILL.md"))
	assert.Equal(t, sharedNote, readBytes(t, filepath.Join(f.root, copied, testImportSharedNotePath)))
	assert.Equal(t, binaryData, readBytes(t, filepath.Join(f.root, copied, testImportBinaryPath)))
	assert.Equal(t, sharedNote, readBytes(t, filepath.Join(f.root, copied, testImportLinkPath)))
	assert.Equal(t, os.FileMode(0o755), fileMode(t, filepath.Join(f.root, copied, testImportScriptPath)))
	assert.Equal(t, os.FileMode(0o644), fileMode(t, filepath.Join(f.root, copied, fixtureSkillFileName)))
	info, statErr := os.Lstat(filepath.Join(f.root, copied, testImportLinkPath))
	require.NoError(t, statErr)
	assert.True(t, info.Mode().IsRegular(), "contained regular link should materialize as regular payload")
	manifest := f.read(testManifestFile)
	for _, want := range []string{"type: local", "path: " + importSourceName, "id: " + importSourceName, testScopeSharedYAML} {
		assert.Contains(t, manifest, want)
	}
	var lock struct {
		Entries []map[string]any `json:"entries"`
	}
	require.NoError(t, json.Unmarshal([]byte(f.read(testLockFile)), &lock))
	require.Len(t, lock.Entries, 1)
	expectedDigest := expectedPayloadDigest([]fixtureFile{
		{Path: fixtureSkillFileName, Content: []byte(importSkillContent)},
		{Path: testImportSharedNotePath, Content: sharedNote},
		{Path: "docs/note.txt", Content: []byte("# Note\n")},
		{Path: testImportLinkPath, Content: sharedNote},
		{Path: testImportScriptPath, Content: []byte(importScriptContent), Executable: true},
		{Path: testImportBinaryPath, Content: binaryData},
		{Path: ".private/info.txt", Content: []byte("hidden\n")},
	})
	assert.Equal(t, expectedDigest, lock.Entries[0]["content_sha256"])
	source := lock.Entries[0]["source"].(map[string]any)
	assert.Equal(t, "local", source["type"])
	assert.Equal(t, importSourceName, source["path"])
	assert.False(t, f.check().HasErrors(), "check after import errors=%#v", f.check().Errors)
}

func TestImportRejectsUnsafeSourcesBudgetAndCollisionsWithoutWrites(t *testing.T) {
	cases := []struct {
		name     string
		setup    func(t *testing.T, f *fixture, source string)
		wantCode string
	}{
		{
			name: "escaping link",
			setup: func(t *testing.T, f *fixture, source string) {
				require.NoError(t, os.WriteFile(filepath.Join(f.base, "outside.txt"), []byte(payloadSecret), testFileMode))
				require.NoError(t, os.Symlink("../outside.txt", filepath.Join(source, "leak.txt")))
			},
			wantCode: "path.escape",
		},
		{
			name: "directory link",
			setup: func(t *testing.T, _ *fixture, source string) {
				writeExternal(t, source, "real/info.txt", []byte("nested\n"), testFileMode)
				require.NoError(t, os.Symlink("real", filepath.Join(source, "alias")))
			},
			wantCode: "skill.resource_directory_link",
		},
		{
			name: "special file",
			setup: func(t *testing.T, _ *fixture, source string) {
				require.NoError(t, unix.Mkfifo(filepath.Join(source, "pipe"), testFileMode))
			},
			wantCode: testCodeResourceSpecial,
		},
		{
			name: "invalid metadata",
			setup: func(t *testing.T, _ *fixture, source string) {
				writeExternal(t, source, fixtureSkillFileName, []byte("---\nname: bad\n---\n# Missing\n"), testFileMode)
			},
			wantCode: testCodeMetadataDescription,
		},
		{
			name: "payload file budget",
			setup: func(t *testing.T, _ *fixture, source string) {
				for index := 0; index < 1000; index++ {
					writeExternal(t, source, fmt.Sprintf("bulk/file-%04d.txt", index), []byte("x"), testFileMode)
				}
			},
			wantCode: testCodePayloadLimit,
		},
		{
			name: "payload depth budget",
			setup: func(t *testing.T, _ *fixture, source string) {
				deep := ""
				for index := 0; index < 32; index++ {
					deep += fmt.Sprintf("d%d/", index)
				}
				writeExternal(t, source, deep+"deep.txt", []byte("x"), testFileMode)
			},
			wantCode: testCodePayloadLimit,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := prepareResourceFixture(t)
			source := filepath.Join(f.base, importSourceName)
			writeExternal(t, source, fixtureSkillFileName, []byte(importSkillContent), testFileMode)
			testCase.setup(t, f, source)
			beforeTree := f.tree()
			beforeSource := treeSnapshot(t, source)
			report, err := f.importDirectory(skillapp.ImportRequest{Path: source, Scope: testSharedScope})
			require.NoError(t, err)
			require.True(t, report.HasConflicts(), "unsafe import accepted: %#v", report)
			assert.True(t, hasConflictCode(report.Conflicts, testCase.wantCode),
				"conflicts=%#v want %s", report.Conflicts, testCase.wantCode)
			assert.Empty(t, report.Committed)
			assert.Equal(t, beforeTree, f.tree(), "rejected import changed harness tree")
			assert.Equal(t, beforeSource, treeSnapshot(t, source), "rejected import changed source tree")
		})
	}
	t.Run("case collision", func(t *testing.T) {
		f := prepareResourceFixture(t)
		source := filepath.Join(f.base, importSourceName)
		writeExternal(t, source, fixtureSkillFileName, []byte(importSkillContent), testFileMode)
		writeExternal(t, source, "a.txt", []byte("lower\n"), testFileMode)
		writeExternal(t, source, "A.txt", []byte("upper\n"), testFileMode)
		lowerInfo, lowerErr := os.Lstat(filepath.Join(source, "a.txt"))
		require.NoError(t, lowerErr)
		upperInfo, upperErr := os.Lstat(filepath.Join(source, "A.txt"))
		require.NoError(t, upperErr)
		if os.SameFile(lowerInfo, upperInfo) {
			t.Skip("fixture filesystem is case-insensitive")
		}
		beforeTree := f.tree()
		beforeSource := treeSnapshot(t, source)
		report, err := f.importDirectory(skillapp.ImportRequest{Path: source, Scope: testSharedScope})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.resource_case_collision"), testConflictFormat, report.Conflicts)
		assert.Equal(t, beforeTree, f.tree(), "case collision import changed harness tree")
		assert.Equal(t, beforeSource, treeSnapshot(t, source))
	})
	t.Run("invalid inferred id", func(t *testing.T) {
		f := prepareResourceFixture(t)
		source := filepath.Join(f.base, "Bad-Skill")
		writeExternal(t, source, fixtureSkillFileName, []byte(importSkillContent), testFileMode)
		before := f.tree()
		report, err := f.importDirectory(skillapp.ImportRequest{Path: source, Scope: testSharedScope})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.import_id_invalid"), testConflictFormat, report.Conflicts)
		assert.Contains(t, conflictText(report.Conflicts), "--id")
		assert.Equal(t, before, f.tree(), "invalid id import changed tree")
	})
	t.Run("existing target collision", func(t *testing.T) {
		f := prepareResourceFixture(t)
		source := filepath.Join(f.base, importSourceName)
		writeExternal(t, source, fixtureSkillFileName, []byte(importSkillContent), testFileMode)
		f.write("skills/shared/"+importSourceName+"/keep.txt", "keep\n")
		before := f.tree()
		report, err := f.importDirectory(skillapp.ImportRequest{Path: source, Scope: testSharedScope})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(report.Conflicts, "skill.import_target_exists"), testConflictFormat, report.Conflicts)
		assert.Equal(t, before, f.tree(), "target collision import changed tree")
	})
	t.Run("duplicate declaration collision", func(t *testing.T) {
		f := prepareResourceFixture(t)
		source := filepath.Join(f.base, importSourceName)
		writeExternal(t, source, fixtureSkillFileName, []byte(importSkillContent), testFileMode)
		f.write("skills/shared/existing/SKILL.md", validSkillContent(importSourceName, "Existing", "# Existing"))
		report, err := f.declare(importSourceName, testSharedScope, "existing", "", false)
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "existing declare report=%#v", report)
		before := f.tree()
		importReport, err := f.importDirectory(skillapp.ImportRequest{Path: source, Scope: testSharedScope})
		require.NoError(t, err)
		assert.True(t, hasConflictCode(importReport.Conflicts, "skill.duplicate_entry"), testConflictFormat, importReport.Conflicts)
		assert.Equal(t, before, f.tree(), "duplicate import changed tree")
	})
}
