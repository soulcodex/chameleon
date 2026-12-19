package skill

import (
	"context"
	"sort"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

// ListEntries returns safe ordered skill summaries and current offline findings without writing.
func (s *Service) ListEntries(ctx context.Context, request ListRequest) (ListReport, error) {
	if err := ctx.Err(); err != nil {
		return ListReport{}, err
	}
	var filter harness.PortableID
	if request.Scope != "" {
		parsed, err := harness.ParsePortableID(request.Scope)
		if err != nil {
			return ListReport{}, ErrScopeID
		}
		filter = parsed
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return ListReport{}, err
	}
	findings := queryBaseFindings(snapshot)
	if !queryManifestReadable(snapshot) {
		return ListReport{Entries: make([]EntrySummary, 0), Findings: change.SortConflicts(findings)}, nil
	}
	if filter != "" {
		if _, ok := snapshot.Manifest.Locations.Skills.Scopes[filter]; !ok {
			return ListReport{
				Entries: make([]EntrySummary, 0),
				Findings: []diagnostic.Diagnostic{
					conflict(codeScopeMissing, manifestName, messageScopeMissing, fixScopeMissing),
				},
			}, nil
		}
	}
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	findings = append(findings, snapshot.ScanFindings...)
	findings = append(findings, snapshot.LockFindings...)
	findings = append(findings, evidence.IntegrityFindings()...)
	entries := sortedEntries(snapshot.Manifest.Locations.Skills.Entries)
	summaries := make([]EntrySummary, 0, len(entries))
	for _, entry := range entries {
		inspection := evidence.InspectEntry(entry)
		findings = append(findings, inspection.Scan.Findings...)
		if filter != "" && entry.Scope != filter {
			continue
		}
		summaries = append(summaries, buildEntrySummary(snapshot, inspection))
	}
	return ListReport{Entries: summaries, Findings: change.SortConflicts(findings)}, nil
}

// InspectEntry returns one selected declaration's safe offline detail and current findings.
func (s *Service) InspectEntry(ctx context.Context, request InspectRequest) (InspectReport, error) {
	if err := ctx.Err(); err != nil {
		return InspectReport{}, err
	}
	scope, id, err := parseSkillKey(request.Key)
	if err != nil {
		return InspectReport{}, err
	}
	snapshot, err := s.store.LoadSkills(ctx, LoadRequest{Selection: request.Selection})
	if err != nil {
		return InspectReport{}, err
	}
	findings := queryBaseFindings(snapshot)
	if !queryManifestReadable(snapshot) {
		return InspectReport{Findings: change.SortConflicts(findings)}, nil
	}
	entry, ok := findManifestEntry(snapshot.Manifest, scope, id)
	if !ok {
		findings = append(findings, conflict(codeEntryMissing, manifestName, messageEntryMissing, fixEntryMissing))
		return InspectReport{Findings: change.SortConflicts(findings)}, nil
	}
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.Scans)
	inspection := evidence.InspectEntry(entry)
	findings = append(findings, snapshot.ScanFindings...)
	findings = append(findings, snapshot.LockFindings...)
	findings = append(findings, inspection.Findings...)
	return InspectReport{
		Found:    true,
		Entry:    buildEntrySummary(snapshot, inspection),
		Findings: change.SortConflicts(findings),
	}, nil
}

func queryBaseFindings(snapshot Snapshot) []diagnostic.Diagnostic {
	findings := append([]diagnostic.Diagnostic(nil), snapshot.ManifestFindings...)
	if !snapshot.ManifestValid && !diagnostic.HasErrors(findings) {
		findings = append(findings, conflict(
			codeManifestInvalid, manifestName, messageManifestInvalid, fixManifestInvalid,
		))
	}
	if snapshot.ManifestValid && (!snapshot.ManifestSnapshot.Exists || !snapshot.ManifestSnapshot.Regular) {
		findings = append(findings, conflict(
			codeManifestNotRegular, manifestName, messageManifestRegular, fixManifestRegular,
		))
	}
	return findings
}

func queryManifestReadable(snapshot Snapshot) bool {
	return snapshot.ManifestValid && snapshot.ManifestSnapshot.Exists && snapshot.ManifestSnapshot.Regular
}

func sortedEntries(entries []harness.SkillEntry) []harness.SkillEntry {
	sorted := append([]harness.SkillEntry(nil), entries...)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Scope != sorted[j].Scope {
			return sorted[i].Scope < sorted[j].Scope
		}
		return sorted[i].ID < sorted[j].ID
	})
	return sorted
}

func buildEntrySummary(snapshot Snapshot, inspection skilldomain.EntryInspection) EntrySummary {
	entry := inspection.Entry
	skills := snapshot.Manifest.Locations.Skills
	summary := EntrySummary{
		Scope:   entry.Scope,
		ID:      entry.ID,
		Enabled: entry.Enabled,
		Source: EntrySourceSummary{
			Kind:       entry.Source.Kind,
			Path:       entry.Source.Path,
			Repository: entry.Source.Repository,
			SkillPath:  entry.Source.SkillPath,
			Ref:        entry.Source.Ref,
		},
		Destination:  skilldomain.Destination(entry),
		Condition:    inspection.Condition,
		Drift:        inspection.Drift,
		LockPresent:  snapshot.Lock.Present,
		LockValid:    snapshot.Lock.Valid,
		HasLockEntry: inspection.HasLockEntry,
		LockEntry:    inspection.LockEntry,
		Resources:    append([]skilldomain.PayloadResource(nil), inspection.Scan.Resources...),
	}
	switch entry.Source.Kind {
	case harness.SkillSourceLocal:
		if path, ok := skills.LocalSourcePath(entry); ok {
			summary.Path = path
		}
	case harness.SkillSourceGit:
		if path, ok := skills.DestinationPath(entry); ok {
			summary.Path = path
		}
	}
	return summary
}
