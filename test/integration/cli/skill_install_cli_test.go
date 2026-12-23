package cli_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const skillScopeFlag = "--scope"

func TestBuiltSkillInstallCommandRejectsUnsupportedHostAndEmptyLockedSelectionOffline(t *testing.T) {
	base := t.TempDir()
	binary := filepath.Join(base, "chameleon")
	buildCLI(t, binary)
	work := filepath.Join(base, "work")
	restricted := filepath.Join(base, "restricted")
	require.NoError(t, os.Mkdir(work, 0o755))
	require.NoError(t, os.Mkdir(restricted, 0o755))

	initExit, initStdout, initStderr := runPublicCLI(t, binary, work, restricted, testInit, testHarnessDir)
	require.Equal(t, 0, initExit, "init exit=%d stdout=%q stderr=%q", initExit, initStdout, initStderr)
	root := filepath.Join(work, testHarnessDir)
	before := treeSnapshot(t, root)

	installExit, installStdout, installStderr := runPublicCLI(
		t, binary, work, restricted,
		"skill", "install", "https://gitlab.com/team/skills.git",
		skillScopeFlag, "shared", "--root", testHarnessDir,
	)
	require.Equal(t, 2, installExit, "unsupported host exit=%d stdout=%q stderr=%q", installExit, installStdout, installStderr)
	assert.Empty(t, installStdout)
	assert.Contains(t, installStderr, "only github.com")
	assert.Equal(t, before, treeSnapshot(t, root), "unsupported host install changed harness tree")

	lockedExit, lockedStdout, lockedStderr := runPublicCLI(
		t, binary, work, restricted,
		"skill", "install", "--locked", "--root", testHarnessDir, testFormatFlag, mcpJSONFormat,
	)
	require.Equal(t, 1, lockedExit, "locked selection exit=%d stdout=%q stderr=%q", lockedExit, lockedStdout, lockedStderr)
	assert.Empty(t, lockedStderr)
	assert.Contains(t, lockedStdout, "skill.restore_selection")
	assert.Equal(t, before, treeSnapshot(t, root), "empty locked selection changed harness tree")
}
