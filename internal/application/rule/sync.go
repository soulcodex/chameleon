package rule

import (
	"context"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/initialize"
	"github.com/soulcodex/chameleon/internal/domain/guidance"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Sync reconciles valid selected sources and prunes selected missing membership before routing validation.
func (s *Service) Sync(ctx context.Context, request SyncRequest) (Report, error) {
	if err := ctx.Err(); err != nil {
		return Report{}, err
	}
	selection, err := guidance.ParseRuleSelection(request.Path)
	if err != nil {
		return Report{}, err
	}
	snapshot, err := s.store.LoadRules(ctx, LoadRequest{
		Selection:  request.Selection,
		Scan:       true,
		ScanPrefix: selection.Prefix,
	})
	if err != nil {
		return Report{}, err
	}
	conflicts := baseConflicts(snapshot)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	conflicts = append(conflicts, errorFindings(snapshot.Scan.Findings)...)
	entryByPath := make(map[harness.RelativePath]EntrySnapshot, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		entryByPath[entry.Path] = entry
	}
	proposedEntries := make([]harness.RelativePath, 0, len(snapshot.Manifest.Locations.Rules.Entries))
	sources := make([]sourceDocument, 0, len(snapshot.Entries))
	removals := make([]harness.RelativePath, 0)
	for _, entry := range snapshot.Manifest.Locations.Rules.Entries {
		state := entryByPath[entry]
		if selection.Matches(entry) && state.Status == SourceMissing {
			removals = append(removals, entry)
			continue
		}
		proposedEntries = append(proposedEntries, entry)
		sources = append(sources, sourceFromEntry(state))
	}
	conflicts = append(conflicts, membershipCollisionConflicts(snapshot.Manifest, proposedEntries)...)
	seen := make(map[string]harness.RelativePath, len(proposedEntries))
	for _, entry := range proposedEntries {
		seen[strings.ToLower(string(entry))] = entry
	}
	scanSources := make(map[harness.RelativePath]ScannedSource, len(snapshot.Scan.Sources))
	additions := make([]harness.RelativePath, 0)
	for _, source := range snapshot.Scan.Sources {
		if !harness.ValidateConceptEntry(source.Path) {
			conflicts = append(conflicts, conflict(
				codeScanPathInvalid, harnessPath(snapshot.Manifest, source.Path), messageScanPathInvalid, fixScanPathInvalid,
			))
			continue
		}
		if _, duplicate := scanSources[source.Path]; duplicate {
			conflicts = append(conflicts, conflict(
				codePathCollision, harnessPath(snapshot.Manifest, source.Path), messagePathCollision, fixPathCollision,
			))
			continue
		}
		scanSources[source.Path] = source
		if !selection.Matches(source.Path) {
			continue
		}
		if _, exists := entryByPath[source.Path]; exists {
			continue
		}
		key := strings.ToLower(string(source.Path))
		if previous, collision := seen[key]; collision && previous != source.Path {
			conflicts = append(conflicts, conflict(
				codePathCollision, harnessPath(snapshot.Manifest, source.Path), messagePathCollision, fixPathCollision,
			))
			continue
		}
		seen[key] = source.Path
		additions = append(additions, source.Path)
	}
	sort.Slice(additions, func(i, j int) bool { return additions[i] < additions[j] })
	for _, addition := range additions {
		sources = append(sources, sourceFromScanned(scanSources[addition]))
	}
	conflicts = append(conflicts, validateSources(snapshot.Manifest, sources)...)
	if len(conflicts) > 0 {
		return conflictReport(request.DryRun, conflicts), nil
	}
	edited := MembershipResult{}
	if len(removals) > 0 || len(additions) > 0 {
		edited, err = s.editor.EditRulesMembership(snapshot.ManifestSnapshot.Data, MembershipEdit{
			Add: additions, Remove: removals,
		})
		if err != nil {
			return Report{}, err
		}
		if editConflicts := errorFindings(edited.Findings); len(editConflicts) > 0 {
			return conflictReport(request.DryRun, editConflicts), nil
		}
		if !edited.Changed {
			return Report{}, errMembershipUnchanged
		}
	}
	routingConflicts, routingActions := s.planner.Plan(initialize.RoutingInput{
		Agents: snapshot.Agents,
		Router: snapshot.Router,
		Mode:   snapshot.Manifest.Router,
		Plan:   buildRoutingPlan(snapshot.Manifest, sources),
		Policy: snapshot.Manifest.Markdown,
	})
	if len(routingConflicts) > 0 {
		return conflictReport(request.DryRun, routingConflicts), nil
	}
	actions := make([]change.Action, 0, 1+len(routingActions))
	if edited.Changed {
		actions = append(actions, replaceAction(manifestName, edited.Data, snapshot.ManifestSnapshot))
	}
	actions = append(actions, routingActions...)
	return s.finish(ctx, snapshot.Root, request.DryRun, actions)
}
