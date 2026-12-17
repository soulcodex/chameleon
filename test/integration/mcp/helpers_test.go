package mcp_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/router"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	appmcp "github.com/soulcodex/chameleon/internal/application/mcp"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	testSchemaRef    = "0123456789abcdef0123456789abcdef01234567"
	testManifest     = "chameleon.yaml"
	testHarnessDir   = "harness"
	testManifestHead = "# yaml-language-server: $schema=https://example.invalid/chameleon.schema.json\n" +
		"api_version: chameleon.soulcodex.link/v1alpha\n" +
		"markdown:\n  max_lines: 300\n" +
		"router: {mode: file}\n" +
		"locations:\n" +
		"  rules:\n    folder: 'rules'\n    entries: []\n"

	testImportsDir        = "imports"
	testTokenEnvName      = "EXAMPLE_TOKEN"
	testSchemaInvalidCode = "mcp.schema_invalid"
	testEnvMissingCode    = "mcp.environment_missing"
	testInsecureHTTPCode  = "mcp.insecure_http"
	debugFormat           = "%#v"
	mcpIDOne              = "one"
	mcpIDTwo              = "two"
	mcpIDThree            = "three"
	mcpIDAlpha            = "alpha"
	mcpIDMissing          = "missing"
	mcpIDNeedsEnv         = "needs-env"
	mcpIDIncoming         = "incoming"
	testSharedAnchor      = "&shared_command"
	testSharedAlias       = "*shared_command"
)

type namePresence struct {
	names map[string]bool
}

func (p *namePresence) Has(name string) bool {
	return p.names[name]
}

type fixture struct {
	t         *testing.T
	base      string
	root      string
	validator *schema.Validator
	mutator   *filesystem.Mutator
	presence  *namePresence
	service   *appmcp.Service
	lister    appmcp.Lister
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	validator, err := schema.NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
	mutator := filesystem.NewMutator(base, validator)
	initializer := initialize.NewService(mutator, manifestadapter.NewGenerator(testSchemaRef, validator), router.New())
	report, err := initializer.Init(context.Background(), initialize.Request{
		Selection: initialize.RootSelection{Explicit: true, Path: root},
	})
	if err != nil || report.HasConflicts() {
		t.Fatalf("Init() report=%#v err=%v", report, err)
	}
	presence := &namePresence{names: make(map[string]bool)}
	return &fixture{
		t:         t,
		base:      base,
		root:      root,
		validator: validator,
		mutator:   mutator,
		presence:  presence,
		service: appmcp.NewService(
			mutator,
			manifestadapter.NewMCPEditor(validator),
			manifestadapter.NewServerParser(validator),
			presence,
		),
		lister: appmcp.NewLister(mutator),
	}
}

func (f *fixture) selection() check.RootSelection {
	return check.RootSelection{Explicit: true, Path: f.root}
}

func (f *fixture) add(id, file string, dryRun bool) (appmcp.Report, error) {
	return f.service.Add(context.Background(), appmcp.AddRequest{
		Selection: f.selection(),
		ID:        id,
		File:      file,
		DryRun:    dryRun,
	})
}

func (f *fixture) setEnabled(id string, enabled, dryRun bool) (appmcp.Report, error) {
	return f.service.SetEnabled(context.Background(), appmcp.SetEnabledRequest{
		Selection: f.selection(),
		ID:        id,
		Enabled:   enabled,
		DryRun:    dryRun,
	})
}

func (f *fixture) delete(id string, dryRun bool) (appmcp.Report, error) {
	return f.service.Delete(context.Background(), appmcp.DeleteRequest{
		Selection: f.selection(),
		ID:        id,
		DryRun:    dryRun,
	})
}

func (f *fixture) list(id string) (appmcp.ListReport, error) {
	return f.lister.List(context.Background(), appmcp.ListRequest{Selection: f.selection(), ID: id})
}

func (f *fixture) load() appmcp.Snapshot {
	f.t.Helper()
	snapshot, err := f.mutator.LoadMCP(context.Background(), appmcp.LoadRequest{Selection: f.selection()})
	if err != nil {
		f.t.Fatalf("LoadMCP() error = %v", err)
	}
	return snapshot
}

func (f *fixture) check() check.Report {
	f.t.Helper()
	report, err := check.New(filesystem.New(f.base, f.validator), f.presence).Run(context.Background(), check.Request{Root: f.selection()})
	if err != nil {
		f.t.Fatalf("check Run() error = %v", err)
	}
	return report
}

func (f *fixture) write(rel, content string) {
	f.t.Helper()
	f.writeMode(rel, content, 0o644)
}

func (f *fixture) writeMode(rel, content string, mode os.FileMode) {
	f.t.Helper()
	path := filepath.Join(f.root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		f.t.Fatalf("write %s: %v", rel, err)
	}
}

func (f *fixture) read(rel string) string {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.root, filepath.FromSlash(rel)))
	if err != nil {
		f.t.Fatalf("read %s: %v", rel, err)
	}
	return string(data)
}

func (f *fixture) chmod(rel string, mode os.FileMode) {
	f.t.Helper()
	if err := os.Chmod(filepath.Join(f.root, filepath.FromSlash(rel)), mode); err != nil {
		f.t.Fatalf("chmod %s: %v", rel, err)
	}
}

func (f *fixture) tree() map[string]string {
	f.t.Helper()
	return treeSnapshot(f.t, f.root)
}

func hasConflictCode(conflicts []diagnostic.Diagnostic, code string) bool {
	for _, conflict := range conflicts {
		if conflict.Code == code {
			return true
		}
	}
	return false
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
		snapshot[rel] = info.Mode().Type().String() + ":" + info.Mode().Perm().String() + ":" + string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("snapshot %s: %v", root, err)
	}
	return snapshot
}
