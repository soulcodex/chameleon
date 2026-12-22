package cli_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type syncFixture struct {
	t          *testing.T
	binary     string
	base       string
	work       string
	home       string
	restricted string
	root       string
}

func newSyncFixture(t *testing.T) *syncFixture {
	t.Helper()
	base := t.TempDir()
	binary := filepath.Join(t.TempDir(), syncBinaryName)
	buildCLI(t, binary)
	return newSyncFixtureWithBinary(t, base, binary)
}

func newSyncFixtureWithBinary(t *testing.T, base, binary string) *syncFixture {
	t.Helper()
	f := &syncFixture{
		t:          t,
		binary:     binary,
		base:       base,
		work:       filepath.Join(base, syncWorkDir),
		home:       filepath.Join(base, syncHomeDir),
		restricted: filepath.Join(base, syncRestrictedDir),
	}
	f.root = filepath.Join(f.work, syncHarnessDir)
	require.NoError(t, os.MkdirAll(f.work, 0o755))
	require.NoError(t, os.MkdirAll(f.restricted, 0o755))
	f.writeInstalledSentinels()
	code, stdout, stderr := f.run(testInit, syncHarnessDir)
	require.Equal(t, 0, code, "init stdout=%q stderr=%q", stdout, stderr)
	require.Empty(t, stderr)
	f.writeManifest(syncBaseMarkdown)
	f.writeSources()
	f.decorateAgents()
	code, stdout, stderr = f.run(skillCLICommand, "lock", testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "skill lock stdout=%q stderr=%q", stdout, stderr)
	require.Empty(t, stderr)
	return f
}

func (f *syncFixture) writeInstalledSentinels() {
	f.t.Helper()
	configRoot := filepath.Join(f.home, syncXDGConfigDir, syncStageAdapter)
	writeFile(f.t, filepath.Join(configRoot, syncNativeConfigName), syncInstalledConfig)
	writeFile(f.t, filepath.Join(configRoot, testAgentsFile), syncInstalledAgents)
}

func (f *syncFixture) writeManifest(markdownBlock string) {
	f.t.Helper()
	writeFile(f.t, filepath.Join(f.root, testManifestFile),
		syncManifestHeader+markdownBlock+syncManifestRest)
}

func (f *syncFixture) writeSources() {
	f.t.Helper()
	f.write("guidance/anti-slop.md", syncRuleSource)
	f.write(syncDeepRuleRel, syncDeepRuleSource)
	f.write("guidance/draft.md", syncDraftRuleSource)
	f.write(syncAgentOriginRel, syncAgentSource)
	f.write("team-agents/draft.md", syncDraftAgentSource)
	f.write(syncSettingsRel, syncSettingsJSONC)
	require.NoError(f.t, os.MkdirAll(filepath.Join(f.root, syncToolsFolder), 0o755))
	f.write("tools/README", "tool dir\n")
	writeSyncSkill(f, "skill-trees/shared-root/shared-tool", syncToolMD, nil)
	writeSyncSkill(f, "skill-trees/shared-root/shared-common", syncSkillMD, map[string]syncExtraFile{
		syncHiddenNote:         {Content: []byte(syncHiddenBody)},
		"assets/raw.bin":       {Content: []byte{0, 1, 255, 10}},
		"bin/tool.sh":          {Content: []byte(syncScriptBody), Executable: true},
		"nested/deep/data.txt": {Content: []byte("deep\n")},
	})
	writeSyncSkill(f, "skill-trees/work-root/work-only", syncWorkMD, nil)
	writeSyncSkill(f, "skill-trees/personal-root/personal-only", syncPersonalMD, nil)
	writeSyncSkill(f, "skill-trees/shared-root/disabled-local", syncDisabledMD, nil)
	writeFile(f.t, filepath.Join(f.root, "skill-trees/shared-root/shared-common/docs/alias.txt"), syncSkillMD)
	aliasPath := filepath.Join(f.root, "skill-trees/shared-root/shared-common/docs/alias.txt")
	require.NoError(f.t, os.Remove(aliasPath))
	require.NoError(f.t, os.Symlink(syncAliasTarget, aliasPath))
}

type syncExtraFile struct {
	Content    []byte
	Executable bool
}

func writeSyncSkill(f *syncFixture, base, skillMD string, extras map[string]syncExtraFile) {
	f.t.Helper()
	f.write(base+"/SKILL.md", skillMD)
	for path, file := range extras {
		full := filepath.Join(f.root, filepath.FromSlash(base), filepath.FromSlash(path))
		require.NoError(f.t, os.MkdirAll(filepath.Dir(full), 0o755))
		require.NoError(f.t, os.WriteFile(full, file.Content, 0o644))
		if file.Executable {
			require.NoError(f.t, os.Chmod(full, 0o755))
		}
	}
}

func (f *syncFixture) decorateAgents() {
	f.t.Helper()
	path := filepath.Join(f.root, testAgentsFile)
	existing := readFile(f.t, path)
	updated := syncPrefixSentinel + "\n" + existing + syncSuffixSentinel + "\n"
	writeFile(f.t, path, updated)
}

