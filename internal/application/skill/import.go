package skill

import (
	"context"
	"fmt"
	"path/filepath"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Import copies one explicitly opened external directory into a declared local scope.
func (s *Service) Import(ctx context.Context, request ImportRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	if request.Path == "" {
		return change.Report{}, ErrImportPath
	}
	scope, err := harness.ParsePortableID(request.Scope)
	if err != nil {
		return change.Report{}, ErrScopeID
	}
	id, err := parseOptionalID(request.ID)
	if err != nil {
		return change.Report{}, err
	}
	if request.ID == "" {
		inferred, inferredErr := harness.ParsePortableID(filepath.Base(filepath.Clean(request.Path)))
		if inferredErr != nil {
			return conflictReport(request.DryRun, []diagnostic.Diagnostic{
				conflict(codeImportIDInvalid, manifestName, messageImportIDInvalid, fixImportID),
			}), nil
		}
		id = inferred
	}
	destination, err := parseDestination(request.Destination)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	conflicts := skillConflicts(snapshot)
	conflicts = append(conflicts, evidence.DeclarationFindings()...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	entry := harness.SkillEntry{
		ID:          id,
		Scope:       scope,
		Enabled:     true,
		Destination: destination,
		Source:      harness.SkillSource{Kind: harness.SkillSourceLocal, Path: harness.RelativePath(id)},
	}
	conflicts = importDeclarationConflicts(snapshot.Manifest, entry, scope)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	skills := snapshot.Manifest.Locations.Skills
	copyTarget, ok := skills.LocalSourcePath(entry)
	if !ok {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeInstallScopeMissing, manifestName, messageImportScope, fixImportScope),
		}), nil
	}
	conflicts = importPathCollisions(skills, entry, copyTarget)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	inspection, err := s.installStore.InspectInstall(ctx, InstallInspectRequest{
		Selection: request.Selection,
		Manifest:  snapshot.Manifest,
		Targets:   []harness.ResourcePath{copyTarget},
	})
	if err != nil {
		return change.Report{}, err
	}
	targetState := inspection.Targets[0]
	conflicts = append(conflicts, targetState.Findings...)
	if targetState.Tree.Exists && targetState.Tree.Directory {
		conflicts = append(conflicts, conflict(codeImportTarget, string(copyTarget), messageImportTarget, fixImportTarget))
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	sourceInspection, err := s.installStore.InspectImport(ctx, ImportInspectRequest{
		Path:        request.Path,
		HarnessBase: string(copyTarget),
		Policy:      snapshot.Manifest.Markdown,
		MaxBytes:    maxSelectedPayloadBytes,
		MaxFiles:    maxSelectedPayloadFiles,
		MaxDepth:    maxImportPathSegments,
	})
	if err != nil {
		return change.Report{}, err
	}
	if sourceInspection.LimitExceeded {
		conflicts = append(conflicts, conflict(
			codeInstallPayloadLimit, manifestName,
			fmt.Sprintf(messageImportLimit, maxSelectedPayloadBytes, maxSelectedPayloadFiles, maxImportPathSegments),
			fixImportLimit,
		))
	}
	conflicts = append(conflicts, diagnostic.Errors(sourceInspection.Findings)...)
	if !sourceInspection.DigestAvailable || sourceInspection.Digest == "" {
		conflicts = append(conflicts, conflict(
			codeInstallPayloadDigest, manifestName, messagePayloadDigest, fixPayloadDigest,
		))
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	edit, err := s.editor.AddEntry(snapshot.ManifestSnapshot.Data, entry)
	if err != nil {
		return change.Report{}, err
	}
	if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
		return conflictReport(request.DryRun, editConflicts), nil
	}
	if !edit.Changed {
		return change.Report{}, errManifestUnchanged
	}
	baseLock := skilldomain.Lock{SchemaVersion: skilldomain.LockSchemaVersion, Entries: []skilldomain.LockEntry{}}
	if snapshot.Lock.Present {
		baseLock = snapshot.Lock.Lock
	}
	scan := skilldomain.EntryScan{
		Entry:           entry,
		HarnessBase:     string(copyTarget),
		PayloadSHA256:   sourceInspection.Digest,
		DigestAvailable: sourceInspection.DigestAvailable,
	}
	resolvedLock, lockConflicts := skilldomain.ExtendLocalLock(baseLock, entry, scan)
	if len(lockConflicts) > 0 {
		return conflictReport(request.DryRun, lockConflicts), nil
	}
	lockBytes, err := s.codec.Encode(resolvedLock)
	if err != nil {
		return change.Report{}, err
	}
	missingDirs := make(map[string]bool)
	for _, directory := range targetState.MissingDirectories {
		missingDirs[directory] = true
	}
	for _, file := range sourceInspection.Files {
		for _, parent := range parentSegments(file.Path) {
			missingDirs[string(copyTarget)+"/"+parent] = true
		}
	}
	actions := make([]change.Action, 0)
	for _, directory := range sortedMissingDirectories(missingDirs) {
		actions = append(actions, change.DirectoryAction(directory))
	}
	actions = append(actions, importPayloadActions(copyTarget, sourceInspection.Files)...)
	actions = append(actions, change.ReplaceAction(manifestName, edit.Data, snapshot.ManifestSnapshot))
	actions = append(actions, lockAction(snapshot.LockSnapshot, lockBytes))
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: actions})
}

