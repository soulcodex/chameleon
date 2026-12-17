package harness_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	validateManifestPath   = "chameleon.yaml"
	testTeamScope          = "team"
	testTeamRoot           = "team-root"
	testMissingScope       = "missing"
	testSharedFolder       = "shared"
	testAlphaScope         = "alpha"
	testBetaScope          = "beta"
	testDefaultProfileName = "default"
	testSkillReferenceCode = "skill.scope_reference"
	testInvalidEntryCode   = "location.invalid_entry"
	testSameSkillID        = "same"
)

func TestManifestValidateRejectsDuplicateFoldersAndScopeOverlap(t *testing.T) {
	require.Empty(t, harness.DefaultManifest().Validate())
	folderCases := []struct {
		name   string
		mutate func(*harness.Manifest)
	}{
		{
			name: "agents folder",
			mutate: func(m *harness.Manifest) {
				m.Locations.Agents.Folder = harness.Folder(testSharedFolder)
				m.Locations.Rules.Folder = harness.Folder(testSharedFolder)
			},
		},
		{
			name: "skills folder",
			mutate: func(m *harness.Manifest) {
				m.Locations.Skills.Folder = harness.Folder(testSharedFolder)
				m.Locations.Rules.Folder = harness.Folder(testSharedFolder)
			},
		},
		{
			name: "adapters folder",
			mutate: func(m *harness.Manifest) {
				m.Locations.Adapters.Folder = harness.Folder(testSharedFolder)
				m.Locations.Agents.Folder = harness.Folder(testSharedFolder)
			},
		},
		{
			name: "state folder",
			mutate: func(m *harness.Manifest) {
				m.Locations.State = harness.Folder(testSharedFolder)
				m.Locations.Skills.Folder = harness.Folder(testSharedFolder)
			},
		},
	}
	for _, testCase := range folderCases {
		t.Run(testCase.name, func(t *testing.T) {
			manifest := harness.DefaultManifest()
			testCase.mutate(&manifest)
			findings := manifest.Validate()
			require.Len(t, findings, 1)
			assert.Equal(t, "location.folder_collision", findings[0].Code)
			assert.Equal(t, validateManifestPath, findings[0].Path)
			assert.Equal(t, diagnostic.Error, findings[0].Severity)
		})
	}

	scopeCases := []struct {
		name      string
		scopes    map[harness.PortableID]harness.RelativePath
		wantFound bool
	}{
		{
			name: "equal roots",
			scopes: map[harness.PortableID]harness.RelativePath{
				testAlphaScope: testSharedFolder, testBetaScope: testSharedFolder,
			},
			wantFound: true,
		},
		{
			name: "nested roots",
			scopes: map[harness.PortableID]harness.RelativePath{
				testAlphaScope: testSharedFolder, testBetaScope: testSharedFolder + "/nested",
			},
			wantFound: true,
		},
		{
			name: "sibling roots",
			scopes: map[harness.PortableID]harness.RelativePath{
				testAlphaScope: testSharedFolder + "/a", testBetaScope: testSharedFolder + "/b",
			},
			wantFound: false,
		},
	}
	for _, testCase := range scopeCases {
		t.Run(testCase.name, func(t *testing.T) {
			manifest := harness.DefaultManifest()
			manifest.Locations.Skills.Scopes = testCase.scopes
			findings := manifest.Validate()
			if !testCase.wantFound {
				assert.Empty(t, findings)
				return
			}
			require.Len(t, findings, 1)
			assert.Equal(t, "location.scope_collision", findings[0].Code)
			assert.Equal(t, validateManifestPath, findings[0].Path)
		})
	}
}

