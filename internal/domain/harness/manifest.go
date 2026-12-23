package harness

import (
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

// RouterMode selects file or inline lazy routing.
type RouterMode string

// Supported router modes.
const (
	RouterFile   RouterMode = "file"
	RouterInline RouterMode = "inline"
)

// APIVersion is the canonical manifest API discriminator.
const APIVersion = "chameleon.soulcodex.link/v1alpha"

// DefaultMarkdownMaxLines is the omitted-markdown policy ceiling.
const DefaultMarkdownMaxLines = 300

const (
	codeFolderCollision = "location.folder_collision"
	codeScopeCollision  = "location.scope_collision"
	codeInvalidEntry    = "location.invalid_entry"
	codeDuplicateEntry  = "location.duplicate_entry"
	codeSkillRef        = "skill.scope_reference"
	codeSkillDuplicate  = "skill.duplicate_entry"
	codeAdapterDup      = "adapter.duplicate_id"
)

// Manifest is the typed manifest policy and configured location model.
type Manifest struct {
	Markdown    MarkdownPolicy
	Router      RouterMode
	Integration IntegrationPolicy
	Locations   Locations
	MCP         MCPRegistry
}

// Locations holds each category's colocated folder and relative options.
type Locations struct {
	Rules    CategoryLocation
	Agents   CategoryLocation
	Skills   SkillLocations
	Adapters AdapterLocation
	State    Folder
}

// CategoryLocation is a folder plus declared concept-relative Markdown paths.
type CategoryLocation struct {
	Folder  Folder
	Entries []RelativePath
}

// AdapterLocation is the adapters folder plus selected settings entries.
type AdapterLocation struct {
	Folder  Folder
	Entries []AdapterEntry
}

// AdapterEntry pairs an adapter ID with a folder-relative settings path.
type AdapterEntry struct {
	ID   PortableID
	Path RelativePath
}

// SkillLocations owns the skills folder, scopes, profiles and declarations.
type SkillLocations struct {
	Folder         Folder
	DefaultProfile *PortableID
	Scopes         map[PortableID]RelativePath
	Profiles       map[PortableID][]PortableID
	Entries        []SkillEntry
}

// SkillEntry is one declared local or remote skill under a scope.
type SkillEntry struct {
	ID          PortableID
	Scope       PortableID
	Enabled     bool
	Destination *RelativePath
	Source      SkillSource
}

// SkillSourceKind distinguishes local trees from remote Git skill sources.
type SkillSourceKind string

// Supported skill source kinds.
const (
	SkillSourceLocal SkillSourceKind = "local"
	SkillSourceGit   SkillSourceKind = "git"
)

// SkillSource is a disjoint local or Git skill declaration.
type SkillSource struct {
	Kind       SkillSourceKind
	Path       RelativePath
	Repository string
	SkillPath  RepositoryPath
	Ref        string
	TokenEnv   string
}

// DefaultManifest returns the named defaults used for omitted manifest fields.
func DefaultManifest() Manifest {
	return Manifest{
		Markdown:    MarkdownPolicy{Overrides: map[RelativePath]int{}},
		Router:      RouterFile,
		Integration: IntegrationPolicy{Mode: IntegrationSymlink},
		Locations: Locations{
			Rules:    CategoryLocation{Folder: DefaultRulesFolder},
			Agents:   CategoryLocation{Folder: DefaultAgentsFolder},
			Skills:   SkillLocations{Folder: DefaultSkillsFolder, Scopes: map[PortableID]RelativePath{}, Profiles: map[PortableID][]PortableID{}},
			Adapters: AdapterLocation{Folder: DefaultAdaptersFolder},
			State:    DefaultStateFolder,
		},
		MCP: DefaultMCPRegistry(),
	}
}

// Validate applies cross-location semantics not owned by the schema.
func (m Manifest) Validate() []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	findings = append(findings, validateFolders(m)...)
	findings = append(findings, validateIntegration(m.Integration)...)
	findings = append(findings, validateConceptEntries("rules", m.Locations.Rules.Entries)...)
	findings = append(findings, validateConceptEntries("agents", m.Locations.Agents.Entries)...)
	findings = append(findings, validateAdapters(m.Locations.Adapters.Entries)...)
	findings = append(findings, validateSkills(m.Locations.Skills)...)
	return findings
}

func validateFolders(m Manifest) []diagnostic.Diagnostic {
	categories := []Folder{
		m.Locations.Rules.Folder,
		m.Locations.Agents.Folder,
		m.Locations.Skills.Folder,
		m.Locations.Adapters.Folder,
		m.Locations.State,
	}
	seen := make(map[Folder]bool, len(categories))
	findings := make([]diagnostic.Diagnostic, 0)
	for _, folder := range categories {
		if seen[folder] {
			findings = append(findings, diagnostic.NewError(
				codeFolderCollision, ManifestFileName, diagnostic.Position{},
				"Configured location folders must be distinct and non-overlapping.",
				"Assign each location category a distinct child folder.",
			))
			continue
		}
		seen[folder] = true
	}
	return findings
}

