package skill

import (
	"context"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Install resolves selected GitHub skill trees, validates complete payloads and plans canonical writes.
func (s *Service) Install(ctx context.Context, request InstallRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	acquisition := s.acquisition.NewSession()
	parsed, err := parseInstallRequest(request)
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
	if _, exists := snapshot.Manifest.Locations.Skills.Scopes[parsed.scope]; !exists {
		return conflictReport(request.DryRun, []diagnostic.Diagnostic{
			conflict(codeInstallScopeMissing, manifestName, messageInstallScopeMissing, fixInstallScopeMissing),
		}), nil
	}
	resolved, err := acquisition.Resolve(ctx, ResolveRequest{
		Repository:   parsed.repository,
		RequestedRef: request.Ref,
		TokenEnv:     parsed.tokenEnv,
	})
	if err != nil {
		return change.Report{}, err
	}
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	if err := validateResolvedSnapshot(resolved); err != nil {
		return change.Report{}, err
	}
	candidates := discoveredSkillDirectories(resolved.Entries)
	requestedSkills := parsed.skills
	if !request.All && len(parsed.skills) == 0 && len(candidates) > 1 && request.Choose != nil {
		chosen, chooseErr := request.Choose(append([]string(nil), candidates...))
		if chooseErr != nil {
			return change.Report{}, chooseErr
		}
		requestedSkills = chosen
	}
	selectedDirs, selectionConflicts := selectPayloadDirectories(candidates, requestedSkills, request.All)
	if len(selectionConflicts) > 0 {
		return conflictReport(request.DryRun, selectionConflicts), nil
	}
	repositoryDirs := make([]harness.RepositoryPath, 0, len(selectedDirs))
	for _, directory := range selectedDirs {
		repositoryDirs = append(repositoryDirs, harness.RepositoryPath(directory))
	}
	budget := &selectedPayloadBudget{}
	payloads, payloadConflicts := buildSelectedPayloads(resolved.Entries, repositoryDirs, budget)
	if len(payloadConflicts) > 0 {
		return conflictReport(request.DryRun, payloadConflicts), nil
	}
	planned, entryConflicts := buildInstallEntries(
		snapshot.Manifest, parsed, selectedDirs, resolved.ResolvedRef, payloads,
	)
	if len(entryConflicts) > 0 {
		return conflictReport(request.DryRun, entryConflicts), nil
	}
	scratch, err := s.installStore.CreateScratch(ctx, snapshot.Root)
	if err != nil {
		return change.Report{}, err
	}
	defer func() { _ = scratch.Cleanup() }()
	validated, validationConflicts, err := fetchAndInspectPayloads(
		ctx, acquisition, scratch, parsed.repository, resolved, payloads, snapshot.Manifest.Markdown,
	)
	if err != nil {
		return change.Report{}, err
	}
	if len(validationConflicts) > 0 {
		return conflictReport(request.DryRun, validationConflicts), nil
	}
	manifestData, manifestConflicts, err := s.installManifestEdit(snapshot, planned)
	if err != nil {
		return change.Report{}, err
	}
	if len(manifestConflicts) > 0 {
		return conflictReport(request.DryRun, manifestConflicts), nil
	}
	resolvedLock, lockConflicts := extendInstallLock(snapshot, planned, resolved.Commit, validated)
	if len(lockConflicts) > 0 {
		return conflictReport(request.DryRun, lockConflicts), nil
	}
	lockBytes, err := s.codec.Encode(resolvedLock)
	if err != nil {
		return change.Report{}, err
	}
	targets := make([]harness.ResourcePath, 0, len(planned))
	for _, item := range planned {
		targets = append(targets, item.target)
	}
	inspection, err := s.installStore.InspectInstall(ctx, InstallInspectRequest{
		Selection: request.Selection,
		Manifest:  snapshot.Manifest,
		Targets:   targets,
	})
	if err != nil {
		return change.Report{}, err
	}
	missingDirs, planConflicts := installDirectoryPlan(inspection, validated, planned)
	planConflicts = append(planConflicts, receiptConflicts(inspection.Ownership, inspection.Root)...)
	if len(planConflicts) > 0 {
		return conflictReport(request.DryRun, planConflicts), nil
	}
	receipt, receiptConflicts, err := buildInstallReceipt(inspection, planned, validated)
	if err != nil {
		return change.Report{}, err
	}
	if len(receiptConflicts) > 0 {
		return conflictReport(request.DryRun, receiptConflicts), nil
	}
	receiptBytes, err := s.installStore.EncodeOwnership(receipt)
	if err != nil {
		return change.Report{}, err
	}
	for _, directory := range inspection.Ownership.MissingDirectories {
		missingDirs[directory] = true
	}
	actions := make([]change.Action, 0)
	for _, directory := range sortedMissingDirectories(missingDirs) {
		actions = append(actions, change.DirectoryAction(directory))
	}
	actions = append(actions, installPayloadActions(planned, validated)...)
	if manifestChanged(snapshot.ManifestSnapshot.Data, manifestData) {
		actions = append(actions, change.ReplaceAction(manifestName, manifestData, snapshot.ManifestSnapshot))
	}
	if !snapshot.Lock.Present || !skilldomain.LockEqual(snapshot.Lock.Lock, resolvedLock) {
		actions = append(actions, lockAction(snapshot.LockSnapshot, lockBytes))
	}
	receiptAction := change.CreateAction(inspection.Ownership.Path, receiptBytes)
	if inspection.Ownership.Present {
		receiptAction = change.ReplaceAction(inspection.Ownership.Path, receiptBytes, inspection.Ownership.Snapshot)
	}
	actions = append(actions, receiptAction)
	plan := change.Plan{Actions: actions}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, plan)
}

