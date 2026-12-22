package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCheckAndApplyRefuseOwnedTargetModeDriftWithoutWrites(t *testing.T) {
	cases := []struct {
		name        string
		rel         string
		driftedMode os.FileMode
		diagnostic  string
	}{
		{
			name:        "owned executable file",
			rel:         applySkillsDir + "/" + applySharedCommon + "/bin/tool.sh",
			driftedMode: 0o644,
			diagnostic:  "native/opencode/" + applySkillsDir + "/" + applySharedCommon + "/bin/tool.sh",
		},
		{
			name:        "owned skill directory",
			rel:         applySkillsDir + "/" + applySharedCommon,
			driftedMode: 0o750,
			diagnostic:  "native/opencode/" + applySkillsDir + "/" + applySharedCommon,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f := newSyncFixture(t)
			targetRel := "mode-drift-target"
			target := filepath.Join(f.work, targetRel)
			code, stdout, stderr := f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 0, code, applyInitialExitFormat, code, stdout, stderr)

			driftedPath := filepath.Join(target, filepath.FromSlash(testCase.rel))
			require.NoError(t, os.Chmod(driftedPath, testCase.driftedMode))
			driftedTarget := treeSnapshot(t, target)
			driftedRoot := treeSnapshot(t, f.root)
			receiptPath := findReceiptFile(t, f.root, syncStateFolder)
			originalReceipt := readFile(t, receiptPath)

			code, stdout, stderr = f.run(
				testCheck, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "mode drift check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, applyOwnedModifiedFinding)
			assert.Contains(t, stdout, testCase.diagnostic)
			assert.Equal(t, driftedTarget, treeSnapshot(t, target), "check mode drift repaired target")
			assert.Equal(t, driftedRoot, treeSnapshot(t, f.root), "check mode drift changed harness")
			assert.Equal(t, originalReceipt, readFile(t, receiptPath), "check mode drift rewrote receipt")

			code, stdout, stderr = f.run(
				testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, targetRel,
			)
			require.Equal(t, 1, code, "mode drift apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
			assert.Contains(t, stdout, applyOwnedModifiedFinding)
			assert.Contains(t, stdout, testCase.diagnostic)
			assert.Equal(t, driftedTarget, treeSnapshot(t, target), "apply mode drift repaired target")
			assert.Equal(t, driftedRoot, treeSnapshot(t, f.root), "apply mode drift changed harness")
			assert.Equal(t, originalReceipt, readFile(t, receiptPath), "apply mode drift rewrote receipt")
			info, err := os.Lstat(driftedPath)
			require.NoError(t, err)
			if info.Mode()&os.ModeSymlink != 0 {
				backing := symlinkTarget(t, driftedPath)
				backingInfo, statErr := os.Lstat(backing)
				require.NoError(t, statErr)
				assert.Equal(t, testCase.driftedMode, backingInfo.Mode().Perm(), "backing mode drift was silently repaired")
			} else {
				assert.Equal(t, testCase.driftedMode, info.Mode().Perm(), "mode drift was silently repaired")
			}
		})
	}
}
