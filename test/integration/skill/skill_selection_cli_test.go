package skill_test

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
)

const (
	fixtureCLIJSONFormat = "json"
	fixtureCLITextFormat = "text"
)

func newAmbiguousCLISkillFixture(t *testing.T) (*fixture, *githubFixture) {
	t.Helper()
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{
		{Path: fixtureAlphaSkillPath, Content: []byte(remoteSkillBody)},
		{Path: testAlphaDataPath, Content: []byte(fixtureAlphaData)},
		{Path: fixtureBetaSkillPath, Content: []byte(remoteSkillBody)},
		{Path: "beta/data.txt", Content: []byte(fixtureBetaData)},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	return f, g
}

func assertNoAmbiguousWrites(t *testing.T, f *fixture, before map[string]string) {
	t.Helper()
	assert.Equal(t, before, f.tree(), "failed selection changed protected tree")
	assertScratchClean(t)
}

func TestSkillCLIRealTTYSelectionSupportsOneMultipleAllAndCancel(t *testing.T) {
	cases := []struct {
		name       string
		input      string
		wantExit   int
		wantPrompt bool
		wantAlpha  bool
		wantBeta   bool
	}{
		{name: "one", input: "2\n", wantExit: 0, wantPrompt: true, wantBeta: true},
		{name: "multiple", input: "1 2\n", wantExit: 0, wantPrompt: true, wantAlpha: true, wantBeta: true},
		{name: "all", input: "all\n", wantExit: 0, wantPrompt: true, wantAlpha: true, wantBeta: true},
		{name: "cancel", input: "cancel\n", wantExit: 2, wantPrompt: true},
		{name: "invalid", input: "nope\n", wantExit: 2, wantPrompt: true},
		{name: "eof", input: "\x04", wantExit: 2, wantPrompt: true},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			f, _ := newAmbiguousCLISkillFixture(t)
			master, slave := openTestPTY(t)
			_, err := master.WriteString(testCase.input)
			require.NoError(t, err)
			before := f.tree()
			exit, stdout, stderr := runSkillCLIWithStdin(t, f, slave,
				fixtureCLISkillCommand, fixtureCLIInstallCommand, fixtureRepoURL,
				testCLIScopeFlag, testSharedScope, fixtureCLIRootFlag, f.root,
			)
			require.Equal(t, testCase.wantExit, exit, "exit stdout=%q stderr=%q", stdout, stderr)
			if testCase.wantPrompt {
				assert.Contains(t, stdout, testSelectionPromptHeader)
				assert.Contains(t, stdout, "1. "+fixtureAlphaName)
				assert.Contains(t, stdout, "2. "+fixtureBetaName)
			}
			if testCase.wantExit != 0 {
				assert.NotEmpty(t, stderr)
				assertNoAmbiguousWrites(t, f, before)
				return
			}
			assert.Empty(t, stderr)
			_, alphaErr := os.Lstat(filepath.Join(f.root, fixtureSkillsFolder, testSharedScope, fixtureAlphaName, fixtureSkillFileName))
			_, betaErr := os.Lstat(filepath.Join(f.root, fixtureSkillsFolder, testSharedScope, fixtureBetaName, fixtureSkillFileName))
			assert.Equal(t, testCase.wantAlpha, alphaErr == nil, "alpha presence wrong")
			assert.Equal(t, testCase.wantBeta, betaErr == nil, "beta presence wrong")
			assertScratchClean(t)
		})
	}
}

func TestSkillCLIExplicitAndSingleCandidateTTYNeverPrompt(t *testing.T) {
	t.Run("explicit skill", func(t *testing.T) {
		f, _ := newAmbiguousCLISkillFixture(t)
		master, slave := openTestPTY(t)
		_, err := master.WriteString("2\n")
		require.NoError(t, err)
		exit, stdout, stderr := runSkillCLIWithStdin(t, f, slave,
			fixtureCLISkillCommand, fixtureCLIInstallCommand, fixtureRepoURL,
			testCLIScopeFlag, testSharedScope, "--skill", fixtureAlphaName, fixtureCLIRootFlag, f.root,
		)
		require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
		assert.NotContains(t, stdout, testSelectionPromptHeader)
		assert.Empty(t, stderr)
		_, alphaErr := os.Lstat(filepath.Join(f.root, fixtureSkillsFolder, testSharedScope, fixtureAlphaName, fixtureSkillFileName))
		require.NoError(t, alphaErr)
		_, betaErr := os.Lstat(filepath.Join(f.root, fixtureSkillsFolder, testSharedScope, fixtureBetaName))
		assert.ErrorIs(t, betaErr, os.ErrNotExist)
		assertScratchClean(t)
	})
	t.Run("single candidate", func(t *testing.T) {
		f, g := newGitHubManifestFixture(t)
		g.addCommitRef(fixtureCommitA, fixtureTreeA, []fixtureFile{
			{Path: fixtureAlphaSkillPath, Content: []byte(remoteSkillBody)},
		})
		master, slave := openTestPTY(t)
		_, err := master.WriteString("2\n")
		require.NoError(t, err)
		exit, stdout, stderr := runSkillCLIWithStdin(t, f, slave,
			fixtureCLISkillCommand, fixtureCLIInstallCommand, fixtureRepoURL,
			testCLIScopeFlag, testSharedScope, fixtureCLIRootFlag, f.root,
		)
		require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
		assert.NotContains(t, stdout, testSelectionPromptHeader)
		_, alphaErr := os.Lstat(filepath.Join(f.root, fixtureSkillsFolder, testSharedScope, fixtureAlphaName, fixtureSkillFileName))
		require.NoError(t, alphaErr)
		assertScratchClean(t)
	})
}

