package cli_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	testSchemaRef    = "0123456789abcdef0123456789abcdef01234567"
	testRootFlag     = "--root"
	testFormatFlag   = "--format"
	testPathFlag     = "--path"
	testDryRunFlag   = "--dry-run"
	testMarkdown     = "markdown"
	testHarnessDir   = "harness"
	testGuidance     = "guidance"
	testManifestFile = "chameleon.yaml"
	testRouterFile   = "ROUTER.md"
	testAgentsFile   = "AGENTS.md"
	testDraftRule    = "guidance/ddd/go.md"
	testActiveRule   = "guidance/ddd/active.md"
	testMemberGo     = "ddd/go.md"
	testMemberActive = "ddd/active.md"
	testBodySentinel = "CLI_ACTIVE_BODY_SENTINEL"
	testGoName       = "go"
	testPathDdd      = "ddd"
	testCommitted    = "Committed ("
	testDryRunText   = "Dry run: true"
	testErrorsZero   = "Errors (0)"
	testWarningsZero = "Warnings (0)"
	testSyncCommand  = "sync"
	testDelete       = "delete"
	testAdd          = "add"
	testCheck        = "check"
	testRules        = "rules"
	testInit         = "init"
	testMkdirWorkFmt = "mkdir work: %v"
	testInitExitFmt  = "init = exit %d stdout %q stderr %q"
	testActiveSource = "---\ntype: Guidance\nstatus: stable\ndescription: CLI active guidance\n" +
		"x-chameleon-when: [Writing prose]\nx-chameleon-unless: []\n---\n" + testBodySentinel + "\n"
	testErrorPrefix    = "Error:"
	testDeleteExitFmt  = "delete = exit %d stdout %q stderr %q"
	testCLIVersion     = "0.1.0"
	testDevIdentity    = "dev"
	testReleaseChannel = "release"
	testEmptyLockJSON  = "{\"schema_version\":1,\"entries\":[]}\n"
	testRunArgsFormat  = "run %v: %v"
	testDoctorName     = "doctor"
	testHomeEnv        = "HOME"
	testXDGConfigEnv   = "XDG_CONFIG_HOME"
	testChangedHarness = "%s changed harness"
	testChangedTarget  = "%s changed target"
)

type testCLIIdentity struct {
	version         string
	source          string
	channel         string
	schemaSourceRef string
}

func buildCLI(t *testing.T, binary string) {
	t.Helper()
	buildCLIWithIdentity(t, binary, testCLIIdentity{
		version: testDevIdentity, source: testDevIdentity, channel: testDevIdentity, schemaSourceRef: testSchemaRef,
	})
}

func buildCLIWithIdentity(t *testing.T, binary string, identity testCLIIdentity) {
	t.Helper()
	moduleRoot, err := os.Getwd()
	require.NoError(t, err)
	for {
		if _, statErr := os.Stat(filepath.Join(moduleRoot, "go.mod")); statErr == nil {
			break
		}
		parent := filepath.Dir(moduleRoot)
		require.NotEqual(t, parent, moduleRoot, "go.mod not found for CLI build")
		moduleRoot = parent
	}
	goBin, err := exec.LookPath("go")
	require.NoError(t, err)
	const buildVersionPath = "github.com/soulcodex/chameleon/internal/pkg/buildversion"
	ldflags := []string{
		"-X " + buildVersionPath + ".version=" + identity.version,
		"-X " + buildVersionPath + ".source=" + identity.source,
		"-X " + buildVersionPath + ".channel=" + identity.channel,
		"-X " + buildVersionPath + ".schemaSourceRef=" + identity.schemaSourceRef,
	}
	command := exec.Command(goBin, "build", "-ldflags", strings.Join(ldflags, " "), "-o", binary, "./cmd/chameleon")
	command.Dir = moduleRoot
	output, err := command.CombinedOutput()
	require.NoError(t, err, "build CLI: %v\n%s", err, output)
}

func buildTestCLI(t *testing.T, identity testCLIIdentity) string {
	t.Helper()
	binary := filepath.Join(t.TempDir(), mcpTestBinaryName)
	buildCLIWithIdentity(t, binary, identity)
	return binary
}

func newCLIWorkspace(t *testing.T) (string, string) {
	t.Helper()
	return t.TempDir(), t.TempDir()
}

func runPublicCLI(t *testing.T, binary, work, restricted string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	command := exec.Command(binary, args...)
	command.Dir = work
	command.Env = []string{
		"PATH=" + restricted,
		"HOME=" + t.TempDir(),
		"TMPDIR=" + restricted,
	}
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if err == nil {
		return 0, stdout.String(), stderr.String()
	}
	var exitErr *exec.ExitError
	require.True(t, errors.As(err, &exitErr), testRunArgsFormat, args, err)
	return exitErr.ExitCode(), stdout.String(), stderr.String()
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func treeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		info, infoErr := entry.Info()
		if infoErr != nil {
			return infoErr
		}
		if entry.IsDir() {
			snapshot[rel] = "dir:" + info.Mode().Perm().String()
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		snapshot[rel] = info.Mode().Type().String() + ":" + info.Mode().Perm().String() + ":" + string(data)
		return nil
	})
	require.NoError(t, err)
	return snapshot
}
