package cli_test

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestApplyTargetSelectionExplicitXDGHomeDefaultsAndUnavailableHome(t *testing.T) {
	f := newSyncFixture(t)
	decoyXDG := filepath.Join(t.TempDir(), "xdg-decoy")
	decoyConfigDir := filepath.Join(t.TempDir(), "config-dir-decoy")

	code, stdout, stderr := runSelectionEnv(t, f, map[string]string{
		testXDGConfigEnv:  decoyXDG,
		applyConfigDirEnv: decoyConfigDir,
	}, testSyncCommand, applyFlag, testRootFlag, syncHarnessDir, applyConfigDirFlag, "explicit-target")
	require.Equal(t, 0, code, "explicit apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.FileExists(t, filepath.Join(f.work, "explicit-target", syncNativeConfigName))
	_, err := os.Lstat(decoyXDG)
	assert.True(t, os.IsNotExist(err), "explicit selection used XDG decoy")
	_, err = os.Lstat(decoyConfigDir)
	assert.True(t, os.IsNotExist(err), "explicit selection used OPENCODE_CONFIG_DIR decoy")

	code, stdout, stderr = runSelectionEnv(t, f, map[string]string{
		testXDGConfigEnv:  "relative-xdg",
		applyConfigDirEnv: decoyConfigDir,
	}, testSyncCommand, applyFlag, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "relative XDG apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	relativeTarget := filepath.Join(f.work, "relative-xdg", syncStageAdapter)
	assert.FileExists(t, filepath.Join(relativeTarget, syncNativeConfigName))
	assert.FileExists(t, filepath.Join(relativeTarget, syncChameleonName, syncHarnessFolder, testAgentsFile))
	_, err = os.Lstat(decoyConfigDir)
	assert.True(t, os.IsNotExist(err), "relative XDG apply used OPENCODE_CONFIG_DIR decoy")

	homeTarget := filepath.Join(f.home, syncXDGConfigDir, syncStageAdapter)
	require.NoError(t, os.Remove(filepath.Join(homeTarget, syncNativeConfigName)))
	code, stdout, stderr = runSelectionEnv(t, f, map[string]string{
		testXDGConfigEnv:  "",
		applyConfigDirEnv: decoyConfigDir,
	}, testSyncCommand, applyFlag, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "home fallback apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.FileExists(t, filepath.Join(homeTarget, syncNativeConfigName))
	assert.FileExists(t, filepath.Join(homeTarget, syncChameleonName, syncHarnessFolder, testAgentsFile))
	assert.Equal(t, syncInstalledAgents, readFile(t, filepath.Join(homeTarget, testAgentsFile)), "global AGENTS sentinel replaced")
	_, err = os.Lstat(decoyConfigDir)
	assert.True(t, os.IsNotExist(err), "home fallback apply used OPENCODE_CONFIG_DIR decoy")

	code, stdout, stderr = runSelectionEnv(t, f, map[string]string{
		testXDGConfigEnv: "",
	}, testCheck, testRootFlag, syncHarnessDir)
	require.Equal(t, 0, code, "home default check exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.NotContains(t, stdout, applyDiagnosticPrefix)

	code, stdout, stderr = runSelectionEnv(t, f, map[string]string{
		testXDGConfigEnv: "",
		testHomeEnv:      "",
	}, testSyncCommand, applyFlag, testRootFlag, syncHarnessDir)
	require.Equal(t, 2, code, "unavailable home apply exit=%d stdout=%q stderr=%q", code, stdout, stderr)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, testErrorPrefix)
	_, err = os.Lstat(decoyConfigDir)
	assert.True(t, os.IsNotExist(err), "unavailable home invented fallback target")
}

func runSelectionEnv(t *testing.T, f *syncFixture, overrides map[string]string, args ...string) (int, string, string) {
	t.Helper()
	env := map[string]string{
		"PATH":           f.restricted,
		"TMPDIR":         f.restricted,
		testHomeEnv:      f.home,
		testXDGConfigEnv: filepath.Join(f.home, syncXDGConfigDir),
		"XDG_DATA_HOME":  filepath.Join(f.home, syncLocalShareDir, "share"),
		"XDG_CACHE_HOME": filepath.Join(f.home, ".cache"),
		"XDG_STATE_HOME": filepath.Join(f.home, syncLocalShareDir, "state"),
	}
	for key, value := range overrides {
		env[key] = value
	}
	environment := make([]string, 0, len(env)+3)
	for key, value := range env {
		environment = append(environment, key+"="+value)
	}
	environment = append(environment, syncProbeEnv, syncTraceEnv, syncAuthEnv)
	var stdout, stderr bytes.Buffer
	command := exec.Command(f.binary, args...)
	command.Dir = f.work
	command.Env = environment
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	if err == nil {
		return 0, stdout.String(), stderr.String()
	}
	var exitErr *exec.ExitError
	require.True(t, errors.As(err, &exitErr), "selection run %v: %v", args, err)
	return exitErr.ExitCode(), stdout.String(), stderr.String()
}
