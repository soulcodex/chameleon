package skill

import (
	"context"
	"path"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Move explicitly relocates one registered skill tree and its selected manifest identity.
func (s *Service) Move(ctx context.Context, request MoveRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	scope, id, err := parseSkillKey(request.Key)
	if err != nil {
		return change.Report{}, err
	}
	targetScope, err := harness.ParsePortableID(request.Scope)
	if err != nil {
		return change.Report{}, ErrMoveScope
	}
	sourcePath, err := moveSourcePath(request.Path)
	if err != nil {
		return change.Report{}, err
	}
	destination, err := moveDestination(request.Destination)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := skillConflicts(snapshot)
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	conflicts = append(conflicts, evidence.DeclarationFindings()...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	previous, ok := findManifestEntry(snapshot.Manifest, scope, id)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeEntryMissing, manifestName, messageEntryMissing, fixEntryMissing),
		}), nil
	}
	if _, exists := snapshot.Manifest.Locations.Skills.Scopes[targetScope]; !exists {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeScopeMissing, manifestName, messageScopeMissing, fixScopeMissing),
		}), nil
	}
	if sourcePath != nil && previous.Source.Kind != harness.SkillSourceLocal {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeMoveRemotePath, manifestName, messageMoveRemotePath, fixMoveRemotePath),
		}), nil
	}
	next := buildMovedEntry(previous, targetScope, sourcePath, destination)
	if sameEffectiveMove(previous, next) {
		return change.Report{DryRun: request.DryRun}, nil
	}
	oldTarget, newTarget, ok := moveTargets(snapshot.Manifest.Locations.Skills, previous, next)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeMoveSource, manifestName, messageMoveSource, fixMoveSource),
		}), nil
	}
	if collision := movePathCollision(snapshot.Manifest.Locations.Skills, previous, oldTarget, newTarget); collision != nil {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{*collision}), nil
	}
	lockEntry, found := evidence.LockEntry(skilldomain.EntryKey(previous))
	if !found {
		return s.moveMissingLockConflict(request.DryRun, evidence, previous)
	}
	moveTree := oldTarget != newTarget
	if !moveTree {
		return s.planMove(ctx, request, snapshot, previous, next, lockEntry, oldTarget, newTarget, InstallInspectResult{})
	}
	inspection, err := s.installStore.InspectInstall(ctx, InstallInspectRequest{
		Selection: request.Selection,
		Manifest:  snapshot.Manifest,
		Targets:   []harness.ResourcePath{oldTarget, newTarget},
	})
	if err != nil {
		return change.Report{}, err
	}
	sourceState := inspection.Targets[0]
	targetState := inspection.Targets[1]
	conflicts, err = moveTreeConflicts(
		snapshot, previous, oldTarget, newTarget, sourceState, targetState, inspection, lockEntry,
	)
	if err != nil {
		return change.Report{}, err
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	return s.planMove(ctx, request, snapshot, previous, next, lockEntry, oldTarget, newTarget, inspection)
}

func (s *Service) moveMissingLockConflict(dryRun bool, evidence skilldomain.EvidenceIndex, entry harness.SkillEntry) (change.Report, error) {
	findings := evidence.InspectEntry(entry).Findings
	if len(diagnostic.Errors(findings)) == 0 {
		findings = []diagnostic.Diagnostic{conflict(
			codeMoveSource, manifestName, messageMoveSource, fixMoveSource,
		)}
	}
	conflicts := diagnostic.Errors(findings)
	return conflictReport(dryRun, conflicts), nil
}

func moveSourcePath(raw string) (*harness.RelativePath, error) {
	if raw == "" {
		return nil, nil
	}
	pathValue, err := harness.ParseRelativePath(raw)
	if err != nil {
		return nil, ErrSkillPath
	}
	return &pathValue, nil
}

func moveDestination(raw string) (*harness.RelativePath, error) {
	if raw == "" {
		return nil, nil
	}
	destination, err := parseDestination(raw)
	if err != nil {
		return nil, err
	}
	return destination, nil
}

func buildMovedEntry(
	previous harness.SkillEntry,
	targetScope harness.PortableID,
	sourcePath *harness.RelativePath,
	destination *harness.RelativePath,
) harness.SkillEntry {
	next := previous
	next.Scope = targetScope
	if next.Source.Kind == harness.SkillSourceLocal && sourcePath != nil {
		next.Source.Path = *sourcePath
	}
	if destination != nil {
		next.Destination = destination
	}
	return next
}

func sameEffectiveMove(previous, next harness.SkillEntry) bool {
	if previous.Scope != next.Scope || previous.Source != next.Source {
		return false
	}
	return skilldomain.Destination(previous) == skilldomain.Destination(next)
}

