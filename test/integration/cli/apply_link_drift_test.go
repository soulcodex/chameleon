package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckAndApplyRefuseOwnedTargetLinkAndBackingDriftWithoutRepair(t *testing.T) {
	const (
		externalSentinel = "EXTERNAL_LINK_SENTINEL\n"
		nativeAgentPath  = "native/opencode/agents/architect.md"
	)
	cases := []struct {
		name   string
		code   string
		path   string
		mutate func(t *testing.T, target, pairRoot, backing, external string)
	}{
		{
			name: "retargeted native link",
			code: applyOwnedModifiedFinding, path: nativeAgentPath,
			mutate: func(t *testing.T, target, _, _, external string) {
				t.Helper()
				agent := filepath.Join(target, applyAgentsDir, applyArchitectFile)
				require.NoError(t, os.Remove(agent))
				require.NoError(t, os.Symlink(external, agent))
			},
		},
		{
			name: "missing backing file",
			code: "[opencode.owned_missing]", path: nativeAgentPath,
			mutate: func(t *testing.T, _, _, backing, _ string) {
				t.Helper()
				require.NoError(t, os.Remove(backing))
			},
		},
		{
			name: "modified backing bytes",
			code: applyOwnedModifiedFinding, path: nativeAgentPath,
			mutate: func(t *testing.T, _, _, backing, _ string) {
				t.Helper()
				require.NoError(t, os.WriteFile(backing, []byte("TAMPERED_BACKING\n"), 0o644))
			},
		},
		{
			name: "modified backing mode",
			code: applyOwnedModifiedFinding, path: nativeAgentPath,
			mutate: func(t *testing.T, _, _, backing, _ string) {
				t.Helper()
				require.NoError(t, os.Chmod(backing, 0o755))
			},
		},
		{
			name: "unknown backing file",
			code: applyCollisionFinding, path: "native/opencode/agents/extra.txt",
			mutate: func(t *testing.T, _, pairRoot, _, _ string) {
				t.Helper()
				writeFile(t, filepath.Join(pairRoot, applyAgentsDir, "extra.txt"), "EXTRA\n")
			},
		},
		{
			name: "unknown backing empty directory",
			code: applyCollisionFinding, path: "native/opencode/extra-dir",
			mutate: func(t *testing.T, _, pairRoot, _, _ string) {
				t.Helper()
				require.NoError(t, os.Mkdir(filepath.Join(pairRoot, "extra-dir"), 0o700))
			},
		},
		{
			name: "unknown native link",
			code: applyPathConflictFinding, path: "native/opencode/agents/unknown.md",
			mutate: func(t *testing.T, target, _, _, external string) {
				t.Helper()
				require.NoError(t, os.Symlink(external,
					filepath.Join(target, applyAgentsDir, "unknown.md")))
			},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncFixture(t)
			targetRel := "drift-target"
			target := filepath.Join(f.work, targetRel)
			external := filepath.Join(f.work, "external-link-target.txt")
			writeFile(t, external, externalSentinel)
			code, stdout, stderr := f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
			backing := symlinkTarget(t, filepath.Join(target, applyAgentsDir, applyArchitectFile))
			pairRoot := filepath.Dir(filepath.Dir(backing))
			testCase.mutate(t, target, pairRoot, backing, external)
			beforeTarget := rawTreeSnapshot(t, target)
			beforeRoot := rawTreeSnapshot(t, f.root)
			beforeExternal := readFile(t, external)
			for _, args := range [][]string{
				{testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel},
				{testDoctorName, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel},
				{testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel},
			} {
				code, stdout, stderr = f.run(args...)
				require.Equal(t, 1, code, "%v exit=%d stdout=%q stderr=%q", args, code, stdout, stderr)
				assert.Contains(t, stdout, testCase.code)
				assert.Contains(t, stdout, testCase.path)
				assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "%v changed target", args)
				assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "%v changed root", args)
				assert.Equal(t, beforeExternal, readFile(t, external), "%v changed external target", args)
			}
		})
	}
}

func TestApplyRefusesUnmanagedNativeLinkAndUnownedBackingTree(t *testing.T) {
	const externalSentinel = "UNMANAGED_LINK_SENTINEL\n"
	f := newSyncFixture(t)
	external := filepath.Join(f.work, "unmanaged-external.txt")
	writeFile(t, external, externalSentinel)
	targetRel := "unmanaged-link-target"
	target := filepath.Join(f.work, targetRel)
	agentPath := filepath.Join(target, applyAgentsDir, applyArchitectFile)
	require.NoError(t, os.MkdirAll(filepath.Dir(agentPath), 0o755))
	require.NoError(t, os.Symlink(external, agentPath))
	beforeRoot := rawTreeSnapshot(t, f.root)
	beforeTarget := rawTreeSnapshot(t, target)
	code, stdout, stderr := f.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
	)
	require.Equal(t, 1, code, "unmanaged link apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyPathConflictFinding)
	assert.Contains(t, stdout, applyArchitectDiagnosticPath)
	assert.Equal(t, beforeRoot, rawTreeSnapshot(t, f.root), "unmanaged link apply changed root")
	assert.Equal(t, beforeTarget, rawTreeSnapshot(t, target), "unmanaged link apply changed target")
	assert.Equal(t, externalSentinel, readFile(t, external))

	clean := newSyncFixture(t)
	cleanTargetRel := "unowned-backing-target"
	cleanTarget := filepath.Join(clean.work, cleanTargetRel)
	code, stdout, stderr = clean.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, cleanTargetRel,
	)
	require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)
	pairRoot := filepath.Dir(filepath.Dir(symlinkTarget(t, filepath.Join(cleanTarget, applyAgentsDir, applyArchitectFile))))
	require.NoError(t, os.Remove(findReceiptFile(t, clean.root, syncStateFolder)))
	require.NoError(t, os.RemoveAll(cleanTarget))
	beforeClean := rawTreeSnapshot(t, clean.root)
	code, stdout, stderr = clean.run(
		testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, cleanTargetRel,
	)
	require.Equal(t, 1, code, "unowned backing apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Contains(t, stdout, applyCollisionFinding)
	assert.Contains(t, stdout, applyLogicalNamespace)
	assert.Equal(t, beforeClean, rawTreeSnapshot(t, clean.root), "unowned backing apply changed root")
	_, err := os.Lstat(cleanTarget)
	assert.True(t, os.IsNotExist(err), "unowned backing apply created target root")
	_, err = os.Lstat(pairRoot)
	require.NoError(t, err)
}
