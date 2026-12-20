package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyAndCheckRefuseSelectedRootAndManagedPathSymlinks(t *testing.T) {
	f := newSyncFixture(t)
	outsideRoot := filepath.Join(t.TempDir(), "outside-root")
	writeFile(t, filepath.Join(outsideRoot, "opencode.jsonc"), "{}\n")
	writeFile(t, filepath.Join(outsideRoot, "outside.txt"), "OUTSIDE_SENTINEL\n")
	symlinkRoot := filepath.Join(f.work, applySymlinkRootTarget)
	require.NoError(t, os.Symlink(outsideRoot, symlinkRoot))

	beforeSource := treeSnapshot(t, f.root)
	beforeOutside := treeSnapshot(t, outsideRoot)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, applySymlinkRootTarget,
	)
	require.Equal(t, 1, code, "symlink root apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Contains(t, stdout, applyLogicalNamespace)
	assert.Equal(t, beforeSource, treeSnapshot(t, f.root), "symlink root apply changed harness")
	assert.Equal(t, beforeOutside, treeSnapshot(t, outsideRoot), "symlink root apply wrote outside target")

	code, stdout, stderr = f.run(
		testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, applySymlinkRootTarget,
	)
	require.Equal(t, 1, code, "symlink root check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Equal(t, beforeOutside, treeSnapshot(t, outsideRoot), "symlink root check wrote outside target")

	parentTarget := filepath.Join(f.work, "symlink-parent-target")
	require.NoError(t, os.MkdirAll(parentTarget, 0o755))
	require.NoError(t, os.Symlink(outsideRoot, filepath.Join(parentTarget, applyAgentsDir)))
	code, stdout, stderr = f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, "symlink-parent-target",
	)
	require.Equal(t, 1, code, "symlink parent apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Contains(t, stdout, applyArchitectDiagnosticPath)
	entries, err := os.ReadDir(parentTarget)
	require.NoError(t, err)
	require.Len(t, entries, 1)
	assert.Equal(t, applyAgentsDir, entries[0].Name())
	linkInfo, err := os.Lstat(filepath.Join(parentTarget, applyAgentsDir))
	require.NoError(t, err)
	assert.NotZero(t, linkInfo.Mode()&os.ModeSymlink, "symlink parent was replaced or followed")
	assert.Equal(t, beforeOutside, treeSnapshot(t, outsideRoot), "symlink parent apply wrote outside target")
}

func TestApplyAndCheckRefuseOverlappingSelectedRootsWithoutWrites(t *testing.T) {
	cases := []struct {
		name      string
		targetRel string
	}{
		{
			name:      "source child",
			targetRel: filepath.ToSlash(filepath.Join(syncHarnessDir, "overlap-child")),
		},
		{
			name: "staging descendant",
			targetRel: filepath.ToSlash(filepath.Join(
				syncHarnessDir, syncStateFolder, syncStagingFolder, syncStageAdapter, "overlap-child",
			)),
		},
		{name: "containing parent", targetRel: "."},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncFixture(t)
			beforeWork := treeSnapshot(t, f.work)
			beforeRoot := treeSnapshot(t, f.root)
			code, stdout, stderr := f.run(
				testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, testCase.targetRel,
			)
			require.Equal(t, 1, code, "check overlap exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, "[opencode.overlap]")
			assert.Contains(t, stdout, applyLogicalNamespace)
			assert.Equal(t, beforeWork, treeSnapshot(t, f.work), "check overlap changed work tree")
			assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "check overlap changed harness")

			code, stdout, stderr = f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, testCase.targetRel,
			)
			require.Equal(t, 1, code, "apply overlap exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Contains(t, stdout, "[opencode.overlap]")
			assert.Contains(t, stdout, applyLogicalNamespace)
			assert.Equal(t, beforeWork, treeSnapshot(t, f.work), "apply overlap changed work tree")
			assert.Equal(t, beforeRoot, treeSnapshot(t, f.root), "apply overlap changed harness")
		})
	}
}
