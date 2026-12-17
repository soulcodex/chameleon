package skill_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/soulcodex/chameleon/internal/domain/harness"
	"github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	testProfileShared     = "shared"
	testProfileCustom     = "custom"
	testProfileWork       = "work"
	testProfileCombo      = "combo"
	testProfileSharedOnly = "shared-only"
	testProfileWorkOnly   = "work-only"
	testProfileSameID     = "same"
	testProfileDisabledID = "disabled-copy"
	testProfileSourceA    = "bundle-a"
	testProfileSourceB    = "bundle-b"
	testProfileCollision  = "skill.profile_collision"
)

func profileFixture() harness.SkillLocations {
	defaultProfile := harness.PortableID(testProfileSharedOnly)
	return harness.SkillLocations{
		DefaultProfile: &defaultProfile,
		Scopes: map[harness.PortableID]harness.RelativePath{
			testProfileShared: "shared-root",
			testProfileCustom: "custom-root",
			testProfileWork:   "work-root",
		},
		Profiles: map[harness.PortableID][]harness.PortableID{
			testProfileSharedOnly: {testProfileShared},
			testProfileWorkOnly:   {testProfileWork},
			testProfileCombo:      {testProfileShared, testProfileCustom},
		},
		Entries: []harness.SkillEntry{
			{
				ID:      testProfileSameID,
				Scope:   testProfileShared,
				Enabled: true,
				Source:  harness.SkillSource{Kind: harness.SkillSourceLocal, Path: testProfileSourceA},
			},
			{
				ID:      testProfileSameID,
				Scope:   testProfileCustom,
				Enabled: true,
				Source:  harness.SkillSource{Kind: harness.SkillSourceLocal, Path: testProfileSourceB},
			},
			{
				ID:      testProfileWork,
				Scope:   testProfileWork,
				Enabled: true,
				Source:  harness.SkillSource{Kind: harness.SkillSourceLocal, Path: testProfileSourceB},
			},
			{
				ID:      testProfileDisabledID,
				Scope:   testProfileShared,
				Enabled: false,
				Source:  harness.SkillSource{Kind: harness.SkillSourceLocal, Path: testProfileSourceA},
			},
		},
	}
}

func TestSelectProfileIsolatesScopesAndOmitsDisabledEntries(t *testing.T) {
	skills := profileFixture()
	selected, findings := skill.SelectProfile(skills, nil)
	require.Empty(t, findings)
	assert.Equal(t, harness.PortableID(testProfileSharedOnly), selected.Profile)
	require.Len(t, selected.Entries, 1)
	assert.Equal(t, harness.PortableID(testProfileSameID), selected.Entries[0].ID)
	assert.Equal(t, harness.PortableID(testProfileShared), selected.Entries[0].Scope)

	work := harness.PortableID(testProfileWorkOnly)
	selected, findings = skill.SelectProfile(skills, &work)
	require.Empty(t, findings)
	require.Len(t, selected.Entries, 1)
	assert.Equal(t, harness.PortableID(testProfileWork), selected.Entries[0].ID)
	assert.Equal(t, harness.PortableID(testProfileWork), selected.Entries[0].Scope)

	combo := harness.PortableID(testProfileCombo)
	selected, findings = skill.SelectProfile(skills, &combo)
	require.NotEmpty(t, findings)
	assert.Equal(t, testProfileCollision, findings[0].Code)
	assert.Contains(t, findings[0].Message, string(combo))
	assert.Contains(t, findings[0].Message, testProfileSameID)
	assert.Len(t, selected.Entries, 2, "collision must fail instead of silently choosing the last scope")
}

func TestSelectProfileIgnoresDisabledCollisionAndRejectsMissingSelection(t *testing.T) {
	skills := profileFixture()
	skills.Entries[1].Enabled = false
	combo := harness.PortableID(testProfileCombo)
	selected, findings := skill.SelectProfile(skills, &combo)
	require.Empty(t, findings)
	require.Len(t, selected.Entries, 1)
	assert.Equal(t, harness.PortableID(testProfileShared), selected.Entries[0].Scope)

	missing := harness.PortableID("missing")
	_, findings = skill.SelectProfile(skills, &missing)
	require.Len(t, findings, 1)
	assert.Equal(t, "skill.profile_missing", findings[0].Code)

	skills = profileFixture()
	skills.DefaultProfile = nil
	_, findings = skill.SelectProfile(skills, nil)
	require.Len(t, findings, 1)
	assert.Equal(t, "skill.profile_selection", findings[0].Code)
}

func TestDefaultProfileFindingsReportSelectedCollision(t *testing.T) {
	skills := profileFixture()
	require.Empty(t, skill.DefaultProfileFindings(skills))
	combo := harness.PortableID(testProfileCombo)
	skills.DefaultProfile = &combo
	findings := skill.DefaultProfileFindings(skills)
	require.Len(t, findings, 1)
	assert.Equal(t, testProfileCollision, findings[0].Code)
}

func TestSummariesAreSortedAndSafe(t *testing.T) {
	skills := profileFixture()
	scopes := skill.ScopeSummaries(skills)
	require.Len(t, scopes, 3)
	assert.Equal(t, harness.PortableID(testProfileCustom), scopes[0].ID)
	assert.Equal(t, harness.PortableID(testProfileShared), scopes[1].ID)
	assert.Equal(t, harness.PortableID(testProfileWork), scopes[2].ID)
	assert.Equal(t, harness.RelativePath("custom-root"), scopes[0].Path)

	profiles := skill.ProfileSummaries(skills)
	require.Len(t, profiles, 3)
	assert.Equal(t, harness.PortableID(testProfileCombo), profiles[0].ID)
	assert.Equal(t, []harness.PortableID{testProfileCustom, testProfileShared}, profiles[0].Scopes)
	assert.Equal(t, harness.PortableID(testProfileSharedOnly), profiles[1].ID)
	assert.Equal(t, harness.PortableID(testProfileWorkOnly), profiles[2].ID)
}
