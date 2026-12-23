package skill_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

func TestInstallLateReceiptFailureReportsCommittedPrefixWithoutRollback(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("requires non-root permission denial for late receipt failure")
	}
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/bin/tool.sh", Content: []byte(remoteScriptBody), Executable: true},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	stateDir := filepath.Join(f.root, fixtureStateDir)
	require.NoError(t, os.Mkdir(stateDir, 0o755))
	require.NoError(t, os.Chmod(stateDir, 0o555))
	t.Cleanup(func() { _ = os.Chmod(stateDir, 0o755) })

	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.Error(t, err, "install succeeded despite unwritable receipt directory")
	assert.Empty(t, report.Conflicts)
	committed := summarizeActions(report.Committed)
	assert.Contains(t, committed, "replace "+testManifestFile)
	assert.Contains(t, committed, "create "+testLockFile)
	assert.Contains(t, committed, "create skills/shared/remote-review/SKILL.md")
	failed := summarizeActions(report.Failed)
	assert.Equal(t, []string{"create .chameleon/skills-owned.json"}, failed)
	assert.Empty(t, report.Remaining)

	assert.Equal(t, remoteSkillBody, f.read(fixtureInstalledSkillPath))
	assert.Equal(t, remoteScriptBody, f.read("skills/shared/remote-review/bin/tool.sh"))
	assert.Contains(t, f.read(testManifestFile), "id: remote-review")
	assert.Contains(t, f.read(testLockFile), `"resolved_commit":"`+fixtureCommitA+`"`)
	_, statErr := os.Lstat(filepath.Join(stateDir, fixtureOwnershipFile))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "failed receipt action created receipt: %v", statErr)
	assertScratchClean(t)
}
