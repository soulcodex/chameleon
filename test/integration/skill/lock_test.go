package skill_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const skillTreeResourcePath = "docs/ref.md"

func customContainerManifest(reverse bool) string {
	scopes := "      alpha: {path: alpha-root}\n      beta: {path: beta-root}\n"
	if reverse {
		scopes = "      beta: {path: beta-root}\n      alpha: {path: alpha-root}\n"
	}
	zeta := "      - id: zeta\n" +
		"        scope: alpha\n" +
		"        enabled: true\n" +
		"        destination: installed/zeta\n" +
		"        source: {type: local, path: tree}\n"
	alpha := "      - id: alpha-skill\n" +
		"        scope: beta\n" +
		"        source: {type: local, path: tree}\n"
	entries := zeta + alpha
	if reverse {
		entries = alpha + zeta
	}
	return "api_version: chameleon.soulcodex.link/v1alpha\n" +
		"locations:\n" +
		"  skills:\n" +
		"    folder: skill-store\n" +
		"    default_profile: default\n" +
		"    scopes:\n" + scopes +
		"    profiles:\n" +
		"      default: {scopes: [alpha, beta]}\n" +
		"    entries:\n" + entries +
		"mcp:\n  servers: []\n"
}

func writeCustomContainerFixture(t *testing.T, reverse bool) *fixture {
	t.Helper()
	f := newFixture(t)
	f.writeMode(testManifestFile, customContainerManifest(reverse), testFileMode)
	f.write("skill-store/alpha-root/tree/SKILL.md", validSkillContent("zeta", testAlphaDescription, testAlphaHeading))
	f.write("skill-store/alpha-root/tree/"+skillTreeResourcePath, "# alpha ref\n")
	f.write("skill-store/alpha-root/tree/.hidden.txt", "HIDDEN_ALPHA\n")
	f.write("skill-store/beta-root/tree/SKILL.md", validSkillContent("alpha-skill", testBetaDescription, testBetaHeading))
	f.write(testDecoySkillPath, "DECOY_OLD_CONTAINER_MARKER\n")
	f.write("skills/beta-root/tree/SKILL.md", "DECOY_OLD_CONTAINER_MARKER\n")
	return f
}

func TestCustomContainerResolvesOneTreeIntoDeterministicLock(t *testing.T) {
	first := writeCustomContainerFixture(t, false)
	second := writeCustomContainerFixture(t, true)
	decoyBefore := first.read(testDecoySkillPath)

	report, err := first.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "first lock report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.Equal(t, testLockFile, report.Committed[0].Path)
	report, err = second.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "second lock report=%#v", report)

	firstLock := first.read(testLockFile)
	secondLock := second.read(testLockFile)
	assert.Equal(t, firstLock, secondLock, "declaration and scope ordering changed lock bytes")
	for _, want := range []string{
		`"schema_version":1`,
		`"scope":"alpha","id":"zeta"`,
		`"scope":"beta","id":"alpha-skill"`,
		`"path":"tree"`,
		`"destination":"installed/zeta"`,
	} {
		assert.Contains(t, firstLock, want)
	}
	assert.NotContains(t, firstLock, "skill-store/")
	assert.Equal(t, decoyBefore, first.read(testDecoySkillPath))
	assert.True(t, strings.Index(firstLock, `"id":"zeta"`) < strings.Index(firstLock, `"id":"alpha-skill"`), "lock entries not sorted by scope and id")

	for _, fixture := range []*fixture{first, second} {
		checkReport := fixture.check()
		assert.False(t, checkReport.HasErrors(), "check errors = %#v", checkReport.Errors)
		assert.Empty(t, checkReport.Warnings)
		_, statErr := os.Lstat(filepath.Join(fixture.root, fixtureSkillsFolder, "alpha-root"))
		require.NoError(t, statErr, "decoy old container disappeared")
	}

	first.chmod(testLockFile, testManifestMode)
	lockedBytes := first.read(testLockFile)
	report, err = first.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "repeat lock report=%#v", report)
	assert.Empty(t, report.Proposed)
	assert.Empty(t, report.Committed)
	assert.Equal(t, lockedBytes, first.read(testLockFile), "no-op lock changed exact bytes")
	info, err := os.Lstat(filepath.Join(first.root, testLockFile))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(testManifestMode), info.Mode().Perm(), "no-op lock changed mode")

	var pretty bytes.Buffer
	require.NoError(t, json.Indent(&pretty, []byte(lockedBytes), "", "  "))
	formatted := pretty.String() + "\n"
	first.writeMode(testLockFile, formatted, testManifestMode)
	report, err = first.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "formatted no-op lock report=%#v", report)
	assert.Empty(t, report.Committed)
	assert.Equal(t, formatted, first.read(testLockFile), "no-op lock reformatted existing bytes")
}
