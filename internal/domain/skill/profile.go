package skill

import (
	"fmt"
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeProfileCollision = "skill.profile_collision"
	codeProfileMissing   = "skill.profile_missing"
	codeProfileSelection = "skill.profile_selection"
	messageProfileColl   = "Selected skill profile %s exports duplicate enabled skill id %s."
	messageProfileMiss   = "Selected skill profile %s is not declared."
	messageProfileSelect = "No skill profile was requested and no default profile is declared."
	fixProfileCollision  = "Keep one exported skill id per selected profile by disabling or moving conflicting declarations."
	fixProfileMissing    = "Declare the selected profile under locations.skills.profiles."
	fixProfileSelection  = "Set locations.skills.default_profile or select a declared profile explicitly."
)

// ProfileSelection is the pure selected profile view of enabled declared skills.
type ProfileSelection struct {
	Profile harness.PortableID
	Entries []harness.SkillEntry
}

// IsUnconfigured reports whether no skill entries, scopes, profiles or default profile are declared.
func IsUnconfigured(skills harness.SkillLocations) bool {
	return len(skills.Entries) == 0 && len(skills.Scopes) == 0 &&
		len(skills.Profiles) == 0 && skills.DefaultProfile == nil
}

// SelectProfile resolves one explicit or default profile with deterministic collision findings.
func SelectProfile(skills harness.SkillLocations, requested *harness.PortableID) (ProfileSelection, []diagnostic.Diagnostic) {
	profileID := skills.DefaultProfile
	if requested != nil {
		profileID = requested
	}
	if profileID == nil {
		return ProfileSelection{}, []diagnostic.Diagnostic{diagnostic.NewError(
			codeProfileSelection, harness.ManifestFileName, diagnostic.Position{}, messageProfileSelect, fixProfileSelection,
		)}
	}
	profileScopes, ok := skills.Profiles[*profileID]
	if !ok {
		return ProfileSelection{}, []diagnostic.Diagnostic{diagnostic.NewError(
			codeProfileMissing, harness.ManifestFileName, diagnostic.Position{},
			fmt.Sprintf(messageProfileMiss, *profileID), fixProfileMissing,
		)}
	}
	scopeSet := make(map[harness.PortableID]bool, len(profileScopes))
	for _, scope := range profileScopes {
		scopeSet[scope] = true
	}
	selected := make([]harness.SkillEntry, 0)
	for _, entry := range skills.Entries {
		if entry.Enabled && scopeSet[entry.Scope] {
			selected = append(selected, entry)
		}
	}
	sort.Slice(selected, func(i, j int) bool {
		if selected[i].ID != selected[j].ID {
			return selected[i].ID < selected[j].ID
		}
		return selected[i].Scope < selected[j].Scope
	})
	findings := make([]diagnostic.Diagnostic, 0)
	seen := make(map[harness.PortableID]bool, len(selected))
	for _, entry := range selected {
		if seen[entry.ID] {
			findings = append(findings, diagnostic.NewError(
				codeProfileCollision, harness.ManifestFileName, diagnostic.Position{},
				fmt.Sprintf(messageProfileColl, *profileID, entry.ID), fixProfileCollision,
			))
			continue
		}
		seen[entry.ID] = true
	}
	return ProfileSelection{Profile: *profileID, Entries: selected}, findings
}

// DefaultProfileFindings reports selected default profile composition collisions.
func DefaultProfileFindings(skills harness.SkillLocations) []diagnostic.Diagnostic {
	if skills.DefaultProfile == nil {
		return nil
	}
	_, findings := SelectProfile(skills, nil)
	return findings
}

// ScopeSummary is the safe list view of one declared scope.
type ScopeSummary struct {
	ID   harness.PortableID
	Path harness.RelativePath
}

// ProfileSummary is the safe list view of one declared composition profile.
type ProfileSummary struct {
	ID     harness.PortableID
	Scopes []harness.PortableID
}

// ScopeSummaries returns scope summaries sorted by id.
func ScopeSummaries(skills harness.SkillLocations) []ScopeSummary {
	ids := sortedPortableIDs(skills.Scopes)
	summaries := make([]ScopeSummary, 0, len(ids))
	for _, id := range ids {
		summaries = append(summaries, ScopeSummary{ID: id, Path: skills.Scopes[id]})
	}
	return summaries
}

// ProfileSummaries returns profile summaries sorted by id with sorted scopes.
func ProfileSummaries(skills harness.SkillLocations) []ProfileSummary {
	ids := make([]harness.PortableID, 0, len(skills.Profiles))
	for id := range skills.Profiles {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	summaries := make([]ProfileSummary, 0, len(ids))
	for _, id := range ids {
		scopes := append([]harness.PortableID(nil), skills.Profiles[id]...)
		sort.Slice(scopes, func(i, j int) bool { return scopes[i] < scopes[j] })
		if scopes == nil {
			scopes = make([]harness.PortableID, 0)
		}
		summaries = append(summaries, ProfileSummary{ID: id, Scopes: scopes})
	}
	return summaries
}

func sortedPortableIDs(scopes map[harness.PortableID]harness.RelativePath) []harness.PortableID {
	ids := make([]harness.PortableID, 0, len(scopes))
	for id := range scopes {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}
