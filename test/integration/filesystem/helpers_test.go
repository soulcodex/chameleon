package filesystem_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	githubadapter "github.com/soulcodex/chameleon/internal/adapters/github"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/check"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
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
	testCreateC       = "create c.txt"
	testHarnessRoot   = "harness"
	testDirectoryRoot = "directory ."
	testRulesDir      = "rules"
	testNewContent    = "NEW"
	testKeepFile      = "keep.txt"
	testRemoveFile    = "remove.txt"
	testOutsideFile   = "outside.txt"
	testLinkFile      = "link.txt"
	testFirstFile     = "first.txt"
	testSameContent   = "SAME"
	testSameFile      = "same.txt"
)

func newSource(t *testing.T, cwd string) *filesystem.Source {
	t.Helper()
	validator, err := schema.NewValidator()
	require.NoError(t, err)
	return filesystem.New(cwd, validator)
}

func writeHarnessFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, filepath.FromSlash(rel))
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
}

func writeEmptyLock(t *testing.T, root string) {
	t.Helper()
	writeHarnessFile(t, root, testLockFile, "{\"schema_version\":1,\"entries\":[]}\n")
}

func lockSkills(t *testing.T, root string) {
	t.Helper()
	validator, err := schema.NewValidator()
	require.NoError(t, err)
	mutator := filesystem.NewMutator(root, validator)
	service := skillapp.NewService(mutator, mutator, manifestadapter.NewSkillEditor(validator), manifestadapter.NewLockCodec(validator), githubadapter.New(nil))
	report, err := service.Lock(context.Background(), skillapp.LockRequest{Selection: explicitRoot(root)})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "Lock() report=%#v", report)
}

func loadSnapshot(t *testing.T, root string, selection source.RootSelection) check.Snapshot {
	t.Helper()
	snapshot, err := newSource(t, root).Load(context.Background(), check.Request{Root: selection})
	require.NoError(t, err)
	return snapshot
}

func runReport(t *testing.T, root string, selection source.RootSelection) check.Report {
	t.Helper()
	snapshot := loadSnapshot(t, root, selection)
	report, err := check.New(staticSnapshotSource{snapshot: snapshot}, testPresence{}, nil).Run(context.Background(), check.Request{Root: selection})
	require.NoError(t, err)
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

func explicitRoot(root string) source.RootSelection {
	return source.RootSelection{Explicit: true, Path: root}
}