func TestManifestValidateConceptEntriesAndAdapterIDs(t *testing.T) {
	entryCases := []struct {
		name    string
		mutate  func(*harness.Manifest)
		want    string
		wantLen int
	}{
		{
			name: "invalid rules path",
			mutate: func(m *harness.Manifest) {
				m.Locations.Rules.Entries = []harness.RelativePath{"../outside.md"}
			},
			want: testInvalidEntryCode, wantLen: 1,
		},
		{
			name: "reserved rules index",
			mutate: func(m *harness.Manifest) {
				m.Locations.Rules.Entries = []harness.RelativePath{"nested/index.md"}
			},
			want: testInvalidEntryCode, wantLen: 1,
		},
		{
			name: "reserved agents log",
			mutate: func(m *harness.Manifest) {
				m.Locations.Agents.Entries = []harness.RelativePath{"log.md"}
			},
			want: testInvalidEntryCode, wantLen: 1,
		},
		{
			name: "duplicate rules entry",
			mutate: func(m *harness.Manifest) {
				m.Locations.Rules.Entries = []harness.RelativePath{"rule.md", "rule.md"}
			},
			want: "location.duplicate_entry", wantLen: 1,
		},
		{
			name: "duplicate agents entry",
			mutate: func(m *harness.Manifest) {
				m.Locations.Agents.Entries = []harness.RelativePath{"team/role.md", "team/role.md"}
			},
			want: "location.duplicate_entry", wantLen: 1,
		},
		{
			name: "duplicate adapter id",
			mutate: func(m *harness.Manifest) {
				m.Locations.Adapters.Entries = []harness.AdapterEntry{
					{ID: "local", Path: "local/settings.jsonc"},
					{ID: "local", Path: "other/settings.jsonc"},
				}
			},
			want: "adapter.duplicate_id", wantLen: 1,
		},
	}
	for _, testCase := range entryCases {
		t.Run(testCase.name, func(t *testing.T) {
			manifest := harness.DefaultManifest()
			testCase.mutate(&manifest)
			findings := manifest.Validate()
			require.Len(t, findings, testCase.wantLen)
			assert.Equal(t, testCase.want, findings[0].Code)
			assert.Equal(t, validateManifestPath, findings[0].Path)
		})
	}
}

func TestManifestValidateSkillReferencesAndDuplicatePairs(t *testing.T) {
	t.Run("default profile missing", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		missing := harness.PortableID("missing-profile")
		manifest.Locations.Skills.DefaultProfile = &missing
		manifest.Locations.Skills.Scopes = map[harness.PortableID]harness.RelativePath{testTeamScope: testTeamRoot}
		manifest.Locations.Skills.Profiles = map[harness.PortableID][]harness.PortableID{testDefaultProfileName: {testTeamScope}}
		findings := manifest.Validate()
		require.Len(t, findings, 1)
		assert.Equal(t, testSkillReferenceCode, findings[0].Code)
		assert.Equal(t, validateManifestPath, findings[0].Path)
	})

	t.Run("profile references undeclared scope", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		defaultProfile := harness.PortableID(testDefaultProfileName)
		manifest.Locations.Skills.DefaultProfile = &defaultProfile
		manifest.Locations.Skills.Scopes = map[harness.PortableID]harness.RelativePath{testTeamScope: testTeamRoot}
		manifest.Locations.Skills.Profiles = map[harness.PortableID][]harness.PortableID{
			testDefaultProfileName: {testTeamScope, testMissingScope},
		}
		findings := manifest.Validate()
		require.Len(t, findings, 1)
		assert.Equal(t, testSkillReferenceCode, findings[0].Code)
		assert.Equal(t, validateManifestPath, findings[0].Path)
	})

	t.Run("entry references undeclared scope", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Locations.Skills.Scopes = map[harness.PortableID]harness.RelativePath{testTeamScope: testTeamRoot}
		manifest.Locations.Skills.Entries = []harness.SkillEntry{
			{ID: "skill-a", Scope: testMissingScope},
		}
		findings := manifest.Validate()
		require.Len(t, findings, 1)
		assert.Equal(t, testSkillReferenceCode, findings[0].Code)
		assert.Equal(t, validateManifestPath, findings[0].Path)
	})

	t.Run("duplicate scope and id pair only", func(t *testing.T) {
		manifest := harness.DefaultManifest()
		manifest.Locations.Skills.Scopes = map[harness.PortableID]harness.RelativePath{
			testTeamScope: testTeamRoot, "other": "other-root",
		}
		manifest.Locations.Skills.Entries = []harness.SkillEntry{
			{ID: testSameSkillID, Scope: testTeamScope},
			{ID: testSameSkillID, Scope: testTeamScope},
			{ID: testSameSkillID, Scope: "other"},
		}
		findings := manifest.Validate()
		require.Len(t, findings, 1)
		assert.Equal(t, "skill.duplicate_entry", findings[0].Code)
		assert.Equal(t, validateManifestPath, findings[0].Path)
	})
}
