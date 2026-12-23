package cli_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testLinkedRootName = "linked-root"

func TestInitRefusesSymlinkRootAndParentWithoutOutsideCreation(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	t.Run("target root symlink", func(t *testing.T) {
		work, restricted := newCLIWorkspace(t)
		outside := t.TempDir()
		writeFile(t, filepath.Join(outside, "keep.txt"), "OUTSIDE_KEEP\n")
		linkPath := filepath.Join(work, testLinkedRootName)
		require.NoError(t, os.Symlink(outside, linkPath))
		beforeOutside := treeSnapshot(t, outside)
		code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testLinkedRootName)
		require.Equal(t, 2, code, "init symlink root = exit %d stdout %q stderr %q", code, stdout, stderr)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, testErrorPrefix)
		assert.Equal(t, beforeOutside, treeSnapshot(t, outside), "symlink root created outside content")
		entries, err := os.ReadDir(work)
		require.NoError(t, err)
		require.Len(t, entries, 1)
		assert.Equal(t, testLinkedRootName, entries[0].Name())
		info, err := os.Lstat(linkPath)
		require.NoError(t, err)
		assert.NotZero(t, info.Mode()&os.ModeSymlink)
		gotTarget, err := os.Readlink(linkPath)
		require.NoError(t, err)
		assert.Equal(t, outside, gotTarget)
	})

	t.Run("immediate parent symlink", func(t *testing.T) {
		work, restricted := newCLIWorkspace(t)
		outside := t.TempDir()
		writeFile(t, filepath.Join(outside, "keep.txt"), "OUTSIDE_KEEP\n")
		linkPath := filepath.Join(work, "linked-parent")
		require.NoError(t, os.Symlink(outside, linkPath))
		beforeOutside := treeSnapshot(t, outside)
		code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, "linked-parent/harness")
		require.Equal(t, 2, code, "init symlink parent = exit %d stdout %q stderr %q", code, stdout, stderr)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, testErrorPrefix)
		assert.Equal(t, beforeOutside, treeSnapshot(t, outside), "symlink parent created outside content")
		_, err := os.Lstat(filepath.Join(outside, "harness"))
		assert.True(t, errors.Is(err, os.ErrNotExist), "symlink parent created harness outside: %v", err)
		entries, err := os.ReadDir(work)
		require.NoError(t, err)
		require.Len(t, entries, 1)
		assert.Equal(t, "linked-parent", entries[0].Name())
		gotTarget, err := os.Readlink(linkPath)
		require.NoError(t, err)
		assert.Equal(t, outside, gotTarget)
	})
}

func TestInitRejectsAmbiguousRootAndMissingOwnedRouter(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	t.Run("positional and explicit root", func(t *testing.T) {
		work, restricted := newCLIWorkspace(t)
		before := treeSnapshot(t, work)
		code, stdout, stderr := runPublicCLI(t, binary, work, restricted,
			testInit, "target", testRootFlag, "other")
		require.Equal(t, 2, code, "ambiguous root = exit %d stdout %q stderr %q", code, stdout, stderr)
		assert.Empty(t, stdout)
		assert.Contains(t, stderr, testErrorPrefix)
		assert.Contains(t, stderr, "positional path and --root")
		assert.Equal(t, before, treeSnapshot(t, work), "ambiguous root changed work tree")
	})

	t.Run("missing owned router", func(t *testing.T) {
		baselineWork, baselineRestricted := newCLIWorkspace(t)
		code, stdout, stderr := runPublicCLI(t, binary, baselineWork, baselineRestricted, testInit, "baseline")
		require.Equal(t, 0, code, "baseline init = exit %d stdout %q stderr %q", code, stdout, stderr)
		require.Empty(t, stderr)
		agents := readFile(t, filepath.Join(baselineWork, "baseline", testAgentsFile))

		work, restricted := newCLIWorkspace(t)
		root := filepath.Join(work, testHarnessDir)
		require.NoError(t, os.Mkdir(root, 0o755))
		writeFile(t, filepath.Join(root, testAgentsFile), agents)
		before := treeSnapshot(t, root)
		code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
		require.Equal(t, 1, code, "missing router init = exit %d stdout %q stderr %q", code, stdout, stderr)
		require.Empty(t, stderr)
		assert.Contains(t, stdout, "[init.router_missing] "+testRouterFile)
		assert.Contains(t, stdout, "Committed (0):")
		assert.Equal(t, before, treeSnapshot(t, root), "missing router conflict changed tree")
	})
}