func TestSkillCLINonTTYAndJSONNeverReadStdin(t *testing.T) {
	for _, format := range []string{fixtureCLITextFormat, fixtureCLIJSONFormat} {
		t.Run("pipe "+format, func(t *testing.T) {
			f, _ := newAmbiguousCLISkillFixture(t)
			reader, writer, err := os.Pipe()
			require.NoError(t, err)
			_, err = writer.WriteString("2\n")
			require.NoError(t, err)
			require.NoError(t, writer.Close())
			before := f.tree()
			exit, stdout, stderr := runSkillCLIWithStdin(t, f, reader,
				fixtureCLISkillCommand, fixtureCLIInstallCommand, fixtureRepoURL,
				testCLIScopeFlag, testSharedScope, testCLIFormatFlag, format, fixtureCLIRootFlag, f.root,
			)
			require.Equal(t, 1, exit, testCLIOutputFormat, stdout, stderr)
			assert.Empty(t, stderr)
			assert.NotContains(t, stdout, testSelectionPromptHeader)
			if format == fixtureCLIJSONFormat {
				var parsed map[string]any
				require.NoError(t, json.Unmarshal([]byte(stdout), &parsed), "json=%q", stdout)
			} else {
				assert.Contains(t, stdout, testCodeSelectionAmbiguous)
			}
			assertNoAmbiguousWrites(t, f, before)
			remaining, readErr := io.ReadAll(reader)
			require.NoError(t, readErr)
			assert.Equal(t, "2\n", string(remaining), "non-TTY CLI read stdin")
			require.NoError(t, reader.Close())
		})
	}
	t.Run("real tty json", func(t *testing.T) {
		f, _ := newAmbiguousCLISkillFixture(t)
		master, slave := openTestPTY(t)
		_, err := master.WriteString("2\n")
		require.NoError(t, err)
		before := f.tree()
		exit, stdout, stderr := runSkillCLIWithStdin(t, f, slave,
			fixtureCLISkillCommand, fixtureCLIInstallCommand, fixtureRepoURL,
			testCLIScopeFlag, testSharedScope, testCLIFormatFlag, fixtureCLIJSONFormat, fixtureCLIRootFlag, f.root,
		)
		require.Equal(t, 1, exit, testCLIOutputFormat, stdout, stderr)
		assert.Empty(t, stderr)
		assert.NotContains(t, stdout, testSelectionPromptHeader)
		var parsed map[string]any
		require.NoError(t, json.Unmarshal([]byte(stdout), &parsed), "json=%q", stdout)
		assertNoAmbiguousWrites(t, f, before)
	})
}

func TestSkillCLIUpdateCheckImportRemoveRecoverLifecycle(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	installFixtureSkill(t, f, g, installedPayloadFiles())
	filesB := installedPayloadFiles()
	filesB[0] = fixtureFile{Path: remoteSkillDir + "/SKILL.md", Content: []byte("---\nname: remote-review\ndescription: Updated\n---\n# Updated\n")}
	g.addCommitRef(fixtureCommitB, fixtureTreeB, filesB)
	exit, stdout, stderr := runSkillCLI(t, f,
		fixtureCLISkillCommand, "check-updates", fixtureCLIRootFlag, f.root, testCLIFormatFlag, fixtureCLIJSONFormat,
	)
	require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
	var checkParsed struct {
		Items []map[string]any `json:"items"`
	}
	require.NoError(t, json.Unmarshal([]byte(stdout), &checkParsed))
	require.Len(t, checkParsed.Items, 1)
	assert.Equal(t, skillapp.UpdateStatusAvailable, checkParsed.Items[0]["status"])
	exit, stdout, stderr = runSkillCLI(t, f,
		fixtureCLISkillCommand, "update", fixtureCLIRootFlag, f.root, "--dry-run",
	)
	require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
	assert.Contains(t, stdout, "Dry run: true")
	assert.Contains(t, stdout, "replace chameleon.skills.lock.json")
	exit, stdout, stderr = runSkillCLI(t, f, fixtureCLISkillCommand, "update", fixtureCLIRootFlag, f.root)
	require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
	assert.Contains(t, f.read(fixtureInstalledSkillPath), "# Updated")
	sourceDir := t.TempDir() + "/" + importSourceName
	writeExternal(t, sourceDir, fixtureSkillFileName, []byte(importSkillContent), testFileMode)
	exit, stdout, stderr = runSkillCLI(t, f,
		fixtureCLISkillCommand, "import", "--path", sourceDir, testCLIScopeFlag, testSharedScope, fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
	assert.Contains(t, stdout, testCLICommittedPrefix)
	exit, stdout, stderr = runSkillCLI(t, f,
		fixtureCLISkillCommand, "delete", testSharedScope+"/"+importSourceName, fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
	assert.Contains(t, f.tree()["skills/shared/"+importSourceName+"/SKILL.md"], importSkillContent)
	f.remove(testLockFile)
	exit, stdout, stderr = runSkillCLI(t, f,
		fixtureCLISkillCommand, "recover-metadata", testSharedScope+"/"+remoteID,
		"--source", fixtureRepoURL, fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 0, exit, testCLIOutputFormat, stdout, stderr)
	assert.Contains(t, stdout, testCLICommittedPrefix)
	assert.NotEmpty(t, f.read(testLockFile))
	assertScratchClean(t)
}
