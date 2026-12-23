package skill_test

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	cobracli "github.com/soulcodex/chameleon/internal/adapters/cli/cobra"
	"github.com/soulcodex/chameleon/internal/adapters/output"
	"github.com/soulcodex/chameleon/internal/application"
	"github.com/soulcodex/chameleon/internal/application/check"
)

func runSkillCLI(t *testing.T, f *fixture, args ...string) (int, string, string) {
	t.Helper()
	return runSkillCLIWithStdin(t, f, bytes.NewBuffer(nil), args...)
}

func runSkillCLIWithStdin(t *testing.T, f *fixture, stdin io.Reader, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	identity := application.Identity{Product: application.ProductName, Version: "dev", Source: "dev"}
	cli := cobracli.New(
		identity, check.UseCase{}, nil, nil, nil, nil, nil, nil, nil, f.service, nil, nil,
		output.New(&stdout), stdin, &stdout, &stderr,
	)
	exit := cli.Run(context.Background(), args)
	return exit, stdout.String(), stderr.String()
}

func TestSkillCLIInstallAliasAndLockedRestoreWithControlledHTTPS(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := installedPayloadFiles()
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	exit, stdout, stderr := runSkillCLI(t, f,
		fixtureCLISkillCommand, "add", "acme/skills", testCLIScopeFlag, testSharedScope, fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 0, exit, "skill add exit=%d stdout=%q stderr=%q", exit, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCLICommittedPrefix)
	installedDir := fixtureInstalledDir
	assert.Equal(t, remoteSkillBody, f.read(installedDir+"/SKILL.md"))
	assert.Equal(t, remoteScriptBody, f.read(installedDir+"/bin/tool.sh"))
	assert.Contains(t, f.read(testManifestFile), "skill_path: "+remoteSkillDir)
	manifestBefore := f.read(testManifestFile)
	lockBefore := f.read(testLockFile)

	g.addCommitRef(fixtureCommitB, fixtureTreeB, []fixtureFile{
		{Path: remoteSkillDir + "/SKILL.md", Content: []byte("---\nname: latest\ndescription: Latest\n---\n# Latest\n")},
	})
	require.NoError(t, os.RemoveAll(filepath.Join(f.root, installedDir)))
	refHits := g.hitCount(fixtureRefPrefix + "heads/main")
	exit, stdout, stderr = runSkillCLI(t, f,
		fixtureCLISkillCommand, fixtureCLIInstallCommand, "--locked", fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 0, exit, "locked install exit=%d stdout=%q stderr=%q", exit, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCLICommittedPrefix)
	assert.Equal(t, remoteSkillBody, f.read(installedDir+"/SKILL.md"))
	assert.Equal(t, remoteScriptBody, f.read(installedDir+"/bin/tool.sh"))
	assert.Equal(t, manifestBefore, f.read(testManifestFile))
	assert.Equal(t, lockBefore, f.read(testLockFile))
	assert.Equal(t, refHits, g.hitCount(fixtureRefPrefix+"heads/main"), "CLI locked restore resolved branch tip")
	assertScratchClean(t)

	beforeLockedFlags := f.tree()
	exit, stdout, stderr = runSkillCLI(t, f,
		fixtureCLISkillCommand, fixtureCLIInstallCommand, "--locked", "--ref", fixtureDefaultRef, fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 2, exit)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "does not accept")
	assert.Equal(t, beforeLockedFlags, f.tree(), "invalid locked invocation changed tree")
}

func TestSkillCLIAmbiguousSelectionReturnsConflictWithoutPrompting(t *testing.T) {
	f, g := newGitHubManifestFixture(t)
	files := []fixtureFile{
		{Path: fixtureAlphaSkillPath, Content: []byte(remoteSkillBody)},
		{Path: fixtureBetaSkillPath, Content: []byte(remoteSkillBody)},
	}
	g.addCommitRef(fixtureCommitA, fixtureTreeA, files)
	before := f.tree()
	exit, stdout, stderr := runSkillCLI(t, f,
		fixtureCLISkillCommand, fixtureCLIInstallCommand, fixtureRepoURL, testCLIScopeFlag, testSharedScope,
		testCLIFormatFlag, fixtureCLIJSONFormat, fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 1, exit, "ambiguous selection exit=%d stdout=%q stderr=%q", exit, stdout, stderr)
	assert.Empty(t, stderr)
	assert.Contains(t, stdout, testCodeSelectionAmbiguous)
	assert.Contains(t, stdout, fixtureAlphaName)
	assert.Contains(t, stdout, fixtureBetaName)
	assert.Equal(t, before, f.tree(), "ambiguous CLI install changed tree")
	assertScratchClean(t)

	exit, stdout, stderr = runSkillCLI(t, f,
		fixtureCLISkillCommand, fixtureCLIInstallCommand, fixtureCLIRootFlag, f.root,
	)
	require.Equal(t, 2, exit)
	assert.Empty(t, stdout)
	assert.Contains(t, stderr, "requires <source>")
	assert.Equal(t, before, f.tree())
	assertScratchClean(t)
}
