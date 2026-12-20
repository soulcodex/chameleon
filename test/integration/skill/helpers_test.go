package skill_test

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/adapters/filesystem"
	githubadapter "github.com/soulcodex/chameleon/internal/adapters/github"
	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/check"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	testManifestFile       = "chameleon.yaml"
	testLockFile           = "chameleon.skills.lock.json"
	testHarnessDir         = "harness"
	testDryRun             = 128
	testManifestMode       = 0o640
	testSkillDirMode       = 0o755
	testFileMode           = 0o644
	testSecretMode         = 0o600
	testExecMode           = 0o755
	testUniqueScope        = "custom"
	testReviewID           = "review"
	testSharedScope        = "shared"
	testDefaultProf        = "default"
	testCommitted          = "committed"
	testTeamProfile        = "team"
	testCustomRootPath     = "custom-root"
	testDecoySkillPath     = "skills/alpha-root/tree/SKILL.md"
	testReviewMainPath     = "skills/shared/review/SKILL.md"
	testLocalReviewID      = "local-review"
	testCodeContentDrift   = "lock.content_drift"
	testCodeDeclMismatch   = "lock.declaration_mismatch"
	testCodePinConflict    = "lock.pin_conflict"
	testCodeRemoteConflict = "skill.remote_lock_conflict"
	testCodeRemoteMissing  = "skill.remote_lock_missing"
	testCodeRemoteOrphan   = "skill.remote_lock_orphan"
	testCodeMissingLock    = "lock.missing"
	testCodeEntryOrphan    = "lock.entry_orphan"
	testOriginalData       = "original data\n"
	testFirstBody          = "# First body"
	testSecondBody         = "# Second body"
	testFirstDescription   = "First local fixture"
	testSecondDescription  = "Second local fixture"
	testConflictFormat     = "conflicts=%#v"
	testDocsFolder         = "docs"
	testWorkRootPath       = "work-root"
	testLockReportFmt      = "lock report=%#v"
	testBadProfileID       = "Bad"
)

type fixture struct {
	t         *testing.T
	base      string
	root      string
	validator *schema.Validator
	mutator   *filesystem.Mutator
	service   *skillapp.Service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	base := t.TempDir()
	root := filepath.Join(base, testHarnessDir)
	require.NoError(t, os.Mkdir(root, testSkillDirMode))
	validator, err := schema.NewValidator()
	require.NoError(t, err)
	mutator := filesystem.NewMutator(base, validator)
	editor := manifestadapter.NewSkillEditor(validator)
	service := skillapp.NewService(mutator, mutator, editor, manifestadapter.NewLockCodec(validator), githubadapter.New(nil))
	return &fixture{t: t, base: base, root: root, validator: validator, mutator: mutator, service: service}
}

func (f *fixture) selection() source.RootSelection {
	return source.RootSelection{Explicit: true, Path: f.root}
}

func (f *fixture) write(rel, content string) {
	f.t.Helper()
	f.writeMode(rel, content, testFileMode)
}

func (f *fixture) writeMode(rel, content string, mode os.FileMode) {
	f.t.Helper()
	path := filepath.Join(f.root, filepath.FromSlash(rel))
	require.NoError(f.t, os.MkdirAll(filepath.Dir(path), testSkillDirMode))
	require.NoError(f.t, os.WriteFile(path, []byte(content), mode))
}

func (f *fixture) writeBytes(rel string, content []byte, mode os.FileMode) {
	f.t.Helper()
	path := filepath.Join(f.root, filepath.FromSlash(rel))
	require.NoError(f.t, os.MkdirAll(filepath.Dir(path), testSkillDirMode))
	require.NoError(f.t, os.WriteFile(path, content, mode))
}

func (f *fixture) read(rel string) string {
	f.t.Helper()
	data, err := os.ReadFile(filepath.Join(f.root, filepath.FromSlash(rel)))
	require.NoError(f.t, err)
	return string(data)
}

func (f *fixture) chmod(rel string, mode os.FileMode) {
	f.t.Helper()
	require.NoError(f.t, os.Chmod(filepath.Join(f.root, filepath.FromSlash(rel)), mode))
}

func (f *fixture) remove(rel string) {
	f.t.Helper()
	require.NoError(f.t, os.Remove(filepath.Join(f.root, filepath.FromSlash(rel))))
}

func (f *fixture) symlink(target, rel string) {
	f.t.Helper()
	path := filepath.Join(f.root, filepath.FromSlash(rel))
	require.NoError(f.t, os.MkdirAll(filepath.Dir(path), testSkillDirMode))
	require.NoError(f.t, os.Symlink(target, path))
}

func (f *fixture) addScope(id, path string, dryRun bool) (change.Report, error) {
	return f.service.AddScope(context.Background(), skillapp.ScopeAddRequest{
		Selection: f.selection(), ID: id, Path: path, DryRun: dryRun,
	})
}

