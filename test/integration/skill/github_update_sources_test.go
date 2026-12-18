package skill_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	multiSourceAlphaRepo = "alpha-skills"
	multiSourceBetaRepo  = "beta-skills"
	multiSourceAlphaID   = "alpha"
	multiSourceBetaID    = "beta"
	multiSourceAlphaName = "Alpha"
	multiSourceBetaName  = "Beta"
	multiSourceOld       = "old"
	multiSourceNew       = "new"
	multiSourceAlphaURL  = "https://github.com/acme/alpha-skills.git"
	multiSourceBetaURL   = "https://github.com/acme/beta-skills.git"
	multiSourceLargeFill = "a"
	multiSourceLargeSize = 7 * 1024 * 1024
	multiSourceNotes     = "notes/keep.txt"
	multiSourceOther     = "unmanaged/keep.txt"
)

func multiSourceSkillBody(id, label, version string) string {
	return validSkillContent(id, label+" fixture", "# "+label+" "+version)
}

func multiSourceData(label, version string) string {
	return strings.ToLower(label) + " " + version + " data\n"
}

func multiSourceScript(label, version string) string {
	return "#!/bin/sh\necho " + strings.ToLower(label) + " " + version + "\n"
}

func multiSourceTarget(id string) string {
	return fixtureSkillsFolder + "/" + testSharedScope + "/" + id
}

func multiSourcePayload(id, label, version string, executable bool, extra ...fixtureFile) []fixtureFile {
	files := []fixtureFile{
		{Path: "skills/" + id + "/" + fixtureSkillFileName, Content: []byte(multiSourceSkillBody(id, label, version))},
		{Path: "skills/" + id + "/data.txt", Content: []byte(multiSourceData(label, version))},
		{Path: "skills/" + id + "/" + fixtureToolPath, Content: []byte(multiSourceScript(label, version)), Executable: executable},
	}
	return append(files, extra...)
}

func multiSourceLargeFiles(id string, resource []byte) []fixtureFile {
	return []fixtureFile{
		{Path: "skills/" + id + "/resource-a.bin", Content: resource},
		{Path: "skills/" + id + "/resource-b.bin", Content: resource},
	}
}

func newMultiSourceUpdateFixture(t *testing.T) (*fixture, *githubFixture) {
	t.Helper()
	f, g := newGitHubManifestFixture(t)
	t.Setenv(lifetimeAlphaEnv, lifetimeAlphaToken)
	t.Setenv(lifetimeBetaEnv, lifetimeBetaToken)
	repos := []struct {
		name     string
		source   string
		id       string
		label    string
		tokenEnv string
	}{
		{name: multiSourceAlphaRepo, source: "acme/" + multiSourceAlphaRepo, id: multiSourceAlphaID, label: multiSourceAlphaName, tokenEnv: lifetimeAlphaEnv},
		{name: multiSourceBetaRepo, source: "acme/" + multiSourceBetaRepo, id: multiSourceBetaID, label: multiSourceBetaName, tokenEnv: lifetimeBetaEnv},
	}
	for _, repo := range repos {
		files := multiSourcePayload(repo.id, repo.label, multiSourceOld, false)
		addLifetimeRepo(g, repo.name, fixtureCommitA, fixtureTreeA, files, "", nil)
		report, err := f.installRemote(skillapp.InstallRequest{
			Source:   repo.source,
			Scope:    testSharedScope,
			Skills:   []string{"skills/" + repo.id},
			TokenEnv: repo.tokenEnv,
		})
		require.NoError(t, err, "initial install %s", repo.name)
		require.False(t, report.HasConflicts(), "initial install report=%#v", report)
	}
	return f, g
}

func multiSourceSentinels(t *testing.T, f *fixture) map[string]string {
	t.Helper()
	f.write(fixtureAgentsPath, fixtureAgentsBody)
	f.write(fixtureRouterPath, fixtureRouterBody)
	f.write(multiSourceNotes, updateSentinel)
	f.write(multiSourceOther, updateSentinel)
	return f.tree()
}

func assertMultiSourceCredentials(t *testing.T, g *githubFixture) {
	t.Helper()
	alphaPrefix := "/repos/" + fixtureOwner + "/" + multiSourceAlphaRepo
	betaPrefix := "/repos/" + fixtureOwner + "/" + multiSourceBetaRepo
	for _, request := range g.requestSnapshot() {
		switch {
		case request.path == alphaPrefix || strings.HasPrefix(request.path, alphaPrefix+"/"):
			assert.Equal(t, "Bearer "+lifetimeAlphaToken, request.auth)
		case request.path == betaPrefix || strings.HasPrefix(request.path, betaPrefix+"/"):
			assert.Equal(t, "Bearer "+lifetimeBetaToken, request.auth)
		default:
			t.Fatalf("unexpected request path %q", request.path)
		}
	}
}

