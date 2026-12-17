package skill_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const profileFixtureManifest = `# keep profile comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
      work: {path: work-root}
      personal: {path: personal-root}
    profiles:
      default: {scopes: [shared]}
    entries: []
mcp:
  servers: []
`

func TestProfilesRequireExplicitScopesAndPreserveDefaultIntent(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, profileFixtureManifest, testManifestMode)
	beforeDry := f.tree()
	report, err := f.addProfile(testTeamProfile, "shared,work", true)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "dry-run profile add report=%#v", report)
	assert.Equal(t, beforeDry, f.tree(), "dry-run profile add changed tree")

	report, err = f.addProfile(testTeamProfile, "shared,work", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "profile add report=%#v", report)
	require.Len(t, report.Committed, 1)
	manifest := f.read(testManifestFile)
	for _, want := range []string{
		"# keep profile comment",
		"default: {scopes: [shared]}",
		"team:",
		"scopes:",
		"- shared",
		"- work",
	} {
		assert.Contains(t, manifest, want)
	}
	info, err := os.Lstat(filepath.Join(f.root, testManifestFile))
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(testManifestMode), info.Mode().Perm())

	list, err := f.listProfiles()
	require.NoError(t, err)
	assert.Empty(t, list.Conflicts)
	require.Len(t, list.Profiles, 2)
	assert.Equal(t, testDefaultProf, string(list.Profiles[0].ID))
	assert.Equal(t, testTeamProfile, string(list.Profiles[1].ID))
	assert.Equal(t, []string{testSharedScope, remoteWorkScope}, portableStrings(list.Profiles[1].Scopes))

	beforeConflict := f.tree()
	report, err = f.addProfile(testTeamProfile, testSharedScope, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "duplicate profile report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.profile_exists"))

	report, err = f.addProfile("other", "shared,missing", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "unknown scope report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.scope_reference"))

	report, err = f.addProfile("repeated", "shared,shared", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "repeated scope report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.profile_scope_duplicate"))
	assert.Equal(t, beforeConflict, f.tree(), "rejected profile add changed tree")

	_, err = f.addProfile("bad-list", "Shared", false)
	assert.Error(t, err, "invalid portable scope list accepted")
	assert.Equal(t, beforeConflict, f.tree(), "invalid profile invocation changed tree")

	report, err = f.deleteProfile(testDefaultProf, false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "default profile delete report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.default_profile_delete"))
	assert.Equal(t, beforeConflict, f.tree(), "default profile delete changed tree")

	payloadPath := "skills/work-root/keep.txt"
	f.write(payloadPath, "KEEP_PROFILE_PAYLOAD")
	beforeDelete := f.tree()
	report, err = f.deleteProfile(testTeamProfile, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "delete non-default profile report=%#v", report)
	require.Len(t, report.Committed, 1)
	assert.Equal(t, "KEEP_PROFILE_PAYLOAD", f.read(payloadPath), "profile delete affected payload")
	assert.Equal(t, beforeDelete[payloadPath], f.tree()[payloadPath])

	report, err = f.addProfile("alternate", remoteWorkScope, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "alternate profile add report=%#v", report)
	edited := strings.Replace(f.read(testManifestFile), "default_profile: default", "default_profile: alternate", 1)
	require.NotEqual(t, edited, f.read(testManifestFile))
	f.writeMode(testManifestFile, edited, testManifestMode)
	report, err = f.deleteProfile(testDefaultProf, false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "delete former default profile report=%#v", report)
	assert.NotContains(t, f.read(testManifestFile), "default:")
}

func TestCheckReportsDefaultProfileCollision(t *testing.T) {
	f := newFixture(t)
	scopes := "      shared: {path: shared}\n      custom: {path: custom-root}\n"
	profiles := "      default: {scopes: [shared, custom]}\n"
	entries := "    entries:\n" +
		"      - id: same\n" +
		"        scope: shared\n" +
		"        source: {type: local, path: bundle}\n" +
		"      - id: same\n" +
		"        scope: custom\n" +
		"        source: {type: local, path: bundle}\n"
	writeBaseManifest(f, scopes, profiles, entries)
	for _, tree := range []string{
		"skills/shared/bundle/SKILL.md",
		"skills/custom-root/bundle/SKILL.md",
	} {
		f.write(tree, validSkillContent("same", "Shared skill version", "# body"))
	}
	report, err := f.lock(false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "lock report=%#v", report)

	before := f.tree()
	checkReport := f.check()
	require.Len(t, checkReport.Errors, 1)
	assert.Equal(t, "skill.profile_collision", checkReport.Errors[0].Code)
	assert.Equal(t, testManifestFile, checkReport.Errors[0].Path)
	assert.Equal(t, before, f.tree(), "check changed tree")
}

func portableStrings(values []harness.PortableID) []string {
	result := make([]string, 0, len(values))
	for _, value := range values {
		result = append(result, string(value))
	}
	return result
}
