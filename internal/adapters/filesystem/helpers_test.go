package filesystem_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/check"
)

const (
	testManifestFile  = "chameleon.yaml"
	testLockFile      = "chameleon.skills.lock.json"
	testCodeMissing   = "resource.missing"
	testRealRules     = "real-rules"
	testGuidancePath  = "guidance/a.md"
	testRolesPath     = "roles/arch.md"
	testAdapterPath   = "adapter-config/opencode/settings.jsonc"
	testSkillMainPath = "skill-store/team-root/bundle/SKILL.md"
	testSkillRefPath  = "skill-store/team-root/bundle/docs/ref.md"
	testAgentsFile    = "AGENTS.md"
	testRulesA        = "rules/a.md"
	testCodeSchema    = "manifest.schema_invalid"
	testCodeSymlink   = "location.symlink"
	testRuleFront     = "---\ntype: Guidance\nstatus: stable\ndescription: Fixture routing description.\nx-chameleon-when: [fixture task]\nx-chameleon-unless: []\n---\n"
	testFileA         = "a.txt"
	testFileB         = "b.txt"
	testFileC         = "c.txt"
	testCreateA       = "create a.txt"
	testCommittedFmt  = "committed = %#v"
	testDirectoryRoot = "directory ."
	testRulesDir      = "rules"
	testNewContent    = "NEW"
	testKeepFile      = "keep.txt"
	testRemoveFile    = "remove.txt"
	testOutsideFile   = "outside.txt"
	testLinkFile      = "link.txt"
	testFirstFile     = "first.txt"
	testOutcomeFmt    = "outcome = %#v"
)

func newSource(t *testing.T, cwd string) *filesystem.Source {
	t.Helper()
	validator, err := schema.NewValidator()
	if err != nil {
		t.Fatalf("NewValidator() error = %v", err)
	}
	return filesystem.New(cwd, validator)
}

func writeHarnessFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", rel, err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", rel, err)
	}
}

func loadSnapshot(t *testing.T, root string, selection check.RootSelection) check.Snapshot {
	t.Helper()
	snapshot, err := newSource(t, root).Load(context.Background(), check.Request{Root: selection})
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	return snapshot
}

func runReport(t *testing.T, root string, selection check.RootSelection) check.Report {
	t.Helper()
	snapshot := loadSnapshot(t, root, selection)
	report, err := check.New(staticSnapshotSource{snapshot: snapshot}, testPresence{}).Run(context.Background(), check.Request{Root: selection})
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	return report
}

type testPresence struct{}

func (testPresence) Has(string) bool {
	return false
}

type staticSnapshotSource struct {
	snapshot check.Snapshot
}

func (s staticSnapshotSource) Load(context.Context, check.Request) (check.Snapshot, error) {
	return s.snapshot, nil
}

func explicitRoot(root string) check.RootSelection {
	return check.RootSelection{Explicit: true, Path: root}
}
