package synchronize

import (
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

func validateSelectedSkills(
	snapshot Snapshot,
	requested *harness.PortableID,
) ([]diagnostic.Diagnostic, []SkillView, string) {
	skills := snapshot.Manifest.Locations.Skills
	if requested == nil && emptyUnconfiguredSkills(skills) {
		return nil, nil, ""
	}
	selection, selectionFindings := skilldomain.SelectProfile(skills, requested)
	conflicts := diagnostic.Errors(selectionFindings)
	if len(conflicts) > 0 {
		return conflicts, nil, ""
	}
	evidence := skilldomain.NewEvidenceIndex(snapshot.Manifest, snapshot.Lock, snapshot.SkillScans)
	if !snapshot.Lock.Present {
		conflicts = append(conflicts, evidence.IntegrityFindings()...)
	}
	views := make([]SkillView, 0, len(selection.Entries))
	for _, entry := range selection.Entries {
		inspection := evidence.InspectEntry(entry)
		entryErrors := diagnostic.Errors(inspection.Findings)
		conflicts = append(conflicts, entryErrors...)
		base := inspection.Scan.HarnessBase
		if base == "" {
			base = manifestName
		}
		if inspection.Condition == skilldomain.EntryMissing || inspection.Scan.Missing {
			conflicts = append(conflicts, syncConflict(
				codeSkillMissing, base, messageSkillMissing, fixSkillMissing,
			))
		}
		if inspection.Condition != skilldomain.EntryCurrent {
			if len(entryErrors) == 0 {
				conflicts = append(conflicts, syncConflict(
					codeSkillIncomplete, base, messageSkillIncomplete, fixSkillIncomplete,
				))
			}
			continue
		}
		if _, ok := evidence.LockEntry(skilldomain.EntryKey(entry)); !ok {
			conflicts = append(conflicts, syncConflict(
				codeSkillIncomplete, manifestName, messageSkillIncomplete, fixSkillIncomplete,
			))
			continue
		}
		files := append([]skilldomain.PayloadFile(nil), inspection.Scan.Files...)
		sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
		if len(files) == 0 {
			conflicts = append(conflicts, syncConflict(
				codeSkillIncomplete, base, messageSkillIncomplete, fixSkillIncomplete,
			))
			continue
		}
		view := SkillView{ID: entry.ID, Files: make([]SkillFile, 0, len(files))}
		for _, file := range files {
			view.Files = append(view.Files, SkillFile{
				Path:       file.Path,
				OriginPath: harness.ResourcePath(base + "/" + file.Path),
				Content:    file.Content,
				Executable: file.Executable,
			})
		}
		views = append(views, view)
	}
	if len(conflicts) > 0 {
		return conflicts, nil, ""
	}
	return nil, views, string(selection.Profile)
}

func emptyUnconfiguredSkills(skills harness.SkillLocations) bool {
	return len(skills.Entries) == 0 &&
		len(skills.Scopes) == 0 &&
		len(skills.Profiles) == 0 &&
		skills.DefaultProfile == nil
}
