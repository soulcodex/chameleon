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
)

func TestRulesRestrictedPathPublicCLIJourney(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, "chameleon-test")
	buildCLI(t, binary)
	work := filepath.Join(base, "work")
	if err := os.Mkdir(work, 0o755); err != nil {
		t.Fatalf(testMkdirWorkFmt, err)
	}
	restricted := filepath.Join(base, "restricted-path")
	if err := os.Mkdir(restricted, 0o755); err != nil {
		t.Fatalf("mkdir restricted path: %v", err)
	}
	root := filepath.Join(work, testHarnessDir)

	code, stdout, stderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf(testInitExitFmt, code, stdout, stderr)
	}
	manifestPath := filepath.Join(root, testManifestFile)
	initManifest := readFile(t, manifestPath)
	customManifest := strings.Replace(initManifest, "  rules:\n    folder: rules\n", "  rules:\n    folder: "+testGuidance+"\n", 1)
	if customManifest == initManifest {
		t.Fatalf("init manifest did not contain default rules folder:\n%s", initManifest)
	}
	writeFile(t, manifestPath, customManifest)

	beforeDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testAdd, testGoName, testPathFlag, testPathDdd, testFormatFlag, testMarkdown, testDryRunFlag, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testDryRunText) ||
		!strings.Contains(stdout, "create "+testDraftRule) || !strings.Contains(stdout, "replace "+testManifestFile) {
		t.Fatalf("dry-run add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertTreeEqual(t, beforeDry, treeSnapshot(t, root), "dry-run add changed tree")

	for _, testCase := range []struct {
		args []string
		want string
	}{
		{args: []string{testRules, testAdd, testGoName, testPathFlag, "bad..path", testRootFlag, testHarnessDir}, want: "Error:"},
		{args: []string{testRules, testAdd, testGoName, testFormatFlag, "json", testRootFlag, testHarnessDir}, want: "supports only markdown"},
	} {
		code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCase.args...)
		if code != 2 || stdout != "" || !strings.Contains(stderr, testCase.want) {
			t.Fatalf("invalid invocation %v = exit %d stdout %q stderr %q", testCase.args, code, stdout, stderr)
		}
		assertTreeEqual(t, beforeDry, treeSnapshot(t, root), "invalid invocation changed tree")
	}

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testAdd, testGoName, testPathFlag, testPathDdd, testFormatFlag, testMarkdown, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	draft := readFile(t, filepath.Join(root, testDraftRule))
	if !strings.Contains(draft, "type: Guidance") || !strings.Contains(draft, "status: draft") {
		t.Fatalf("draft source = %q", draft)
	}
	manifest := readFile(t, manifestPath)
	if !strings.Contains(manifest, "path: "+testMemberGo) || strings.Contains(manifest, testGuidance+"/"+testMemberGo) {
		t.Fatalf("manifest membership = %q", manifest)
	}
	if strings.Contains(readFile(t, filepath.Join(root, testRouterFile)), testMemberGo) {
		t.Fatal("draft entered router")
	}

	beforeRepeat := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testAdd, testGoName, testPathFlag, testPathDdd, testRootFlag, testHarnessDir)
	if code != 1 || stderr != "" || !strings.Contains(stdout, "Conflicts (") {
		t.Fatalf("repeat add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertTreeEqual(t, beforeRepeat, treeSnapshot(t, root), "repeat add conflict changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, "Warnings (1)") ||
		!strings.Contains(stdout, "[rule.draft]") || !strings.Contains(stdout, testDraftRule) ||
		!strings.Contains(stdout, testErrorsZero) {
		t.Fatalf("check after add = exit %d stdout %q stderr %q", code, stdout, stderr)
	}

	writeFile(t, filepath.Join(root, testActiveRule), testActiveSource)
	beforeSyncDry := treeSnapshot(t, root)
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testSyncCommand, testPathFlag, testPathDdd, testDryRunFlag, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testDryRunText) ||
		!strings.Contains(stdout, "replace "+testManifestFile) || !strings.Contains(stdout, "replace "+testRouterFile) {
		t.Fatalf("dry-run sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	assertTreeEqual(t, beforeSyncDry, treeSnapshot(t, root), "dry-run sync changed tree")

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testSyncCommand, testPathFlag, testPathDdd, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("sync = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if !strings.Contains(readFile(t, manifestPath), "path: "+testMemberActive) {
		t.Fatalf("sync manifest missing active membership:\n%s", readFile(t, manifestPath))
	}
	router := readFile(t, filepath.Join(root, testRouterFile))
	activeLink := "[guidance/ddd/active.md](guidance/ddd/active.md)"
	if !strings.Contains(router, activeLink) || strings.Contains(router, testBodySentinel) {
		t.Fatalf("router after sync:\n%s", router)
	}
	if readFile(t, filepath.Join(root, testActiveRule)) != testActiveSource {
		t.Fatal("sync changed active source bytes")
	}

	code, stdout, stderr = runPublicCLI(t, binary, work, restricted,
		testRules, testDelete, testGoName, testPathFlag, testPathDdd, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testCommitted) {
		t.Fatalf("delete = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
	if _, err := os.Lstat(filepath.Join(root, testDraftRule)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("delete kept draft source: %v", err)
	}
	if info, err := os.Lstat(filepath.Join(root, testGuidance, testPathDdd)); err != nil || !info.IsDir() {
		t.Fatalf("delete removed parent directory: info=%v err=%v", info, err)
	}
	if strings.Contains(readFile(t, manifestPath), testMemberGo) ||
		!strings.Contains(readFile(t, manifestPath), testMemberActive) {
		t.Fatalf("manifest after delete:\n%s", readFile(t, manifestPath))
	}
	if readFile(t, filepath.Join(root, testActiveRule)) != testActiveSource {
		t.Fatal("delete changed unrelated active rule")
	}
	code, stdout, stderr = runPublicCLI(t, binary, work, restricted, testCheck, testRootFlag, testHarnessDir)
	if code != 0 || stderr != "" || !strings.Contains(stdout, testErrorsZero) ||
		!strings.Contains(stdout, testWarningsZero) {
		t.Fatalf("final check = exit %d stdout %q stderr %q", code, stdout, stderr)
	}
}

func buildCLI(t *testing.T, binary string) {
	t.Helper()
	moduleRoot, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	for {
		if _, statErr := os.Stat(filepath.Join(moduleRoot, "go.mod")); statErr == nil {
			break
		}
		parent := filepath.Dir(moduleRoot)
		if parent == moduleRoot {
			t.Fatal("go.mod not found for CLI build")
		}
		moduleRoot = parent
	}
	goBin, err := exec.LookPath("go")
	if err != nil {
		t.Fatalf("lookpath go: %v", err)
	}
	ldflags := "-X github.com/soulcodex/chameleon/internal/pkg/buildversion.schemaSourceRef=" + testSchemaRef
	command := exec.Command(goBin, "build", "-ldflags", ldflags, "-o", binary, "./cmd/chameleon")
	command.Dir = moduleRoot
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("build CLI: %v\n%s", err, output)
	}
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
	if !errors.As(err, &exitErr) {
		t.Fatalf("run %v: %v", args, err)
	}
	return exitErr.ExitCode(), stdout.String(), stderr.String()
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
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
	if err != nil {
		t.Fatalf("snapshot %s: %v", root, err)
	}
	return snapshot
}

func assertTreeEqual(t *testing.T, want, got map[string]string, message string) {
	t.Helper()
	for path, wantValue := range want {
		if got[path] != wantValue {
			t.Fatalf("%s: %s changed\nwant=%q\ngot=%q", message, path, wantValue, got[path])
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Fatalf("%s: unexpected path %s", message, path)
		}
	}
}
