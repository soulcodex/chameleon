package skill_test

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	aggregateMaxBytes = 25 * 1024 * 1024
	aggregateMaxFiles = 1000
	aggregateNineMiB  = 9 * 1024 * 1024
	aggregateAlpha    = "agg-alpha"
	aggregateBeta     = "agg-beta"
	aggregateGamma    = "agg-gamma"
)

func TestAggregateLockedRestoreSelectedByteCeilingRefusesBeforeWrites(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	resource := []byte(strings.Repeat("a", aggregateNineMiB))
	ids := []string{aggregateAlpha, aggregateBeta, aggregateGamma}
	files := make([]fixtureFile, 0, len(ids)*2)
	combinedBytes := 0
	for _, id := range ids {
		skill := []byte(validSkillContent(id, "Aggregate fixture", "# "+id))
		files = append(files,
			fixtureFile{Path: id + "/" + fixtureSkillFileName, Content: skill},
			fixtureFile{Path: id + "/resource.bin", Content: resource},
		)
		combinedBytes += len(skill) + len(resource)
	}
	require.Greater(t, combinedBytes, aggregateMaxBytes, "fixture combined bytes must exceed ceiling")
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	for _, id := range ids {
		report, err := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Skills: []string{id},
		})
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "separate install %s report=%#v", id, report)
	}
	for _, id := range ids {
		require.NoError(t, os.RemoveAll(filepath.Join(f.root, fixtureSkillsFolder, testSharedScope, id)))
	}
	before := f.tree()
	report, err := f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "aggregate byte refusal missing")
	assert.True(t, hasConflictCode(report.Conflicts, testCodePayloadLimit), testConflictFormat, report.Conflicts)
	assert.Empty(t, report.Committed)
	assert.Equal(t, before, f.tree(), "aggregate byte refusal changed protected tree")
	assertScratchClean(t)
}

func TestAggregateLockedRestoreSelectedFileCeilingRefusesBeforeWrites(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	alphaSkill := []byte(validSkillContent(fixtureAlphaName, testAlphaDescription, testAlphaHeading))
	betaSkill := []byte(validSkillContent(fixtureBetaName, testBetaDescription, testBetaHeading))
	resource := []byte("x")
	files := []fixtureFile{
		{Path: "alpha/" + fixtureSkillFileName, Content: alphaSkill},
		{Path: testAlphaDataPath, Content: resource},
		{Path: "beta/" + fixtureSkillFileName, Content: betaSkill},
	}
	for index := 0; index < 998; index++ {
		files = append(files, fixtureFile{
			Path: fmt.Sprintf("beta/resource-%03d.txt", index), Content: resource,
		})
	}
	totalFiles := 2 + 1 + 998
	require.Greater(t, totalFiles, aggregateMaxFiles, "fixture selected file count must exceed ceiling")
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	for _, directory := range []string{fixtureAlphaName, fixtureBetaName} {
		report, err := f.installRemote(skillapp.InstallRequest{
			Source: fixtureRepoURL, Scope: testSharedScope, Skills: []string{directory},
		})
		require.NoError(t, err)
		require.False(t, report.HasConflicts(), "separate install %s report=%#v", directory, report)
	}
	for _, id := range []string{fixtureAlphaName, fixtureBetaName} {
		require.NoError(t, os.RemoveAll(filepath.Join(f.root, fixtureSkillsFolder, testSharedScope, id)))
	}
	before := f.tree()
	report, err := f.restoreLocked(skillapp.RestoreRequest{})
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "aggregate file refusal missing")
	assert.True(t, hasConflictCode(report.Conflicts, testCodePayloadLimit), testConflictFormat, report.Conflicts)
	assert.Empty(t, report.Committed)
	assert.Equal(t, before, f.tree(), "aggregate file refusal changed protected tree")
	assertScratchClean(t)
}
