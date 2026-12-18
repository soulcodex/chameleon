package skill

import (
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type parsedInstall struct {
	scope       harness.PortableID
	repository  skilldomain.Repository
	id          harness.PortableID
	destination *harness.RelativePath
	skills      []string
	tokenEnv    string
}

func parseInstallRequest(request InstallRequest) (parsedInstall, error) {
	if request.All && len(request.Skills) > 0 {
		return parsedInstall{}, ErrInstallSelection
	}
	if (request.ID != "" || request.Destination != "") && (request.All || len(request.Skills) > 1) {
		return parsedInstall{}, ErrInstallSingle
	}
	scope, err := harness.ParsePortableID(request.Scope)
	if err != nil {
		return parsedInstall{}, ErrScopeID
	}
	repository, err := skilldomain.ParseRepository(request.Source)
	if err != nil {
		return parsedInstall{}, err
	}
	id, err := parseOptionalID(request.ID)
	if err != nil {
		return parsedInstall{}, err
	}
	destination, err := parseDestination(request.Destination)
	if err != nil {
		return parsedInstall{}, err
	}
	if request.Ref != "" && !skilldomain.ValidRefSelector(request.Ref) {
		return parsedInstall{}, skilldomain.ErrInvalidRefSelector
	}
	if request.TokenEnv != "" && !harness.ValidEnvironmentName(request.TokenEnv) {
		return parsedInstall{}, ErrTokenEnv
	}
	skills := make([]string, 0, len(request.Skills))
	seen := make(map[string]bool, len(request.Skills))
	for _, raw := range request.Skills {
		path, pathErr := harness.ParseRepositoryPath(raw)
		if pathErr != nil {
			return parsedInstall{}, ErrRepositoryPath
		}
		value := string(path)
		if seen[value] {
			return parsedInstall{}, ErrDuplicateSkillSelection
		}
		seen[value] = true
		skills = append(skills, value)
	}
	return parsedInstall{
		scope:       scope,
		repository:  repository,
		id:          id,
		destination: destination,
		skills:      skills,
		tokenEnv:    request.TokenEnv,
	}, nil
}

func parseOptionalID(raw string) (harness.PortableID, error) {
	if raw == "" {
		return "", nil
	}
	id, err := harness.ParsePortableID(raw)
	if err != nil {
		return "", ErrSkillID
	}
	return id, nil
}

func buildInstallEntries(manifest harness.Manifest, parsed parsedInstall, selectedDirs []string, resolvedRef string, payloads []selectedPayload) ([]plannedEntry, []diagnostic.Diagnostic) {
	skills := manifest.Locations.Skills
	existingKeys := make(map[skilldomain.Key]bool, len(skills.Entries))
	existingTargets := make([]string, 0, len(skills.Entries))
	for _, existing := range skills.Entries {
		existingKeys[skilldomain.EntryKey(existing)] = true
		target, ok := skills.DestinationPath(existing)
		if ok {
			existingTargets = append(existingTargets, string(target))
		}
	}
	selectedKeys := make(map[skilldomain.Key]bool, len(selectedDirs))
	selectedTargets := make([]string, 0, len(selectedDirs))
	planned := make([]plannedEntry, 0, len(selectedDirs))
	conflicts := make([]diagnostic.Diagnostic, 0)
	for index, directory := range selectedDirs {
		id, idConflict := installID(parsed, directory)
		if idConflict != nil {
			conflicts = append(conflicts, *idConflict)
			continue
		}
		key := skilldomain.Key{Scope: parsed.scope, ID: id}
		if existingKeys[key] {
			conflicts = append(conflicts, conflict(
				codeDuplicateEntry, manifestName, messageDuplicateEntry, fixDuplicateEntry,
			))
			continue
		}
		if selectedKeys[key] {
			conflicts = append(conflicts, conflict(
				codeInstallIDCollision, manifestName, messageInstallIDCollision, fixInstallID,
			))
			continue
		}
		entry := harness.SkillEntry{
			ID:          id,
			Scope:       parsed.scope,
			Enabled:     true,
			Destination: parsed.destination,
			Source: harness.SkillSource{
				Kind:       harness.SkillSourceGit,
				Repository: parsed.repository.Canonical,
				SkillPath:  harness.RepositoryPath(directory),
				Ref:        resolvedRef,
				TokenEnv:   parsed.tokenEnv,
			},
		}
		target, ok := skills.DestinationPath(entry)
		if !ok {
			conflicts = append(conflicts, conflict(
				codeInstallScopeMissing, manifestName, messageInstallScopeMissing, fixInstallScopeMissing,
			))
			continue
		}
		targetText := string(target)
		collides := false
		for _, existingTarget := range existingTargets {
			if pathsCollide(targetText, existingTarget) {
				collides = true
				break
			}
		}
		for _, selectedTarget := range selectedTargets {
			if pathsCollide(targetText, selectedTarget) {
				collides = true
				break
			}
		}
		if collides {
			conflicts = append(conflicts, conflict(
				codeInstallDestination, manifestName, messageDestinationConflict, fixDestination,
			))
			continue
		}
		selectedKeys[key] = true
		selectedTargets = append(selectedTargets, targetText)
		payloads[index].Base = targetText
		planned = append(planned, plannedEntry{entry: entry, target: target})
	}
	return planned, conflicts
}

func installID(parsed parsedInstall, directory string) (harness.PortableID, *diagnostic.Diagnostic) {
	if parsed.id != "" {
		return parsed.id, nil
	}
	inferred := parsed.repository.Name
	if directory != "." {
		inferred = pathBase(directory)
	}
	id, err := harness.ParsePortableID(inferred)
	if err != nil {
		finding := conflict(codeInstallIDInvalid, manifestName, messageInstallIDInvalid, fixInstallID)
		return "", &finding
	}
	return id, nil
}

func pathsCollide(left, right string) bool {
	leftLower := strings.ToLower(left)
	rightLower := strings.ToLower(right)
	if leftLower == rightLower {
		return true
	}
	return strings.HasPrefix(leftLower, rightLower+"/") || strings.HasPrefix(rightLower, leftLower+"/")
}
