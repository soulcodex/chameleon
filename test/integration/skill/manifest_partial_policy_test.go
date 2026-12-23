package skill_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	partialManifestFinding = "location.duplicate_entry"
	partialRulesFolder     = "custom-rules"
	partialSkillsFolder    = "custom-skills"
	partialRulePath        = "one.md"
	partialScopePath       = "shared-root"
)

func TestSkillReadersRetainParsedManifestForSemanticInvalidInput(t *testing.T) {
	f := newFixture(t)
	f.writeMode(testManifestFile, `api_version: chameleon.soulcodex.link/v1alpha
locations:
  rules:
    folder: custom-rules
    entries:
      - path: one.md
      - path: one.md
  skills:
    folder: custom-skills
    default_profile: default
    scopes:
      shared: {path: shared-root}
    profiles:
      default: {scopes: [shared]}
    entries:
      - id: sample
        scope: shared
        enabled: true
        source: {type: local, path: bundle}
mcp:
  servers: []
`, testManifestMode)
	before := f.tree()

	intent, err := f.mutator.LoadSkillManifest(context.Background(), skillapp.ManifestLoadRequest{Selection: f.selection()})
	require.NoError(t, err)
	assert.False(t, intent.ManifestValid)
	require.NotEmpty(t, intent.Findings)
	assert.Equal(t, partialManifestFinding, intent.Findings[0].Code)
	assert.Equal(t, harness.Folder(partialRulesFolder), intent.Manifest.Locations.Rules.Folder)
	assert.Equal(t, []harness.RelativePath{partialRulePath, partialRulePath}, intent.Manifest.Locations.Rules.Entries)
	assert.Equal(t, harness.Folder(partialSkillsFolder), intent.Manifest.Locations.Skills.Folder)
	assert.Equal(t, harness.RelativePath(partialScopePath), intent.Manifest.Locations.Skills.Scopes[testSharedScope])
	require.Len(t, intent.Manifest.Locations.Skills.Entries, 1)
	assert.Equal(t, harness.PortableID("sample"), intent.Manifest.Locations.Skills.Entries[0].ID)
	assert.Equal(t, harness.SkillSourceLocal, intent.Manifest.Locations.Skills.Entries[0].Source.Kind)
	assert.Equal(t, before, f.tree(), "LoadSkillManifest changed harness tree")

	snapshot, err := f.mutator.LoadSkills(context.Background(), skillapp.LoadRequest{Selection: f.selection()})
	require.NoError(t, err)
	assert.False(t, snapshot.ManifestValid)
	require.NotEmpty(t, snapshot.ManifestFindings)
	assert.Equal(t, partialManifestFinding, snapshot.ManifestFindings[0].Code)
	assert.Equal(t, harness.Folder(partialRulesFolder), snapshot.Manifest.Locations.Rules.Folder)
	assert.Equal(t, []harness.RelativePath{partialRulePath, partialRulePath}, snapshot.Manifest.Locations.Rules.Entries)
	assert.Equal(t, harness.Folder(partialSkillsFolder), snapshot.Manifest.Locations.Skills.Folder)
	assert.Equal(t, harness.RelativePath(partialScopePath), snapshot.Manifest.Locations.Skills.Scopes[testSharedScope])
	assert.Empty(t, snapshot.Scans)
	assert.Equal(t, before, f.tree(), "LoadSkills changed harness tree")
}