func validateConceptEntries(label string, entries []RelativePath) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	seen := make(map[RelativePath]bool, len(entries))
	for _, entry := range entries {
		if !ValidateConceptEntry(entry) {
			findings = append(findings, diagnostic.NewError(
				codeInvalidEntry, ManifestFileName, diagnostic.Position{},
				"Declared "+label+" entry must be a relative Markdown concept path other than index.md or log.md.",
				"Use a contained .md path whose basename is not a reserved OKF control filename.",
			))
		}
		if seen[entry] {
			findings = append(findings, diagnostic.NewError(
				codeDuplicateEntry, ManifestFileName, diagnostic.Position{},
				"Declared location entries contain a duplicate path.",
				"Keep one entry for each relative resource path.",
			))
		}
		seen[entry] = true
	}
	return findings
}

func validateAdapters(entries []AdapterEntry) []diagnostic.Diagnostic {
	seen := make(map[PortableID]bool, len(entries))
	findings := make([]diagnostic.Diagnostic, 0)
	for _, entry := range entries {
		if seen[entry.ID] {
			findings = append(findings, diagnostic.NewError(
				codeAdapterDup, ManifestFileName, diagnostic.Position{},
				"Adapter declarations contain a duplicate id.",
				"Keep one adapter entry for each portable id.",
			))
		}
		seen[entry.ID] = true
	}
	return findings
}

func validateSkills(skills SkillLocations) []diagnostic.Diagnostic {
	findings := make([]diagnostic.Diagnostic, 0)
	findings = append(findings, validateScopePaths(skills.Scopes)...)
	if skills.DefaultProfile != nil {
		if _, ok := skills.Profiles[*skills.DefaultProfile]; !ok {
			findings = append(findings, diagnostic.NewError(
				codeSkillRef, ManifestFileName, diagnostic.Position{},
				"Default profile must name a declared skill profile.",
				"Add the profile under locations.skills.profiles or update default_profile.",
			))
		}
	}
	profileNames := sortedPortableIDs(skills.Profiles)
	for _, name := range profileNames {
		for _, scope := range skills.Profiles[name] {
			if _, ok := skills.Scopes[scope]; !ok {
				findings = append(findings, diagnostic.NewError(
					codeSkillRef, ManifestFileName, diagnostic.Position{},
					"A skill profile references an undeclared scope.",
					"Declare every profile scope under locations.skills.scopes or remove it from the profile.",
				))
			}
		}
	}
	seen := make(map[string]bool, len(skills.Entries))
	for _, entry := range skills.Entries {
		if _, ok := skills.Scopes[entry.Scope]; !ok {
			findings = append(findings, diagnostic.NewError(
				codeSkillRef, ManifestFileName, diagnostic.Position{},
				"A skill declaration references an undeclared scope.",
				"Declare the scope under locations.skills.scopes or select an existing scope.",
			))
		}
		key := string(entry.Scope) + "/" + string(entry.ID)
		if seen[key] {
			findings = append(findings, diagnostic.NewError(
				codeSkillDuplicate, ManifestFileName, diagnostic.Position{},
				"Skill declarations contain a duplicate scope and id pair.",
				"Keep one declaration for each scope and id pair.",
			))
		}
		seen[key] = true
	}
	return findings
}

func validateScopePaths(scopes map[PortableID]RelativePath) []diagnostic.Diagnostic {
	names := sortedScopeNames(scopes)
	findings := make([]diagnostic.Diagnostic, 0)
	for i := 0; i < len(names); i++ {
		first := string(scopes[names[i]])
		for j := i + 1; j < len(names); j++ {
			second := string(scopes[names[j]])
			if pathsOverlap(first, second) {
				findings = append(findings, diagnostic.NewError(
					codeScopeCollision, ManifestFileName, diagnostic.Position{},
					"Skill scope roots must be distinct and non-overlapping.",
					"Give each declared skill scope a separate relative root path.",
				))
			}
		}
	}
	return findings
}

func pathsOverlap(first, second string) bool {
	if first == second {
		return true
	}
	return strings.HasPrefix(first, second+"/") || strings.HasPrefix(second, first+"/")
}

func sortedPortableIDs(items map[PortableID][]PortableID) []PortableID {
	names := make([]PortableID, 0, len(items))
	for name := range items {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	return names
}

func sortedScopeNames(scopes map[PortableID]RelativePath) []PortableID {
	names := make([]PortableID, 0, len(scopes))
	for name := range scopes {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	return names
}
