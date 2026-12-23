package skill_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const remoteOwnershipMismatch = "skill.ownership_mismatch"

const remoteMovedReceiptTarget = `"target":"skills/shared/moved"`

func TestManagedRemoteMoveRefusesChangedPayloadOrReceiptWithoutWrites(t *testing.T) {
	payload := newRemoteMoveFixture(t)
	payload.write(fixtureInstalledDir+"/SKILL.md", "---\nname: drift\ndescription: Drift\n---\n# Drift\n")
	before := payload.tree()
	report, err := payload.moveSkill(skillapp.MoveRequest{Key: remoteMoveKey, Scope: remoteWorkScope})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "drifted remote move report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, testCodeContentDrift) ||
		hasConflictCode(report.Conflicts, remoteOwnershipMismatch), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, payload.tree(), "drifted remote refusal changed tree")

	receipt := newRemoteMoveFixture(t)
	modified := strings.Replace(receipt.read(fixtureOwnershipPath),
		`"target":"`+fixtureInstalledDir+`"`, remoteMovedReceiptTarget, 1)
	require.NotEqual(t, receipt.read(fixtureOwnershipPath), modified)
	receipt.write(fixtureOwnershipPath, modified)
	before = receipt.tree()
	report, err = receipt.moveSkill(skillapp.MoveRequest{Key: remoteMoveKey, Scope: remoteWorkScope})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "changed receipt move report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, remoteOwnershipMismatch), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, receipt.tree(), "changed receipt refusal changed tree")

	missing := newRemoteMoveFixture(t)
	missing.remove(fixtureOwnershipPath)
	before = missing.tree()
	report, err = missing.moveSkill(skillapp.MoveRequest{Key: remoteMoveKey, Scope: remoteWorkScope})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "missing receipt move report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, remoteOwnershipMismatch), testConflictFormat, report.Conflicts)
	assert.Equal(t, before, missing.tree(), "missing receipt refusal changed tree")
}

func newRemoteMoveFixture(t *testing.T) *fixture {
	t.Helper()
	f, g := newGitHubManifestFixture(t)
	scopeReport, err := f.addScope(remoteWorkScope, testWorkRootPath, false)
	require.NoError(t, err)
	require.False(t, scopeReport.HasConflicts(), "add work scope report=%#v", scopeReport)
	files := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/bin/tool.sh", Content: []byte(remoteScriptBody), Executable: true},
		{Path: remoteSkillDir + "/docs/guide.md", Content: []byte(remoteGuideBody)},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	report, err := f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, Skills: []string{remoteSkillDir},
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "install report=%#v", report)
	return f
}