func (s *Service) installManifestEdit(snapshot Snapshot, planned []plannedEntry) ([]byte, []diagnostic.Diagnostic, error) {
	data := snapshot.ManifestSnapshot.Data
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, item := range planned {
		edit, err := s.editor.AddEntry(data, item.entry)
		if err != nil {
			return nil, nil, err
		}
		if editConflicts := diagnostic.Errors(edit.Findings); len(editConflicts) > 0 {
			conflicts = append(conflicts, editConflicts...)
			continue
		}
		if !edit.Changed {
			return nil, nil, errManifestUnchanged
		}
		data = edit.Data
	}
	return data, conflicts, nil
}

func extendInstallLock(snapshot Snapshot, planned []plannedEntry, commit string, validated []validatedPayload) (skilldomain.Lock, []diagnostic.Diagnostic) {
	base := snapshot.Lock.Lock
	if !snapshot.Lock.Present {
		base = skilldomain.Lock{SchemaVersion: skilldomain.LockSchemaVersion, Entries: []skilldomain.LockEntry{}}
	}
	resolved := base
	conflicts := make([]diagnostic.Diagnostic, 0)
	for index, item := range planned {
		next, lockConflicts := skilldomain.ExtendRemoteLock(resolved, item.entry, commit, validated[index].Digest)
		if len(lockConflicts) > 0 {
			conflicts = append(conflicts, lockConflicts...)
			continue
		}
		resolved = next
	}
	return resolved, conflicts
}

func buildInstallReceipt(inspection InstallInspectResult, planned []plannedEntry, validated []validatedPayload) (skilldomain.Ownership, []diagnostic.Diagnostic, error) {
	receipt := skilldomain.Ownership{
		SchemaVersion: skilldomain.OwnershipSchemaVersion,
		Root:          inspection.Root,
		Entries:       make([]skilldomain.OwnershipEntry, 0),
	}
	if inspection.Ownership.Present {
		receipt = inspection.Ownership.Receipt
	}
	entries := append([]skilldomain.OwnershipEntry(nil), receipt.Entries...)
	conflicts := make([]diagnostic.Diagnostic, 0)
	for index, item := range planned {
		declaration, err := skilldomain.DeclarationSHA256(item.entry)
		if err != nil {
			return skilldomain.Ownership{}, nil, err
		}
		if ownershipEntryExists(entries, item.entry.Scope, item.entry.ID) {
			conflicts = append(conflicts, conflict(
				codeOwnershipMismatch, inspection.Ownership.Path, messageOwnershipMismatch, fixOwnership,
			))
			continue
		}
		files := make([]string, 0, len(validated[index].Files))
		for _, file := range validated[index].Files {
			files = append(files, file.Path)
		}
		sort.Strings(files)
		entries = append(entries, skilldomain.OwnershipEntry{
			Scope:             item.entry.Scope,
			ID:                item.entry.ID,
			Target:            item.target,
			DeclarationSHA256: declaration,
			ContentSHA256:     validated[index].Digest,
			Files:             files,
		})
	}
	receipt.Entries = entries
	return skilldomain.SortOwnership(receipt), conflicts, nil
}

func ownershipEntryExists(entries []skilldomain.OwnershipEntry, scope harness.PortableID, id harness.PortableID) bool {
	for _, entry := range entries {
		if entry.Scope == scope && entry.ID == id {
			return true
		}
	}
	return false
}

func installPayloadActions(planned []plannedEntry, validated []validatedPayload) []change.Action {
	actions := make([]change.Action, 0)
	for index, item := range planned {
		target := string(item.target)
		for _, file := range validated[index].Files {
			action := change.CreateAction(target+"/"+file.Path, file.Content)
			action.Mode = change.FileModeRegular
			if file.Executable {
				action.Mode = change.FileModeExecutable
			}
			actions = append(actions, action)
		}
	}
	sort.SliceStable(actions, func(i, j int) bool { return actions[i].Path < actions[j].Path })
	return actions
}

func manifestChanged(original, proposed []byte) bool {
	return string(original) != string(proposed)
}
