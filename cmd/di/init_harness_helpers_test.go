package di

import (
	"bytes"
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	routeradapter "github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/pkg/buildversion"
)

const (
	testSchemaRef          = "0123456789abcdef0123456789abcdef01234567"
	testManifestName       = "chameleon.yaml"
	testAgentsName         = "AGENTS.md"
	testRouterName         = "ROUTER.md"
	testLockName           = "chameleon.skills.lock.json"
	testIgnoreName         = ".gitignore"
	testHarnessDir         = "harness"
	testExistingDir        = "existing"
	testVersionValue       = "0.1.0"
	testDevSource          = "dev"
	testFormatFlag         = "--format"
	testRootFlag           = "--root"
	testDryRunFlag         = "--dry-run"
	testCheckCommand       = "check"
	testInitCommand        = "init"
	testJSONName           = "json"
	testManifestAPI        = "api_version: chameleon.soulcodex.link/v1alpha\n"
	testErrorsEmpty        = "\"errors\": []"
	testStartMarker        = "<!-- chameleon:router:start -->"
	testEndMarker          = "<!-- chameleon:router:end -->"
	testKeepFile           = "keep.txt"
	testOutsideSentinel    = "outside-sentinel.txt"
	testOutsideLine        = "outside line\n"
	testActiveFileName     = "active.md"
	testActiveBodySentinel = "ACTIVE_BODY_SENTINEL"
	testNestedBodySentinel = "NESTED_BODY_SENTINEL"
	testDraftBodySentinel  = "DRAFT_BODY_SENTINEL"
	testFileRouterMode     = "file"
	testGuidanceFolder     = "guidance"
	testRulesFolderName    = "rules"
	testEscapedDescription = "Direct \\| writing"
	testRouterModifiedCode = "init.router_modified"
)

func configuredInfo(ref string) buildversion.Info {
	return buildversion.Info{Version: testVersionValue, Source: testDevSource, SchemaSource: ref}
}

func runIn(t *testing.T, cwd string, info buildversion.Info, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(context.Background(), args, &stdout, &stderr, cwd, info)
	return code, stdout.String(), stderr.String()
}

func newInitService(t *testing.T, cwd, ref string) *initialize.Service {
	t.Helper()
	validator, err := schema.NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
	mutator := filesystem.NewMutator(cwd, validator)
	generator := manifestadapter.NewGenerator(ref, validator)
	return initialize.NewService(mutator, generator, routeradapter.New())
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir for %s: %v", path, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func readTestFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func treeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	if _, err := os.Lstat(root); err != nil {
		return snapshot
	}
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
		kind := info.Mode().Type().String()
		if info.Mode()&os.ModeSymlink != 0 {
			target, linkErr := os.Readlink(path)
			if linkErr != nil {
				return linkErr
			}
			snapshot[rel] = "symlink:" + target
			return nil
		}
		if entry.IsDir() {
			snapshot[rel] = "dir:" + info.Mode().Perm().String()
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		snapshot[rel] = kind + ":" + info.Mode().Perm().String() + ":" + string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot tree %s: %v", root, err)
	}
	return snapshot
}

func treePaths(root string) []string {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	sort.Strings(names)
	return names
}