func moveTargets(skills harness.SkillLocations, previous, next harness.SkillEntry) (harness.ResourcePath, harness.ResourcePath, bool) {
	switch previous.Source.Kind {
	case harness.SkillSourceLocal:
		oldTarget, oldOK := skills.LocalSourcePath(previous)
		newTarget, newOK := skills.LocalSourcePath(next)
		return oldTarget, newTarget, oldOK && newOK
	case harness.SkillSourceGit:
		oldTarget, oldOK := skills.DestinationPath(previous)
		newTarget, newOK := skills.DestinationPath(next)
		return oldTarget, newTarget, oldOK && newOK
	default:
		return "", "", false
	}
}

func movePathCollision(
	skills harness.SkillLocations,
	previous harness.SkillEntry,
	oldTarget harness.ResourcePath,
	newTarget harness.ResourcePath,
) *diagnostic.Diagnostic {
	moveTree := oldTarget != newTarget
	if moveTree && pathsCollide(string(oldTarget), string(newTarget)) {
		finding := conflict(codeMoveCollision, manifestName, messageMoveCollision, fixMoveCollision)
		return &finding
	}
	for _, entry := range skills.Entries {
		if entry.Scope == previous.Scope && entry.ID == previous.ID {
			continue
		}
		for _, other := range declarationPaths(skills, entry) {
			if pathsCollide(string(newTarget), other) ||
				moveTree && pathsCollide(string(oldTarget), other) {
				finding := conflict(codeMoveCollision, string(newTarget), messageMoveCollision, fixMoveCollision)
				return &finding
			}
		}
	}
	return nil
}

func declarationPaths(skills harness.SkillLocations, entry harness.SkillEntry) []string {
	result := make([]string, 0, movePathKindCount)
	if entry.Source.Kind == harness.SkillSourceLocal {
		if source, ok := skills.LocalSourcePath(entry); ok {
			result = append(result, string(source))
		}
	}
	if destination, ok := skills.DestinationPath(entry); ok {
		result = append(result, string(destination))
	}
	return result
}

func moveTreeConflicts(
	snapshot Snapshot,
	previous harness.SkillEntry,
	oldTarget harness.ResourcePath,
	newTarget harness.ResourcePath,
	sourceState TargetInspection,
	targetState TargetInspection,
	inspection InstallInspectResult,
	lockEntry skilldomain.LockEntry,
) ([]diagnostic.Diagnostic, error) {
	conflicts := make([]diagnostic.Diagnostic, 0)
	conflicts = append(conflicts, targetState.Findings...)
	if targetState.Tree.Exists && targetState.Tree.Directory {
		conflicts = append(conflicts, conflict(
			codeMoveTarget, string(newTarget), messageMoveTarget, fixMoveTarget,
		))
	}
	if previous.Source.Kind == harness.SkillSourceLocal {
		conflicts = append(conflicts, sourceState.Findings...)
		conflicts = append(conflicts, validateMoveTree(oldTarget, sourceState.Tree, true)...)
		return conflicts, nil
	}
	_, ownedConflicts, err := validateCurrentOwnedTarget(
		snapshot.Root, oldTarget, sourceState, inspection.Ownership, previous, lockEntry,
	)
	if err != nil {
		return nil, err
	}
	conflicts = append(conflicts, ownedConflicts...)
	conflicts = append(conflicts, validateMoveTree(oldTarget, sourceState.Tree, false)...)
	return conflicts, nil
}

func validateMoveTree(
	base harness.ResourcePath,
	tree change.TreeSnapshot,
	allowLinks bool,
) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	if !tree.Exists || !tree.Directory {
		return append(conflicts, conflict(
			codeMoveSource, string(base), messageMoveSource, fixMoveSource,
		))
	}
	directories := make(map[string]bool)
	for _, entry := range tree.Entries {
		if entry.Kind == change.TreeDirectory {
			directories[entry.Path] = true
		}
	}
	for _, entry := range tree.Entries {
		harnessPath := string(base) + "/" + entry.Path
		switch entry.Kind {
		case change.TreeDirectory, change.TreeRegular:
		case change.TreeSymlink:
			if !allowLinks || !linkStaysInsideTree(entry.Path, entry.LinkTarget, directories) {
				conflicts = append(conflicts, conflict(
					codeMoveLink, harnessPath, messageMoveLink, fixMoveLink,
				))
			}
		default:
			conflicts = append(conflicts, conflict(
				codeMoveSource, harnessPath, messageMoveSource, fixMoveSource,
			))
		}
	}
	return conflicts
}

func linkStaysInsideTree(entryPath, linkTarget string, directories map[string]bool) bool {
	if linkTarget == "" || path.IsAbs(linkTarget) {
		return false
	}
	resolved := path.Clean(path.Join(path.Dir(entryPath), linkTarget))
	if resolved == "." || resolved == ".." || strings.HasPrefix(resolved, "../") {
		return false
	}
	return !directories[resolved]
}