func assertMultiSourceApplied(t *testing.T, f *fixture, id, label, version string) {
	t.Helper()
	target := multiSourceTarget(id)
	assert.Equal(t, multiSourceSkillBody(id, label, version), f.read(target+"/"+fixtureSkillFileName))
	assert.Equal(t, multiSourceData(label, version), f.read(target+"/data.txt"))
	assert.Equal(t, multiSourceScript(label, version), f.read(target+"/"+fixtureToolPath))
	assert.Equal(t, os.FileMode(0o755), fileMode(t, filepath.Join(f.root, target, fixtureToolPath)))
}

func TestSelectedUpdateAcrossDistinctSourceRepositories(t *testing.T) {
	f, g := newMultiSourceUpdateFixture(t)
	beforeSentinels := multiSourceSentinels(t, f)
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	treeBefore := f.tree()
	addLifetimeRepo(g, multiSourceAlphaRepo, fixtureCommitB, fixtureTreeB,
		multiSourcePayload(multiSourceAlphaID, multiSourceAlphaName, multiSourceNew, true), "", nil)
	addLifetimeRepo(g, multiSourceBetaRepo, fixtureCommitC, fixtureTreeC,
		multiSourcePayload(multiSourceBetaID, multiSourceBetaName, multiSourceNew, true), "", nil)

	checkReport, err := f.checkUpdates(skillapp.CheckUpdatesRequest{All: true})
	require.NoError(t, err)
	assert.Empty(t, checkReport.Conflicts)
	for _, expected := range []struct {
		id        string
		candidate string
		source    string
	}{
		{id: multiSourceAlphaID, candidate: fixtureCommitB, source: multiSourceAlphaURL},
		{id: multiSourceBetaID, candidate: fixtureCommitC, source: multiSourceBetaURL},
	} {
		item := updateItemFor(t, checkReport, testSharedScope, expected.id)
		assert.Equal(t, skillapp.UpdateStatusAvailable, item.Status)
		assert.Equal(t, fixtureCommitA, item.Current)
		assert.Equal(t, expected.candidate, item.Candidate)
		assert.Equal(t, expected.source, item.Source)
	}
	assert.Equal(t, treeBefore, f.tree(), "check-updates changed protected tree")
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assertScratchClean(t)

	updateReport, err := f.update(skillapp.UpdateRequest{All: true})
	require.NoError(t, err, "multi-source selected update failed")
	assert.Empty(t, updateReport.Conflicts)
	assert.NotEmpty(t, updateReport.Committed)
	assertMultiSourceApplied(t, f, multiSourceAlphaID, multiSourceAlphaName, multiSourceNew)
	assertMultiSourceApplied(t, f, multiSourceBetaID, multiSourceBetaName, multiSourceNew)
	assert.Equal(t, manifestBefore, f.read(testManifestFile), "update changed manifest intent")
	lockAfter := f.read(testLockFile)
	for _, expected := range []struct {
		id         string
		commit     string
		repository string
	}{
		{id: multiSourceAlphaID, commit: fixtureCommitB, repository: multiSourceAlphaURL},
		{id: multiSourceBetaID, commit: fixtureCommitC, repository: multiSourceBetaURL},
	} {
		entry := lockEntryMap(t, lockAfter, testSharedScope, expected.id)
		source := entry["source"].(map[string]any)
		assert.Equal(t, expected.commit, source["resolved_commit"])
		assert.Equal(t, expected.repository, source["repository"])
		assert.Equal(t, fixtureDefaultRef, source["requested_ref"])
	}
	receiptAfter := f.read(fixtureOwnershipPath)
	assert.NotEqual(t, receiptBefore, receiptAfter)
	for _, id := range []string{multiSourceAlphaID, multiSourceBetaID} {
		label := multiSourceAlphaName
		if id == multiSourceBetaID {
			label = multiSourceBetaName
		}
		payload := multiSourcePayload(id, label, multiSourceNew, true)
		digest := expectedPayloadDigest(relativePayloadFiles("skills/"+id+"/", payload))
		entry := lockEntryMap(t, lockAfter, testSharedScope, id)
		assert.Equal(t, digest, entry["content_sha256"])
		assert.Contains(t, receiptAfter, `"content_sha256":"`+digest+`"`)
	}
	assert.NotContains(t, receiptAfter, lifetimeAlphaToken)
	assert.NotContains(t, receiptAfter, lifetimeBetaToken)
	assert.False(t, f.check().HasErrors(), "check after update errors=%#v", f.check().Errors)
	afterTree := f.tree()
	for _, path := range []string{fixtureAgentsPath, fixtureRouterPath, multiSourceNotes, multiSourceOther} {
		assert.Equal(t, beforeSentinels[path], afterTree[path], "update changed sentinel %s", path)
	}
	assertMultiSourceCredentials(t, g)
	assertScratchClean(t)
}