func (f *fixture) deleteScope(id string, dryRun bool) (change.Report, error) {
	return f.service.DeleteScope(context.Background(), skillapp.ScopeDeleteRequest{
		Selection: f.selection(), ID: id, DryRun: dryRun,
	})
}

func (f *fixture) listScopes() (skillapp.ScopeListReport, error) {
	return f.service.ListScopes(context.Background(), skillapp.ScopeListRequest{Selection: f.selection()})
}

func (f *fixture) addProfile(id, scopes string, dryRun bool) (change.Report, error) {
	return f.service.AddProfile(context.Background(), skillapp.ProfileAddRequest{
		Selection: f.selection(), ID: id, Scopes: scopes, DryRun: dryRun,
	})
}

func (f *fixture) deleteProfile(id string, dryRun bool) (change.Report, error) {
	return f.service.DeleteProfile(context.Background(), skillapp.ProfileDeleteRequest{
		Selection: f.selection(), ID: id, DryRun: dryRun,
	})
}

func (f *fixture) listProfiles() (skillapp.ProfileListReport, error) {
	return f.service.ListProfiles(context.Background(), skillapp.ProfileListRequest{Selection: f.selection()})
}

func (f *fixture) listEntries(scope string) (skillapp.ListReport, error) {
	return f.service.ListEntries(context.Background(), skillapp.ListRequest{Selection: f.selection(), Scope: scope})
}

func (f *fixture) inspectEntry(key string) (skillapp.InspectReport, error) {
	return f.service.InspectEntry(context.Background(), skillapp.InspectRequest{Selection: f.selection(), Key: key})
}

func (f *fixture) setEnabled(key string, enabled, dryRun bool) (change.Report, error) {
	return f.service.SetEnabled(context.Background(), skillapp.SetEnabledRequest{
		Selection: f.selection(), Key: key, Enabled: enabled, DryRun: dryRun,
	})
}

func (f *fixture) declare(id, scope, path, destination string, dryRun bool) (change.Report, error) {
	return f.service.Declare(context.Background(), skillapp.DeclareRequest{
		Selection: f.selection(), ID: id, Scope: scope, Path: path, Destination: destination, DryRun: dryRun,
	})
}

func (f *fixture) lock(dryRun bool) (change.Report, error) {
	return f.service.Lock(context.Background(), skillapp.LockRequest{Selection: f.selection(), DryRun: dryRun})
}

func (f *fixture) check() check.Report {
	f.t.Helper()
	report, err := check.New(filesystem.New(f.base, f.validator), testPresence{}, nil).Run(
		context.Background(), check.Request{Root: f.selection()},
	)
	require.NoError(f.t, err)
	return report
}

type testPresence struct{}

func (testPresence) Has(string) bool { return false }

func (f *fixture) tree() map[string]string {
	f.t.Helper()
	return treeSnapshot(f.t, f.root)
}

func hasConflictCode(conflicts []diagnostic.Diagnostic, code string) bool {
	for _, finding := range conflicts {
		if finding.Code == code {
			return true
		}
	}
	return false
}

func hasFindingCode(findings []diagnostic.Diagnostic, code string) bool {
	return hasConflictCode(findings, code)
}

func treeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		info, err := entry.Info()
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(path)
			if err != nil {
				return err
			}
			snapshot[rel] = "symlink:" + target
			return nil
		}
		if entry.IsDir() {
			snapshot[rel] = "dir:" + info.Mode().Perm().String()
			return nil
		}
		if !info.Mode().IsRegular() {
			snapshot[rel] = info.Mode().Type().String() + ":" + info.Mode().Perm().String()
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		snapshot[rel] = info.Mode().Type().String() + ":" + info.Mode().Perm().String() + ":" + string(data)
		return nil
	})
	require.NoError(t, err)
	return snapshot
}

func validSkillContent(name, description, body string) string {
	return "---\nname: " + name + "\ndescription: " + description + "\n---\n" + body + "\n"
}

func writeBaseManifest(f *fixture, scopes, profiles, entriesBlock string) {
	f.t.Helper()
	manifest := "api_version: chameleon.soulcodex.link/v1alpha\n" +
		"markdown:\n  max_lines: 300\n" +
		"router:\n  mode: file\n" +
		"locations:\n" +
		"  skills:\n" +
		"    folder: skills\n" +
		"    default_profile: default\n" +
		"    scopes:\n" + scopes +
		"    profiles:\n" + profiles +
		entriesBlock +
		"mcp:\n  servers: []\n"
	f.writeMode(testManifestFile, manifest, testFileMode)
}

func defaultScopesProfiles() (string, string) {
	scopes := "      shared: {path: shared}\n"
	profiles := "      default: {scopes: [shared]}\n"
	return scopes, profiles
}

func emptyEntriesBlock() string {
	return "    entries: []\n"
}

func emptyLockJSON() string {
	return "{\"schema_version\":1,\"entries\":[]}\n"
}
