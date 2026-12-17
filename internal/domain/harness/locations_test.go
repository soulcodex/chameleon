package harness_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func TestTypedSkillPathResolutionUsesOneRoot(t *testing.T) {
	skills := harness.SkillLocations{
		Folder: "skill-store",
		Scopes: map[harness.PortableID]harness.RelativePath{
			testTeamScope: testTeamRoot,
		},
	}
	local := harness.SkillEntry{
		ID:    "local-skill",
		Scope: testTeamScope,
		Source: harness.SkillSource{
			Kind: harness.SkillSourceLocal,
			Path: "bundle",
		},
	}
	sourcePath, ok := skills.LocalSourcePath(local)
	assert.True(t, ok)
	assert.Equal(t, harness.ResourcePath("skill-store/team-root/bundle"), sourcePath)
	destination, ok := skills.DestinationPath(local)
	assert.True(t, ok)
	assert.Equal(t, harness.ResourcePath("skill-store/team-root/local-skill"), destination)
	explicit := harness.RelativePath("installed/copy")
	local.Destination = &explicit
	destination, ok = skills.DestinationPath(local)
	assert.True(t, ok)
	assert.Equal(t, harness.ResourcePath("skill-store/team-root/installed/copy"), destination)
	remote := local
	remote.Source.Kind = harness.SkillSourceGit
	_, ok = skills.LocalSourcePath(remote)
	assert.False(t, ok, "git skill source resolved as a local harness source")
	remote.Scope = testMissingScope
	_, ok = skills.ScopeRootPath(remote.Scope)
	assert.False(t, ok, "undeclared scope resolved")
	_, ok = skills.DestinationPath(remote)
	assert.False(t, ok, "undeclared scope destination resolved")
}

func TestFolderGrammarRejectsTraversalAndAmbiguousDots(t *testing.T) {
	valid := []string{"rules", "agents.v1", ".chameleon", "a_b-c"}
	for _, raw := range valid {
		_, err := harness.ParseFolder(raw)
		require.NoError(t, err, "ParseFolder(%q) want valid", raw)
	}
	invalid := []string{"", ".", "..", "Rules", "a..b", "a.", "a/b", "index.md", "log.md", ".1"}
	for _, raw := range invalid {
		_, err := harness.ParseFolder(raw)
		assert.Error(t, err, "ParseFolder(%q) succeeded, want invalid", raw)
	}
}