func importDeclarationConflicts(manifest harness.Manifest, entry harness.SkillEntry, scope harness.PortableID) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	if _, exists := manifest.Locations.Skills.Scopes[scope]; !exists {
		conflicts = append(conflicts, conflict(
			codeInstallScopeMissing, manifestName, messageImportScope, fixImportScope,
		))
	}
	if _, exists := findManifestEntry(manifest, scope, entry.ID); exists {
		conflicts = append(conflicts, conflict(
			codeDuplicateEntry, manifestName, messageDuplicateEntry, fixDuplicateEntry,
		))
	}
	return conflicts
}

func importPathCollisions(skills harness.SkillLocations, entry harness.SkillEntry, copyTarget harness.ResourcePath) []diagnostic.Diagnostic {
	conflicts := make([]diagnostic.Diagnostic, 0)
	destination, destinationOK := skills.DestinationPath(entry)
	for _, existing := range skills.Entries {
		if existing.Scope == entry.Scope && existing.ID == entry.ID {
			continue
		}
		existingPaths := make([]string, 0)
		if existingDestination, ok := skills.DestinationPath(existing); ok {
			existingPaths = append(existingPaths, string(existingDestination))
		}
		if existing.Source.Kind == harness.SkillSourceLocal {
			if existingSource, ok := skills.LocalSourcePath(existing); ok {
				existingPaths = append(existingPaths, string(existingSource))
			}
		}
		collides := false
		for _, existingPath := range existingPaths {
			if pathsCollide(string(copyTarget), existingPath) ||
				destinationOK && pathsCollide(string(destination), existingPath) {
				collides = true
				break
			}
		}
		if collides {
			conflicts = append(conflicts, conflict(
				codeInstallDestination, manifestName, messageDestinationConflict, fixDestination,
			))
		}
	}
	return conflicts
}

func importPayloadActions(target harness.ResourcePath, files []skilldomain.PayloadFile) []change.Action {
	actions := make([]change.Action, 0, len(files))
	for _, file := range files {
		action := change.CreateAction(string(target)+"/"+file.Path, file.Content)
		action.Mode = change.FileModeRegular
		if file.Executable {
			action.Mode = change.FileModeExecutable
		}
		actions = append(actions, action)
	}
	sort.SliceStable(actions, func(i, j int) bool { return actions[i].Path < actions[j].Path })
	return actions
}
