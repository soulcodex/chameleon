package skill_test

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/application/change"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

const (
	remoteSkillDir   = "skills/remote-review"
	remoteSkillBody  = "---\nname: remote-review\ndescription: Remote fixture\n---\n# Remote body\n"
	remoteScriptBody = "#!/bin/sh\necho safe\n"
	remoteGuideBody  = "# Remote guide\n"
	remoteNestedBody = "---\nname: nested\ndescription: Nested fixture\n---\n# Nested\n"
	remoteHiddenBody = "hidden resource\n"
)

func TestInstallNestedBundleRecordsLockAndOwnership(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	binaryData := []byte{0, 1, 255, 10}
	files := []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: remoteSkillDir + "/bin/tool.sh", Content: []byte(remoteScriptBody), Executable: true},
		{Path: remoteSkillDir + "/assets/data.bin", Content: binaryData},
		{Path: remoteSkillDir + "/.hidden/note.txt", Content: []byte(remoteHiddenBody)},
		{Path: remoteSkillDir + "/docs/guide.md", Content: []byte(remoteGuideBody)},
		{Path: remoteSkillDir + "/nested/SKILL.md", Content: []byte(remoteNestedBody)},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	f.write(fixtureAgentsPath, fixtureAgentsBody)
	f.write(fixtureRouterPath, fixtureRouterBody)
	agentsBefore := f.read(fixtureAgentsPath)
	routerBefore := f.read(fixtureRouterPath)

	report, err := f.installRemote(skillapp.InstallRequest{
		Source: "acme/skills", Scope: testSharedScope, Skills: []string{remoteSkillDir},
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "install report=%#v", report)
	assertScratchClean(t)

	manifest := f.read(testManifestFile)
	for _, want := range []string{
		"type: git", "repository: " + fixtureRepoURL, "skill_path: " + remoteSkillDir,
		fixtureDefaultRefLine, "id: " + remoteID, "scope: shared",
	} {
		assert.Contains(t, manifest, want)
	}
	assert.NotContains(t, manifest, "token_env")
	contentDigest := expectedPayloadDigest(relativePayloadFiles(remoteSkillDir+"/", files))
	declarationDigest := expectedDeclarationDigest(testSharedScope, remoteID, remoteSkillDir, fixtureDefaultRef, remoteID)
	var lock struct {
		SchemaVersion int `json:"schema_version"`
		Entries       []struct {
			Scope             string `json:"scope"`
			ID                string `json:"id"`
			DeclarationSHA256 string `json:"declaration_sha256"`
			ContentSHA256     string `json:"content_sha256"`
			Destination       string `json:"destination"`
			Source            struct {
				Type           string `json:"type"`
				Repository     string `json:"repository"`
				SkillPath      string `json:"skill_path"`
				RequestedRef   string `json:"requested_ref"`
				ResolvedCommit string `json:"resolved_commit"`
			} `json:"source"`
		} `json:"entries"`
	}
	require.NoError(t, json.Unmarshal([]byte(f.read(testLockFile)), &lock))
	require.Len(t, lock.Entries, 1)
	entry := lock.Entries[0]
	assert.Equal(t, 1, lock.SchemaVersion)
	assert.Equal(t, testSharedScope, entry.Scope)
	assert.Equal(t, remoteID, entry.ID)
	assert.Equal(t, declarationDigest, entry.DeclarationSHA256)
	assert.Equal(t, contentDigest, entry.ContentSHA256)
	assert.Equal(t, fixtureRepoURL, entry.Source.Repository)
	assert.Equal(t, remoteSkillDir, entry.Source.SkillPath)
	assert.Equal(t, fixtureDefaultRef, entry.Source.RequestedRef)
	assert.Equal(t, fixtureCommitA, entry.Source.ResolvedCommit)
	assert.Equal(t, remoteID, entry.Destination)

	installedDir := fixtureInstalledDir
	assert.Equal(t, remoteSkillBody, f.read(installedDir+"/SKILL.md"))
	assert.Equal(t, remoteScriptBody, f.read(installedDir+"/bin/tool.sh"))
	assert.Equal(t, binaryData, readBytes(t, filepath.Join(f.root, installedDir, "assets/data.bin")))
	assert.Equal(t, remoteHiddenBody, f.read(installedDir+"/.hidden/note.txt"))
	assert.Equal(t, remoteNestedBody, f.read(installedDir+"/nested/SKILL.md"))
	assert.Equal(t, os.FileMode(0o755), fileMode(t, filepath.Join(f.root, installedDir, fixtureToolPath)))
	assert.Equal(t, os.FileMode(0o644), fileMode(t, filepath.Join(f.root, installedDir, fixtureSkillFileName)))
	assert.Equal(t, agentsBefore, f.read(fixtureAgentsPath))
	assert.Equal(t, routerBefore, f.read(fixtureRouterPath))

	receiptRaw := f.read(fixtureOwnershipPath)
	for _, forbidden := range []string{"hidden resource", "echo safe", fixtureToken} {
		assert.NotContains(t, receiptRaw, forbidden)
	}
	var receipt struct {
		SchemaVersion int    `json:"schema_version"`
		Root          string `json:"root"`
		Entries       []struct {
			Scope             string   `json:"scope"`
			ID                string   `json:"id"`
			Target            string   `json:"target"`
			DeclarationSHA256 string   `json:"declaration_sha256"`
			ContentSHA256     string   `json:"content_sha256"`
			Files             []string `json:"files"`
		} `json:"entries"`
	}
	require.NoError(t, json.Unmarshal([]byte(receiptRaw), &receipt))
	assert.Equal(t, 1, receipt.SchemaVersion)
	assert.Equal(t, f.root, receipt.Root)
	require.Len(t, receipt.Entries, 1)
	assert.Equal(t, installedDir, receipt.Entries[0].Target)
	assert.Equal(t, declarationDigest, receipt.Entries[0].DeclarationSHA256)
	assert.Equal(t, contentDigest, receipt.Entries[0].ContentSHA256)
	assert.Equal(t, []string{
		".hidden/note.txt", fixtureSkillFileName, "assets/data.bin", fixtureToolPath, "docs/guide.md", "nested/SKILL.md",
	}, receipt.Entries[0].Files)
	checkReport := f.check()
	assert.False(t, checkReport.HasErrors(), "offline check after install errors=%#v", checkReport.Errors)
	for _, request := range g.requestSnapshot() {
		assert.Equal(t, fixtureAPIHost, request.host)
		assert.Empty(t, request.auth)
	}
}

