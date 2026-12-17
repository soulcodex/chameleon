package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	initOutsideLine     = "outside line\n"
	initOutsideSentinel = "outside-sentinel.txt"
)

func TestInitDryRunCreatesNothingForAbsentAndExistingRoots(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	work, restricted := newCLIWorkspace(t)
	code, stdout, stderr := runPublicCLI(t, binary, work, restricted,
		testInit, "new-harness", testDryRunFlag, testFormatFlag, mcpJSONFormat)
	require.Equal(t, 0, code, "absent dry-run = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "\"dry_run\": true")
	assert.Contains(t, stdout, "\"kind\": \"directory\"")
	_, err := os.Lstat(filepath.Join(work, "new-harness"))
	assert.True(t, os.IsNotExist(err), "dry-run created absent root: %v", err)
	entries, err := os.ReadDir(work)
	require.NoError(t, err)
	assert.Empty(t, entries, "dry-run created parent entries")
	root := filepath.Join(work, initExistingDir)
	writeFile(t, filepath.Join(root, initKeepFile), "KEEP")
	writeFile(t, filepath.Join(root, testAgentsFile), "# Existing\n")
	before := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testInit, initExistingDir, testDryRunFlag)
	require.Equal(t, 0, code, "existing dry-run = exit %d stdout %q stderr %q", code, stdout, stderr)
	require.Empty(t, stderr)
	assert.Contains(t, stdout, "Dry run: true")
	assert.NotContains(t, stdout, "directory .")
	assert.Equal(t, before, treeSnapshot(t, root), "dry-run changed existing tree")
}

func TestInitRefusesConflictsWithoutChangingTree(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	testCases := []struct {
		name       string
		setup      func(t *testing.T, root string)
		wantCode   string
		wantPath   string
		wantExtras []string
	}{
		{
			name: "existing manifest",
			setup: func(t *testing.T, root string) {
				writeFile(t, filepath.Join(root, testManifestFile), initManifestAPI)
			},
			wantCode: "init.manifest_exists",
			wantPath: "chameleon.yaml",
		},
		{
			name: "existing lock",
			setup: func(t *testing.T, root string) {
				writeFile(t, filepath.Join(root, initLockName), "{\"schema_version\":1,\"entries\":[]}\n")
			},
			wantCode: "init.lock_exists",
			wantPath: "chameleon.skills.lock.json",
		},
		{
			name: "malformed markers",
			setup: func(t *testing.T, root string) {
				writeFile(t, filepath.Join(root, testAgentsFile),
					"USER_SENTINEL\n<!-- chameleon:router:start -->\n<!-- chameleon:router:start -->\n")
			},
			wantCode: "init.markers_malformed",
			wantPath: "AGENTS.md",
		},
		{
			name: "unmanaged router",
			setup: func(t *testing.T, root string) {
				writeFile(t, filepath.Join(root, testAgentsFile), "USER_SENTINEL\n")
				writeFile(t, filepath.Join(root, testRouterFile), "# Hand written\n")
			},
			wantCode: "init.router_unmanaged",
			wantPath: "ROUTER.md",
		},
		{
			name: "over budget proposed agents",
			setup: func(t *testing.T, root string) {
				writeFile(t, filepath.Join(root, testAgentsFile), strings.Repeat(initOutsideLine, 296))
			},
			wantCode:   "markdown.over_line_limit",
			wantPath:   "AGENTS.md",
			wantExtras: []string{"301", "300"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			work, restricted := newCLIWorkspace(t)
			root := filepath.Join(work, testHarnessDir)
			require.NoError(t, os.Mkdir(root, 0o755))
			testCase.setup(t, root)
			before := treeSnapshot(t, root)
			code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
			require.Equal(t, 1, code, "conflict = exit %d stdout %q stderr %q", code, stdout, stderr)
			require.Empty(t, stderr)
			want := "[" + testCase.wantCode + "] " + testCase.wantPath
			assert.Contains(t, stdout, want)
			assert.Contains(t, stdout, "Committed (0):")
			for _, extra := range testCase.wantExtras {
				assert.Contains(t, stdout, extra)
			}
			assert.Equal(t, before, treeSnapshot(t, root), "conflict changed tree")
		})
	}
}

func TestInitRefusesFinalSymlinkTargets(t *testing.T) {
	binary := buildTestCLI(t, testCLIIdentity{
		version: testCLIVersion, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
	for _, targetName := range []string{testAgentsFile, testRouterFile, initIgnoreName} {
		t.Run(targetName, func(t *testing.T) {
			work, restricted := newCLIWorkspace(t)
			root := filepath.Join(work, testHarnessDir)
			require.NoError(t, os.Mkdir(root, 0o755))
			writeFile(t, filepath.Join(work, initOutsideSentinel), "OUTSIDE_SENTINEL")
			require.NoError(t, os.Symlink(filepath.Join("..", initOutsideSentinel), filepath.Join(root, targetName)))
			before := treeSnapshot(t, root)
			code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
			require.Equal(t, 1, code, "symlink target = exit %d stdout %q stderr %q", code, stdout, stderr)
			require.Empty(t, stderr)
			assert.Contains(t, stdout, "[init.target_not_regular] "+targetName)
			assert.Equal(t, before, treeSnapshot(t, root), "symlink conflict changed tree")
			assert.Equal(t, "OUTSIDE_SENTINEL", readFile(t, filepath.Join(work, initOutsideSentinel)))
			info, err := os.Lstat(filepath.Join(root, targetName))
			require.NoError(t, err)
			assert.NotZero(t, info.Mode()&os.ModeSymlink)
		})
	}
}