func (f *syncFixture) write(rel, content string) {
	f.t.Helper()
	writeFile(f.t, filepath.Join(f.root, filepath.FromSlash(rel)), content)
}

func (f *syncFixture) read(rel string) string {
	f.t.Helper()
	return readFile(f.t, filepath.Join(f.root, filepath.FromSlash(rel)))
}

func (f *syncFixture) stagePath(rel string) string {
	f.t.Helper()
	return filepath.Join(f.root, filepath.FromSlash(syncStageRel), filepath.FromSlash(rel))
}

func (f *syncFixture) readStage(rel string) string {
	f.t.Helper()
	return readFile(f.t, f.stagePath(rel))
}

func (f *syncFixture) nativeHarnessRoot() string {
	return filepath.ToSlash(filepath.Join(
		f.root, filepath.FromSlash(syncStageRel), syncChameleonName, syncHarnessFolder,
	))
}

func managedOutside(t *testing.T, document string) (string, string) {
	t.Helper()
	start := strings.Index(document, initStartMarker)
	end := strings.Index(document, initEndMarker)
	require.GreaterOrEqual(t, start, 0)
	require.Greater(t, end, start)
	return document[:start], document[end+len(initEndMarker):]
}

func (f *syncFixture) run(args ...string) (int, string, string) {
	f.t.Helper()
	var stdout, stderr bytes.Buffer
	command := exec.Command(f.binary, args...)
	command.Dir = f.work
	command.Env = []string{
		"PATH=" + f.restricted,
		"HOME=" + f.home,
		"XDG_CONFIG_HOME=" + filepath.Join(f.home, syncXDGConfigDir),
		"XDG_DATA_HOME=" + filepath.Join(f.home, syncLocalShareDir, "share"),
		"XDG_CACHE_HOME=" + filepath.Join(f.home, ".cache"),
		"XDG_STATE_HOME=" + filepath.Join(f.home, syncLocalShareDir, "state"),
		"TMPDIR=" + f.restricted,
		syncProbeEnv,
		syncTraceEnv,
		syncAuthEnv,
	}
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if err == nil {
		return 0, stdout.String(), stderr.String()
	}
	var exitErr *exec.ExitError
	require.True(f.t, errors.As(err, &exitErr), "sync run %v: %v", args, err)
	return exitErr.ExitCode(), stdout.String(), stderr.String()
}

func symlinkTarget(t *testing.T, path string) string {
	t.Helper()
	info, err := os.Lstat(path)
	require.NoError(t, err)
	require.NotZero(t, info.Mode()&os.ModeSymlink, "path is not a symbolic link: %s", path)
	target, err := os.Readlink(path)
	require.NoError(t, err)
	return target
}

func rawTreeSnapshot(t *testing.T, root string) map[string]string {
	t.Helper()
	snapshot := make(map[string]string)
	err := filepath.WalkDir(root, func(path string, _ os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return relErr
		}
		rel = filepath.ToSlash(rel)
		info, infoErr := os.Lstat(path)
		if infoErr != nil {
			return infoErr
		}
		switch {
		case info.IsDir():
			snapshot[rel] = "dir:" + info.Mode().Perm().String()
		case info.Mode()&os.ModeSymlink != 0:
			target, readErr := os.Readlink(path)
			if readErr != nil {
				return readErr
			}
			snapshot[rel] = "symlink:" + target
		case info.Mode().IsRegular():
			data, readErr := os.ReadFile(path)
			if readErr != nil {
				return readErr
			}
			snapshot[rel] = "regular:" + info.Mode().Perm().String() + ":" + string(data)
		default:
			snapshot[rel] = "other:" + info.Mode().String()
		}
		return nil
	})
	require.NoError(t, err)
	return snapshot
}

func assertNoSymlinks(t *testing.T, root string) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, _ os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		info, infoErr := os.Lstat(path)
		if infoErr != nil {
			return infoErr
		}
		if info.Mode()&os.ModeSymlink != 0 {
			t.Fatalf("staged output contains symlink: %s", path)
		}
		if !info.IsDir() && !info.Mode().IsRegular() {
			t.Fatalf("staged output contains special file: %s", path)
		}
		return nil
	})
	require.NoError(t, err)
}

func assertInstalledPreserved(t *testing.T, f *syncFixture, before map[string]string) {
	t.Helper()
	configRoot := filepath.Join(f.home, syncXDGConfigDir, syncStageAdapter)
	require.Equal(t, before, treeSnapshot(t, configRoot))
	require.Equal(t, syncInstalledConfig, readFile(t, filepath.Join(configRoot, syncNativeConfigName)))
	require.Equal(t, syncInstalledAgents, readFile(t, filepath.Join(configRoot, testAgentsFile)))
}

func installedSnapshot(f *syncFixture) map[string]string {
	return treeSnapshot(f.t, filepath.Join(f.home, syncXDGConfigDir, syncStageAdapter))
}

func containsExpandedToken(tree map[string]string) bool {
	for _, value := range tree {
		if strings.Contains(value, syncExpandedToken) {
			return true
		}
	}
	return false
}