func TestInstallRootSkillAndDryRunPreserveProtectedTree(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{
		{Path: fixtureSkillFileName, Content: []byte(remoteSkillBody)},
		{Path: "docs/guide.md", Content: []byte(remoteGuideBody)},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	before := f.tree()
	report, err := f.installRemote(skillapp.InstallRequest{
		Source: "https://github.com/acme/skills", Scope: testSharedScope, DryRun: true,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "dry install report=%#v", report)
	assert.Equal(t, before, f.tree(), "dry-run install changed protected tree")
	assertScratchClean(t)
	proposed := summarizeActions(report.Proposed)
	for _, want := range []string{
		"create skills/shared/skills/SKILL.md",
		"create skills/shared/skills/docs/guide.md",
		"replace " + testManifestFile,
		"create " + testLockFile,
		"create .chameleon/skills-owned.json",
	} {
		assert.Contains(t, proposed, want)
	}
	report, err = f.installRemote(skillapp.InstallRequest{
		Source: "https://github.com/acme/skills", Scope: testSharedScope,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "root install report=%#v", report)
	assert.Contains(t, f.read(testManifestFile), "skill_path: .")
	assert.Contains(t, f.read(testLockFile), `"skill_path":"."`)
	assert.Contains(t, f.read(testLockFile), `"requested_ref":"`+fixtureDefaultRef+`"`)
	assert.Equal(t, remoteSkillBody, f.read("skills/shared/skills/SKILL.md"))
	assert.Equal(t, remoteGuideBody, f.read("skills/shared/skills/docs/guide.md"))
	receipt := f.read(fixtureOwnershipPath)
	assert.Contains(t, receipt, `"target":"skills/shared/skills"`)
	assert.False(t, f.check().HasErrors())
	assertScratchClean(t)
}

func TestInstallSelectionDiscoveryAmbiguityAndAll(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	alphaFiles := []fixtureFile{
		{Path: fixtureAlphaSkillPath, Content: []byte(remoteSkillBody)},
		{Path: "alpha/data.txt", Content: []byte(fixtureAlphaData)},
	}
	betaFiles := []fixtureFile{
		{Path: fixtureBetaSkillPath, Content: []byte(remoteSkillBody)},
		{Path: "beta/data.txt", Content: []byte(fixtureBetaData)},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, append(append([]fixtureFile(nil), alphaFiles...), betaFiles...))
	before := f.tree()
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.True(t, report.HasConflicts())
	assert.True(t, hasConflictCode(report.Conflicts, "skill.install_selection_ambiguous"))
	assert.Contains(t, conflictText(report.Conflicts), fixtureAlphaName)
	assert.Contains(t, conflictText(report.Conflicts), fixtureBetaName)
	assert.Equal(t, before, f.tree(), "ambiguous selection changed tree")
	assert.Zero(t, g.hitCount(fixtureBlobPrefix+fixtureBlobID(alphaFiles[0].Content)))
	assertScratchClean(t)

	report, err = f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, Skills: []string{fixtureBetaName},
		ID: "chosen", Destination: "nested-beta",
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "explicit selection report=%#v", report)
	assert.Equal(t, remoteSkillBody, f.read("skills/shared/nested-beta/SKILL.md"))
	assert.Equal(t, fixtureBetaData, f.read("skills/shared/nested-beta/data.txt"))
	_, statErr := os.Lstat(filepath.Join(f.root, "skills/shared/alpha"))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "unselected alpha was installed")
	_, statErr = os.Lstat(filepath.Join(f.root, "skills/shared/chosen"))
	assert.True(t, errors.Is(statErr, os.ErrNotExist), "destination did not replace default id target")

	fAll, gAll := newGitHubManifestFixture(t)
	gAll.addCommitRef(fixtureCommitA, fixtureTreeA, append(append([]fixtureFile(nil), alphaFiles...), betaFiles...))
	report, err = fAll.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, All: true,
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "all selection report=%#v", report)
	assert.Equal(t, remoteSkillBody, fAll.read("skills/shared/alpha/SKILL.md"))
	assert.Equal(t, remoteSkillBody, fAll.read("skills/shared/beta/SKILL.md"))
	assert.Equal(t, fixtureAlphaData, fAll.read("skills/shared/alpha/data.txt"))
	assert.Equal(t, fixtureBetaData, fAll.read("skills/shared/beta/data.txt"))
	assert.False(t, fAll.check().HasErrors())

	beforeFlags := fAll.tree()
	_, err = fAll.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, All: true, ID: "single",
	})
	require.ErrorIs(t, err, skillapp.ErrInstallSingle)
	_, err = fAll.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, Skills: []string{fixtureAlphaName, fixtureBetaName}, ID: "single",
	})
	require.ErrorIs(t, err, skillapp.ErrInstallSingle)
	_, err = fAll.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, All: true, Skills: []string{fixtureAlphaName},
	})
	require.ErrorIs(t, err, skillapp.ErrInstallSelection)
	assert.Equal(t, beforeFlags, fAll.tree(), "invalid selection flags changed tree")
}