func TestSelectedUpdateAppliesChangedSourceWithLaterCurrentSource(t *testing.T) {
	f, g := newMultiSourceUpdateFixture(t)
	manifestBefore := f.read(testManifestFile)
	betaLockBefore := lockEntryMap(t, f.read(testLockFile), testSharedScope, multiSourceBetaID)
	betaPayloadBefore := snapshotPayload(t, f.root, multiSourceTarget(multiSourceBetaID))
	addLifetimeRepo(g, multiSourceAlphaRepo, fixtureCommitB, fixtureTreeB,
		multiSourcePayload(multiSourceAlphaID, multiSourceAlphaName, multiSourceNew, true), "", nil)

	checkReport, err := f.checkUpdates(skillapp.CheckUpdatesRequest{All: true})
	require.NoError(t, err)
	assert.Empty(t, checkReport.Conflicts)
	alphaCheck := updateItemFor(t, checkReport, testSharedScope, multiSourceAlphaID)
	betaCheck := updateItemFor(t, checkReport, testSharedScope, multiSourceBetaID)
	assert.Equal(t, skillapp.UpdateStatusAvailable, alphaCheck.Status)
	assert.Equal(t, skillapp.UpdateStatusCurrent, betaCheck.Status)
	assert.Equal(t, fixtureCommitB, alphaCheck.Candidate)
	assert.Equal(t, fixtureCommitA, betaCheck.Current)

	updateReport, err := f.update(skillapp.UpdateRequest{All: true})
	require.NoError(t, err, "update with later current source failed")
	assert.Empty(t, updateReport.Conflicts)
	assert.NotEmpty(t, updateReport.Committed)
	assertMultiSourceApplied(t, f, multiSourceAlphaID, multiSourceAlphaName, multiSourceNew)
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, betaLockBefore, lockEntryMap(t, f.read(testLockFile), testSharedScope, multiSourceBetaID))
	assert.Equal(t, betaPayloadBefore, snapshotPayload(t, f.root, multiSourceTarget(multiSourceBetaID)))
	assert.Equal(t, fixtureCommitB, lockEntryMap(t, f.read(testLockFile), testSharedScope, multiSourceAlphaID)["source"].(map[string]any)["resolved_commit"])
	assert.False(t, f.check().HasErrors(), "check after partial update errors=%#v", f.check().Errors)
	assertMultiSourceCredentials(t, g)
	assertScratchClean(t)
}

func TestSelectedUpdateCumulativeBudgetAcrossSourceSwitches(t *testing.T) {
	f, g := newMultiSourceUpdateFixture(t)
	resource := []byte(strings.Repeat(multiSourceLargeFill, multiSourceLargeSize))
	require.Less(t, 2*len(resource), aggregateMaxBytes)
	require.Greater(t, 4*len(resource), aggregateMaxBytes)
	alphaNew := multiSourcePayload(multiSourceAlphaID, multiSourceAlphaName, multiSourceNew, true,
		multiSourceLargeFiles(multiSourceAlphaID, resource)...)
	betaNew := multiSourcePayload(multiSourceBetaID, multiSourceBetaName, multiSourceNew, true,
		multiSourceLargeFiles(multiSourceBetaID, resource)...)
	addLifetimeRepo(g, multiSourceAlphaRepo, fixtureCommitB, fixtureTreeB, alphaNew, "", nil)
	addLifetimeRepo(g, multiSourceBetaRepo, fixtureCommitC, fixtureTreeC, betaNew, "", nil)
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)
	receiptBefore := f.read(fixtureOwnershipPath)
	treeBefore := f.tree()

	updateReport, err := f.update(skillapp.UpdateRequest{All: true})
	require.NoError(t, err, "cumulative refusal should return conflicts, not acquisition error")
	assert.True(t, hasConflictCode(updateReport.Conflicts, testCodePayloadLimit), testConflictFormat, updateReport.Conflicts)
	assert.Empty(t, updateReport.Committed)
	assert.Empty(t, updateReport.Proposed)
	assert.Equal(t, treeBefore, f.tree(), "cumulative refusal changed protected tree")
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, receiptBefore, f.read(fixtureOwnershipPath))
	assertScratchClean(t)
}
