package skill

import (
	"context"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// Restore restores selected declared remote payloads from exact immutable lock evidence.
func (s *Service) Restore(ctx context.Context, request RestoreRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	acquisition := s.acquisition.NewSession()
	keyScope, keyID, hasKey, err := parseRestoreKey(request.Key)
	if err != nil {
		return change.Report{}, err
	}
	scopeFilter, hasScope, err := parseRestoreScope(request.Scope)
	if err != nil {
		return change.Report{}, err
	}
	if hasKey && hasScope && keyScope != scopeFilter {
		return change.Report{}, ErrRestoreSelection
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	conflicts := skillConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	selected, selectionConflicts := selectRestoreEntries(
		snapshot.Manifest, keyScope, keyID, hasKey, scopeFilter, hasScope,
	)
	if len(selectionConflicts) > 0 {
		return conflictReport(request.DryRun, selectionConflicts), nil
	}
	selectedKeys := make(map[skilldomain.Key]bool, len(selected))
	selectedBases := make(map[string]bool, len(selected))
	skills := snapshot.Manifest.Locations.Skills
	for _, entry := range selected {
		selectedKeys[skilldomain.EntryKey(entry)] = true
		if target, ok := skills.DestinationPath(entry); ok {
			selectedBases[string(target)] = true
		}
	}
	for _, scan := range snapshot.Scans {
		if selectedKeys[skilldomain.EntryKey(scan.Entry)] {
			selectedBases[scan.HarnessBase] = true
		}
	}
	integrity := skilldomain.IntegrityFindings(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	for _, finding := range integrity {
		if finding.Code == "lock.content_drift" && selectedBases[finding.Path] {
			continue
		}
		conflicts = append(conflicts, finding)
	}
	for _, scan := range snapshot.Scans {
		if selectedKeys[skilldomain.EntryKey(scan.Entry)] {
			continue
		}
		conflicts = append(conflicts, diagnostic.Errors(scan.Findings)...)
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	lockByKey := make(map[skilldomain.Key]skilldomain.LockEntry, len(snapshot.Lock.Lock.Entries))
	for _, entry := range snapshot.Lock.Lock.Entries {
		lockByKey[skilldomain.LockKey(entry)] = entry
	}
	items, conflicts, err := s.resolveRestoreItems(ctx, acquisition, snapshot, selected, lockByKey)
	if err != nil {
		return change.Report{}, err
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	targets := make([]harness.ResourcePath, 0, len(items))
	for _, item := range items {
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
	plans, missingDirs, planConflicts := buildRestoreTargetPlans(inspection, items)
	if len(planConflicts) > 0 {
		return conflictReport(request.DryRun, planConflicts), nil
	}
	needsWrite := false
	for _, plan := range plans {
		if !plan.complete() {
			needsWrite = true
			break
		}
	}
	if !needsWrite {
		return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: []change.Action{}})
	}
	receipt, receiptChanged, receiptConflicts := buildRestoreReceipt(inspection.Ownership, inspection.Root, plans)
	if len(receiptConflicts) > 0 {
		return conflictReport(request.DryRun, receiptConflicts), nil
	}
	if receiptChanged {
		for _, directory := range inspection.Ownership.MissingDirectories {
			missingDirs[directory] = true
		}
	}
	actions := make([]change.Action, 0)
	for _, directory := range sortedMissingDirectories(missingDirs) {
		actions = append(actions, change.DirectoryAction(directory))
	}
	actions = append(actions, restorePayloadActions(plans)...)
	if receiptChanged {
		receiptBytes, encodeErr := s.installStore.EncodeOwnership(receipt)
		if encodeErr != nil {
			return change.Report{}, encodeErr
		}
		action := change.CreateAction(inspection.Ownership.Path, receiptBytes)
		if inspection.Ownership.Present {
			action = change.ReplaceAction(inspection.Ownership.Path, receiptBytes, inspection.Ownership.Snapshot)
		}
		actions = append(actions, action)
	}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, change.Plan{Actions: actions})
}

func (s *Service) resolveRestoreItems(ctx context.Context, acquisition Acquisition, snapshot Snapshot, selected []harness.SkillEntry, lockByKey map[skilldomain.Key]skilldomain.LockEntry) ([]restoreItem, []diagnostic.Diagnostic, error) {
	scratch, err := s.installStore.CreateScratch(ctx, snapshot.Root)
	if err != nil {
		return nil, nil, err
	}
	defer func() { _ = scratch.Cleanup() }()
	items := make([]restoreItem, 0, len(selected))
	budget := &selectedPayloadBudget{}
	skills := snapshot.Manifest.Locations.Skills
	for _, entry := range selected {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		lockEntry, ok := lockByKey[skilldomain.EntryKey(entry)]
		if !ok {
			return nil, []diagnostic.Diagnostic{conflict(
				codeRestoreCommit, lockName, messageRestoreCommit, fixRestoreCommit,
			)}, nil
		}
		if !skilldomain.CommitID(lockEntry.Source.ResolvedCommit) {
			return nil, []diagnostic.Diagnostic{conflict(
				codeRestoreCommit, lockName, messageRestoreCommit, fixRestoreCommit,
			)}, nil
		}
		repository, parseErr := skilldomain.ParseRepository(entry.Source.Repository)
		if parseErr != nil {
			return nil, nil, parseErr
		}
		target, ok := skills.DestinationPath(entry)
		if !ok {
			return nil, []diagnostic.Diagnostic{conflict(
				codeRestoreSelection, manifestName, messageRestoreSelection, fixRestoreSelection,
			)}, nil
		}
		resolved, resolveErr := acquisition.Resolve(ctx, ResolveRequest{
			Repository:   repository,
			RequestedRef: lockEntry.Source.ResolvedCommit,
			TokenEnv:     entry.Source.TokenEnv,
		})
		if resolveErr != nil {
			return nil, nil, resolveErr
		}
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
		if err := validateResolvedSnapshot(resolved); err != nil {
			return nil, nil, err
		}
		if resolved.Commit != lockEntry.Source.ResolvedCommit {
			return nil, []diagnostic.Diagnostic{conflict(
				codeRestoreCommit, lockName, messageRestoreCommit, fixRestoreCommit,
			)}, nil
		}
		payloads, payloadConflicts := buildSelectedPayloads(
			resolved.Entries, []harness.RepositoryPath{lockEntry.Source.SkillPath}, budget,
		)
		if len(payloadConflicts) > 0 {
			return nil, payloadConflicts, nil
		}
		payloads[0].Base = string(target)
		validated, validationConflicts, fetchErr := fetchAndInspectPayloads(
			ctx, acquisition, scratch, repository, resolved, payloads, snapshot.Manifest.Markdown,
		)
		if fetchErr != nil {
			return nil, nil, fetchErr
		}
		if len(validationConflicts) > 0 {
			return nil, validationConflicts, nil
		}
		if validated[0].Digest != lockEntry.ContentSHA256 {
			return nil, []diagnostic.Diagnostic{conflict(
				codeRestoreContent, lockName, messageRestoreContent, fixRestoreContent,
			)}, nil
		}
		items = append(items, restoreItem{
			entry:     entry,
			lock:      lockEntry,
			target:    target,
			validated: validated[0],
		})
	}
	return items, nil, nil
}

func parseRestoreKey(raw string) (harness.PortableID, harness.PortableID, bool, error) {
	if raw == "" {
		return "", "", false, nil
	}
	parts := strings.Split(raw, "/")
	if len(parts) != restoreKeyParts {
		return "", "", false, ErrRestoreSelection
	}
	scope, err := harness.ParsePortableID(parts[0])
	if err != nil {
		return "", "", false, ErrRestoreSelection
	}
	id, err := harness.ParsePortableID(parts[1])
	if err != nil {
		return "", "", false, ErrRestoreSelection
	}
	return scope, id, true, nil
}

func parseRestoreScope(raw string) (harness.PortableID, bool, error) {
	if raw == "" {
		return "", false, nil
	}
	scope, err := harness.ParsePortableID(raw)
	if err != nil {
		return "", false, ErrScopeID
	}
	return scope, true, nil
}

func selectRestoreEntries(manifest harness.Manifest, keyScope, keyID harness.PortableID, hasKey bool, scopeFilter harness.PortableID, hasScope bool) ([]harness.SkillEntry, []diagnostic.Diagnostic) {
	entries := manifest.Locations.Skills.Entries
	if hasKey {
		return selectSingleRestoreEntry(entries, keyScope, keyID)
	}
	selected := make([]harness.SkillEntry, 0, len(entries))
	for _, entry := range entries {
		if hasScope && entry.Scope != scopeFilter {
			continue
		}
		if entry.Source.Kind != harness.SkillSourceGit {
			continue
		}
		selected = append(selected, entry)
	}
	if len(selected) == 0 {
		return nil, []diagnostic.Diagnostic{conflict(
			codeRestoreSelection, manifestName, messageRestoreSelection, fixRestoreSelection,
		)}
	}
	sortRestoreEntries(selected)
	return selected, nil
}

func selectSingleRestoreEntry(entries []harness.SkillEntry, keyScope, keyID harness.PortableID) ([]harness.SkillEntry, []diagnostic.Diagnostic) {
	for _, entry := range entries {
		if entry.Scope != keyScope || entry.ID != keyID {
			continue
		}
		if entry.Source.Kind != harness.SkillSourceGit {
			return nil, []diagnostic.Diagnostic{conflict(
				codeRestoreNotRemote, manifestName, messageRestoreNotRemote, fixRestoreSelection,
			)}
		}
		return []harness.SkillEntry{entry}, nil
	}
	return nil, []diagnostic.Diagnostic{conflict(
		codeRestoreSelection, manifestName, messageRestoreSelection, fixRestoreSelection,
	)}
}

func sortRestoreEntries(entries []harness.SkillEntry) {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].Scope != entries[j].Scope {
			return entries[i].Scope < entries[j].Scope
		}
		return entries[i].ID < entries[j].ID
	})
}