func TestInstallInvalidInferredIDRequiresAlias(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{
		{Path: "Bad-Skill/SKILL.md", Content: []byte(remoteSkillBody)},
		{Path: "Bad-Skill/data.txt", Content: []byte("bad id\n")},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	before := f.tree()
	report, err := f.installRemote(skillapp.InstallRequest{Source: fixtureRepoURL, Scope: testSharedScope})
	require.NoError(t, err)
	require.True(t, report.HasConflicts())
	assert.True(t, hasConflictCode(report.Conflicts, "skill.install_id_invalid"))
	assert.Contains(t, conflictText(report.Conflicts), "--id")
	assert.Equal(t, before, f.tree(), "invalid inferred id changed tree")
	report, err = f.installRemote(skillapp.InstallRequest{
		Source: fixtureRepoURL, Scope: testSharedScope, ID: "good-id",
	})
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "alias install report=%#v", report)
	assert.Equal(t, remoteSkillBody, f.read("skills/shared/good-id/SKILL.md"))
	assert.Contains(t, f.read(testManifestFile), "skill_path: Bad-Skill")
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return data
}

func fileMode(t *testing.T, path string) os.FileMode {
	t.Helper()
	info, err := os.Lstat(path)
	require.NoError(t, err)
	return info.Mode().Perm()
}

func summarizeActions(actions []change.Summary) []string {
	result := make([]string, 0, len(actions))
	for _, action := range actions {
		result = append(result, string(action.Kind)+" "+action.Path)
	}
	return result
}

func conflictText(conflicts []diagnostic.Diagnostic) string {
	parts := make([]string, 0, len(conflicts))
	for _, finding := range conflicts {
		parts = append(parts, finding.Message+" "+finding.Fix)
	}
	return strings.Join(parts, "\n")
}
