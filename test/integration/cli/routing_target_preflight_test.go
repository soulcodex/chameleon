package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	testAgentsFile      = "AGENTS.md"
	testOmitRouterFlag  = "--omit-router-file"
	testCandidate       = "candidate"
	testOutsideName     = "outside"
	testOutsideSentinel = "sentinel.md"
	testOutsideContent  = "OUTSIDE_ROUTING_TARGET_SENTINEL\n"
	testTargetDirKeep   = "keep.txt"
	testTargetDirBody   = "TARGET_DIRECTORY_SENTINEL\n"
	testDryRunFalse     = "Dry run: false"
	testConflictHeader  = "Conflicts (1):"
	testTargetConflict  = "[init.target_not_regular] "
	testProposedZero    = "Proposed (0):\n  none\n"
	testCommittedZero   = "Committed (0):\n  none\n"
	testFailedZero      = "Failed (0):\n  none\n"
	testRemainingZero   = "Remaining (0):\n  none\n"
)

func TestRoutingTargetPreflightPublicCLI(t *testing.T) {
	binary := filepath.Join(t.TempDir(), mcpTestBinaryName)
	buildCLI(t, binary)
	testCases := []struct {
		name          string
		inline        bool
		target        string
		symlink       bool
		command       []string
		prepareDelete bool
	}{
		{
			name: "inline agents symlink", inline: true, target: testAgentsFile, symlink: true,
			command: []string{testRules, testAdd, testCandidate},
		},
		{
			name: "agents nonregular directory", inline: false, target: testAgentsFile,
			command: []string{testRules, testSyncCommand},
		},
		{
			name: "router symlink", inline: false, target: testRouterFile, symlink: true,
			command:       []string{testRules, testDelete, testGoName, testPathFlag, testPathDdd},
			prepareDelete: true,
		},
		{
			name: "inline router nonregular directory", inline: true, target: testRouterFile,
			command: []string{testRules, testAdd, testCandidate},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			base := t.TempDir()
			work := filepath.Join(base, mcpWorkDirName)
			require.NoError(t, os.Mkdir(work, 0o755))
			restricted := filepath.Join(base, mcpRestrictedDirName)
			require.NoError(t, os.Mkdir(restricted, 0o755))
			root := filepath.Join(work, testHarnessDir)
			outside := filepath.Join(work, testOutsideName)
			require.NoError(t, os.Mkdir(outside, 0o755))
			writeFile(t, filepath.Join(outside, testOutsideSentinel), testOutsideContent)

			initArgs := []string{testInit, testHarnessDir}
			if testCase.inline {
				initArgs = append(initArgs, testOmitRouterFlag)
			}
			code, stdout, stderr := runPublicCLI(t, binary, work, restricted, initArgs...)
			require.Equal(t, 0, code, "init stdout=%q stderr=%q", stdout, stderr)
			require.Empty(t, stderr)
			require.Contains(t, stdout, testCommitted)

			if testCase.prepareDelete {
				code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
					testRules, testAdd, testGoName, testPathFlag, testPathDdd, testRootFlag, testHarnessDir)
				require.Equal(t, 0, code, "add stdout=%q stderr=%q", stdout, stderr)
				require.Empty(t, stderr)
				require.Contains(t, stdout, testCommitted)
			}

			targetPath := filepath.Join(root, testCase.target)
			if _, err := os.Lstat(targetPath); err == nil {
				require.NoError(t, os.Remove(targetPath))
			} else {
				require.True(t, errors.Is(err, os.ErrNotExist), "lstat target: %v", err)
			}
			linkTarget := filepath.Join("..", testOutsideName, testOutsideSentinel)
			if testCase.symlink {
				require.NoError(t, os.Symlink(linkTarget, targetPath))
			} else {
				require.NoError(t, os.Mkdir(targetPath, 0o755))
				writeFile(t, filepath.Join(targetPath, testTargetDirKeep), testTargetDirBody)
			}

			beforeRoot := treeSnapshot(t, root)
			beforeOutside := treeSnapshot(t, outside)
			if testCase.symlink {
				info, err := os.Lstat(targetPath)
				require.NoError(t, err)
				require.True(t, info.Mode()&os.ModeSymlink != 0)
				gotLink, err := os.Readlink(targetPath)
				require.NoError(t, err)
				require.Equal(t, linkTarget, gotLink)
			}

			for _, dryRun := range []bool{true, false} {
				args := append(append([]string{}, testCase.command...), testRootFlag, testHarnessDir)
				if dryRun {
					args = append(args, testDryRunFlag)
				}
				code, stdout, stderr = runPublicCLI(t, binary, work, restricted, args...)
				require.Equal(t, 1, code, "args=%v stdout=%q stderr=%q", args, stdout, stderr)
				require.Empty(t, stderr)
				wantDryRun := testDryRunFalse
				if dryRun {
					wantDryRun = testDryRunText
				}
				require.Contains(t, stdout, wantDryRun)
				require.Contains(t, stdout, testConflictHeader)
				require.Contains(t, stdout, testTargetConflict+testCase.target)
				require.Contains(t, stdout, testProposedZero)
				require.Contains(t, stdout, testCommittedZero)
				require.Contains(t, stdout, testFailedZero)
				require.Contains(t, stdout, testRemainingZero)
				assert.Equal(t, beforeRoot, treeSnapshot(t, root), "root changed for dry_run=%t", dryRun)
				assert.Equal(t, beforeOutside, treeSnapshot(t, outside), "outside changed for dry_run=%t", dryRun)
				if testCase.symlink {
					info, err := os.Lstat(targetPath)
					require.NoError(t, err)
					assert.True(t, info.Mode()&os.ModeSymlink != 0)
					gotLink, err := os.Readlink(targetPath)
					require.NoError(t, err)
					assert.Equal(t, linkTarget, gotLink)
				}
			}
		})
	}
}
