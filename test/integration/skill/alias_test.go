package skill_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const aliasManifest = `# keep alias comment
api_version: chameleon.soulcodex.link/v1alpha
locations:
  skills:
    folder: skills
    default_profile: default
    scopes:
      shared: {path: shared}
      extra: {path: &scope_root extra-root}
    profiles:
      default: &default_profile {scopes: [shared]}
      mirror: *default_profile
    entries: []
  adapters:
    folder: adapters
    entries:
      - id: opencode
        path: *scope_root
mcp:
  servers: []
`

func TestSkillEditsRefuseAffectedAliasesAndPreserveUnrelatedAliases(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, aliasManifest, testManifestMode)

	beforeDeleteScope := f.tree()
	report, err := f.deleteScope("extra", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "aliased scope delete report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.manifest_alias"))
	assert.Equal(t, beforeDeleteScope, f.tree(), "aliased scope delete changed tree")

	beforeDeleteProfile := f.tree()
	report, err = f.deleteProfile("mirror", false)
	require.NoError(t, err)
	require.True(t, report.HasConflicts(), "aliased profile delete report=%#v", report)
	assert.True(t, hasConflictCode(report.Conflicts, "skill.manifest_alias"))
	assert.Equal(t, beforeDeleteProfile, f.tree(), "aliased profile delete changed tree")

	report, err = f.addScope("third", "third-root", false)
	require.NoError(t, err)
	require.False(t, report.HasConflicts(), "scope add with unrelated aliases report=%#v", report)
	manifest := f.read(testManifestFile)
	for _, want := range []string{"# keep alias comment", "&scope_root", "*scope_root", "&default_profile", "*default_profile", "third:"} {
		assert.Contains(t, manifest, want)
	}
	info, err := f.lock(false)
	require.NoError(t, err)
	require.False(t, info.HasConflicts(), "lock with unrelated aliases report=%#v", info)
}
