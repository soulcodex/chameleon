package skill

import (
	"context"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// CheckUpdates performs explicit remote metadata inspection without protected writes.
func (s *Service) CheckUpdates(ctx context.Context, request CheckUpdatesRequest) (UpdateReport, error) {
	selection, err := parseUpdateSelection(request.Key, request.Scope, request.All)
	if err != nil {
		return UpdateReport{}, err
	}
	return s.runUpdate(ctx, request.Selection, selection, false, true)
}

// Update applies tracked branch revisions after complete preflight validation.
func (s *Service) Update(ctx context.Context, request UpdateRequest) (UpdateReport, error) {
	selection, err := parseUpdateSelection(request.Key, request.Scope, request.All)
	if err != nil {
		return UpdateReport{}, err
	}
	return s.runUpdate(ctx, request.Selection, selection, request.DryRun, false)
}

func (s *Service) runUpdate(
	ctx context.Context,
	rootSelection source.RootSelection,
	selection parsedUpdateSelection,
	dryRun bool,
	checkOnly bool,
) (UpdateReport, error) {
	if err := ctx.Err(); err != nil {
		return UpdateReport{}, err
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: rootSelection})
	if err != nil {
		return UpdateReport{}, err
	}
	baseConflicts := skillConflicts(snapshot)
	if len(baseConflicts) > 0 {
		return UpdateReport{DryRun: dryRun, Conflicts: change.SortConflicts(baseConflicts)}, nil
	}
	selected, selectionConflicts := selectUpdateEntries(snapshot.Manifest, selection)
	if len(selectionConflicts) > 0 {
		return UpdateReport{DryRun: dryRun, Conflicts: change.SortConflicts(selectionConflicts)}, nil
	}
	conflicts := append([]diagnostic.Diagnostic(nil), skilldomain.DeclarationFindings(
		snapshot.Manifest, snapshot.Lock, snapshot.Scans,
	)...)
	items := make([]UpdateItem, len(selected))
	states := make([]updateEntryState, len(selected))
	for index, entry := range selected {
		lockEntry, _, hasLock := findLockEntry(snapshot.Lock.Lock, entry.Scope, entry.ID)
		state := updateEntryState{entry: entry, lockEntry: lockEntry, targetIndex: -1}
		item := UpdateItem{Scope: string(entry.Scope), ID: string(entry.ID)}
		item.Source = entry.Source.Repository
		if hasLock {
			item.Current = lockEntry.Source.ResolvedCommit
		}
		if entry.Source.Kind == harness.SkillSourceLocal {
			item.Source = string(entry.Source.Path)
			if hasLock {
				item.Current = lockEntry.ContentSHA256
			}
		}
		switch {
		case entryLockBlocked(snapshot, entry):
			item.Status = UpdateStatusBlocked
		case entry.Source.Kind == harness.SkillSourceLocal:
			item.Status = UpdateStatusLocal
		case skilldomain.PinnedSelector(entry.Source.Ref):
			item.Status = UpdateStatusPinned
			item.Candidate = item.Current
		default:
			state.pending = true
		}
		items[index] = item
		states[index] = state
	}
	if !checkOnly && (len(conflicts) > 0 || blockedItems(items)) {
		markPendingBlocked(items)
		return UpdateReport{DryRun: dryRun, Items: items, Conflicts: change.SortConflicts(conflicts)}, nil
	}
	targets := make([]harness.ResourcePath, 0)
	pendingIndices := make([]int, 0)
	for index := range states {
		if !states[index].pending {
			continue
		}
		target, ok := snapshot.Manifest.Locations.Skills.DestinationPath(states[index].entry)
		if !ok {
			items[index].Status = UpdateStatusBlocked
			states[index].pending = false
			conflicts = append(conflicts, conflict(
				codeUpdateBlocked, manifestName, messageUpdateBlocked, fixUpdateBlocked,
			))
			continue
		}
		states[index].target = target
		states[index].targetIndex = len(targets)
		targets = append(targets, target)
		pendingIndices = append(pendingIndices, index)
	}
	inspection := InstallInspectResult{Targets: make([]TargetInspection, 0)}
	if len(targets) > 0 {
		inspection, err = s.installStore.InspectInstall(ctx, InstallInspectRequest{
			Selection: rootSelection,
			Manifest:  snapshot.Manifest,
			Targets:   targets,
		})
		if err != nil {
			return UpdateReport{}, err
		}
	}
	for _, index := range pendingIndices {
		state := &states[index]
		files, targetConflicts, validateErr := validateCurrentOwnedTarget(
			snapshot.Root, state.target, inspection.Targets[state.targetIndex],
			inspection.Ownership, state.entry, state.lockEntry,
		)
		if validateErr != nil {
			return UpdateReport{}, validateErr
		}
		state.files = files
		if len(targetConflicts) == 0 {
			continue
		}
		items[index].Status = UpdateStatusBlocked
		state.pending = false
		conflicts = append(conflicts, targetConflicts...)
	}
	if !checkOnly && (len(conflicts) > 0 || blockedItems(items)) {
		markPendingBlocked(items)
		return UpdateReport{DryRun: dryRun, Items: items, Conflicts: change.SortConflicts(conflicts)}, nil
	}
	acquisition := s.acquisition.NewSession()
	for index := range states {
		if !states[index].pending {
			continue
		}
		if err := ctx.Err(); err != nil {
			return UpdateReport{}, err
		}
		repository, parseErr := skilldomain.ParseRepository(states[index].entry.Source.Repository)
		if parseErr != nil {
			return UpdateReport{}, parseErr
		}
		resolved, resolveErr := acquisition.Resolve(ctx, ResolveRequest{
			Repository:   repository,
			RequestedRef: states[index].entry.Source.Ref,
			TokenEnv:     states[index].entry.Source.TokenEnv,
		})
		if resolveErr != nil {
			return UpdateReport{}, resolveErr
		}
		if err := ctx.Err(); err != nil {
			return UpdateReport{}, err
		}
		if err := validateResolvedSnapshot(resolved); err != nil {
			return UpdateReport{}, err
		}
		states[index].repository = repository
		states[index].resolved = resolved
		items[index].Candidate = resolved.Commit
		if strings.HasPrefix(resolved.ResolvedRef, "refs/tags/") {
			items[index].Status = UpdateStatusPinned
			continue
		}
		if resolved.Commit == items[index].Current {
			items[index].Status = UpdateStatusCurrent
			continue
		}
		items[index].Status = UpdateStatusAvailable
		states[index].hasUpdate = true
	}
	if checkOnly {
		return UpdateReport{DryRun: false, Items: items, Conflicts: change.SortConflicts(conflicts)}, nil
	}
	if len(conflicts) > 0 || blockedItems(items) {
		return UpdateReport{DryRun: dryRun, Items: items, Conflicts: change.SortConflicts(conflicts)}, nil
	}
	if !hasUpdateItems(states) {
		return UpdateReport{DryRun: dryRun, Items: items, Conflicts: change.SortConflicts(conflicts)}, nil
	}
	scratch, err := s.installStore.CreateScratch(ctx, snapshot.Root)
	if err != nil {
		return UpdateReport{}, err
	}
	defer func() { _ = scratch.Cleanup() }()
	budget := &selectedPayloadBudget{}
	for index := range states {
		if !states[index].hasUpdate {
			continue
		}
		if err := ctx.Err(); err != nil {
			return UpdateReport{DryRun: dryRun, Items: items}, err
		}
		payloads, payloadConflicts := buildSelectedPayloads(
			states[index].resolved.Entries,
			[]harness.RepositoryPath{states[index].entry.Source.SkillPath},
			budget,
		)
		if len(payloadConflicts) > 0 {
			items[index].Status = UpdateStatusBlocked
			conflicts = append(conflicts, payloadConflicts...)
			continue
		}
		payloads[0].Base = string(states[index].target)
		validated, validationConflicts, fetchErr := fetchAndInspectPayloads(
			ctx, acquisition, scratch, states[index].repository, states[index].resolved,
			payloads, snapshot.Manifest.Markdown,
		)
		if fetchErr != nil {
			return UpdateReport{DryRun: dryRun, Items: items, Conflicts: change.SortConflicts(conflicts)}, fetchErr
		}
		if len(validationConflicts) > 0 {
			items[index].Status = UpdateStatusBlocked
			conflicts = append(conflicts, validationConflicts...)
			continue
		}
		if len(validated) == 0 || validated[0].Digest == "" {
			items[index].Status = UpdateStatusBlocked
			conflicts = append(conflicts, conflict(
				codeInstallPayloadDigest, manifestName, messagePayloadDigest, fixPayloadDigest,
			))
			continue
		}
		states[index].validated = validated[0]
	}
	if len(conflicts) > 0 {
		return UpdateReport{DryRun: dryRun, Items: items, Conflicts: change.SortConflicts(conflicts)}, nil
	}
	plan, planConflicts, err := s.buildUpdatePlan(snapshot, inspection, states)
	if err != nil {
		return UpdateReport{DryRun: dryRun, Items: items}, err
	}
	if len(planConflicts) > 0 {
		return UpdateReport{DryRun: dryRun, Items: items, Conflicts: change.SortConflicts(planConflicts)}, nil
	}
	executed, err := change.Execute(ctx, s.store, snapshot.Root, dryRun, plan)
	return UpdateReport{
		DryRun:    executed.DryRun,
		Items:     items,
		Conflicts: change.SortConflicts(conflicts),
		Proposed:  executed.Proposed,
		Committed: executed.Committed,
		Failed:    executed.Failed,
		Remaining: executed.Remaining,
	}, err
}

func blockedItems(items []UpdateItem) bool {
	for _, item := range items {
		if item.Status == UpdateStatusBlocked {
			return true
		}
	}
	return false
}

func markPendingBlocked(items []UpdateItem) {
	for index := range items {
		if items[index].Status == "" {
			items[index].Status = UpdateStatusBlocked
		}
	}
}

func hasUpdateItems(states []updateEntryState) bool {
	for _, state := range states {
		if state.hasUpdate {
			return true
		}
	}
	return false
}
