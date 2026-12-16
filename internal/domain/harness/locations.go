package harness

// ScopeRootPath resolves a declared scope relative to the skills folder once.
func (s SkillLocations) ScopeRootPath(scope PortableID) (ResourcePath, bool) {
	rel, ok := s.Scopes[scope]
	if !ok {
		return "", false
	}
	return ResolveResource(s.Folder, rel), true
}

// LocalSourcePath resolves a local skill source from its selected scope root.
func (s SkillLocations) LocalSourcePath(entry SkillEntry) (ResourcePath, bool) {
	if entry.Source.Kind != SkillSourceLocal {
		return "", false
	}
	scopeRoot, ok := s.ScopeRootPath(entry.Scope)
	if !ok {
		return "", false
	}
	return JoinResource(scopeRoot, entry.Source.Path), true
}

// DestinationPath resolves a skill destination from its selected scope root.
func (s SkillLocations) DestinationPath(entry SkillEntry) (ResourcePath, bool) {
	scopeRoot, ok := s.ScopeRootPath(entry.Scope)
	if !ok {
		return "", false
	}
	destination := RelativePath(entry.ID)
	if entry.Destination != nil {
		destination = *entry.Destination
	}
	return JoinResource(scopeRoot, destination), true
}
