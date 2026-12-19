package skill

import (
	"context"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type syncEntry struct {
	entry       harness.SkillEntry
	lockEntry   skilldomain.LockEntry
	declaration string
	files       []skilldomain.PayloadFile
}

// Sync stages the selected enabled skill profile offline without mutating canonical sources.
func (s *Service) Sync(ctx context.Context, request SyncRequest) (change.Report, error) {
	if err := ctx.Err(); err != nil {
		return change.Report{}, err
	}
	requested, err := parseSyncProfile(request.Profile)
	if err != nil {
		return change.Report{}, err
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return change.Report{}, err
	}
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	conflicts := skillConflicts(snapshot)
	if !snapshot.Lock.Present {
		conflicts = append(conflicts, evidence.IntegrityFindings()...)
	}
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	selection, selectionFindings := skilldomain.SelectProfile(
		snapshot.Manifest.Locations.Skills, requested,
	)
	if len(selectionFindings) > 0 {
		return conflictReport(request.DryRun, selectionFindings), nil
	}
	paths := skilldomain.StageProfilePaths(snapshot.Manifest.Locations.State, selection.Profile)
	selected, entryConflicts, err := syncSelectedEntries(evidence, selection)
	if err != nil {
		return change.Report{}, err
	}
	if len(entryConflicts) > 0 {
		return conflictReport(request.DryRun, entryConflicts), nil
	}
	stage, err := s.installStore.InspectStage(ctx, StageInspectRequest{
		Selection: request.Selection,
		Paths:     paths,
	})
	if err != nil {
		return change.Report{}, err
	}
	plan, planConflicts, err := s.buildSyncPlan(paths, stage, selected)
	if err != nil {
		return change.Report{}, err
	}
	if len(planConflicts) > 0 {
		return conflictReport(request.DryRun, planConflicts), nil
	}
	return change.Execute(ctx, s.store, snapshot.Root, request.DryRun, plan)
}

func parseSyncProfile(raw string) (*harness.PortableID, error) {
	if raw == "" {
		return nil, nil
	}
	id, err := harness.ParsePortableID(raw)
	if err != nil {
		return nil, ErrProfileID
	}
	return &id, nil
}

func syncSelectedEntries(
	evidence skilldomain.EvidenceIndex,
	selection skilldomain.ProfileSelection,
) ([]syncEntry, []diagnostic.Diagnostic, error) {
	entries := make([]syncEntry, 0, len(selection.Entries))
	conflicts := make([]diagnostic.Diagnostic, 0)
	for _, entry := range selection.Entries {
		inspection := evidence.InspectEntry(entry)
		findings := diagnostic.Errors(inspection.Findings)
		conflicts = append(conflicts, findings...)
		if inspection.Condition == skilldomain.EntryMissing || inspection.Scan.Missing {
			path := inspection.Scan.HarnessBase
			if path == "" {
				path = manifestName
			}
			conflicts = append(conflicts, conflict(
				codeSyncMissingPayload, path, messageSyncMissingPayload, fixSyncMissingPayload,
			))
		}
		if inspection.Condition != skilldomain.EntryCurrent {
			if len(findings) == 0 {
				path := inspection.Scan.HarnessBase
				if path == "" {
					path = manifestName
				}
				conflicts = append(conflicts, conflict(
					codeSyncIncomplete, path, messageSyncIncomplete, fixSyncIncomplete,
				))
			}
			continue
		}
		lockEntry, ok := evidence.LockEntry(skilldomain.EntryKey(entry))
		if !ok {
			conflicts = append(conflicts, conflict(
				codeSyncIncomplete, manifestName, messageSyncIncomplete, fixSyncIncomplete,
			))
			continue
		}
		declaration, err := skilldomain.DeclarationSHA256(entry)
		if err != nil {
			return nil, nil, err
		}
		files := append([]skilldomain.PayloadFile(nil), inspection.Scan.Files...)
		sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
		if len(files) == 0 {
			conflicts = append(conflicts, conflict(
				codeSyncIncomplete, inspection.Scan.HarnessBase, messageSyncIncomplete, fixSyncIncomplete,
			))
			continue
		}
		entries = append(entries, syncEntry{
			entry:       entry,
			lockEntry:   lockEntry,
			declaration: declaration,
			files:       files,
		})
	}
	return entries, conflicts, nil
}
