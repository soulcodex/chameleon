package filesystem

import (
	"context"
	"os"
	"sort"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type manifestSkillScan struct {
	Scans    []skilldomain.EntryScan
	Findings []diagnostic.Diagnostic
	Generic  []rawMarkdown
}

func scanManifestSkillEntries(ctx context.Context, root *os.Root, manifest harness.Manifest) (manifestSkillScan, error) {
	skills := manifest.Locations.Skills
	result := manifestSkillScan{
		Scans:    make([]skilldomain.EntryScan, 0, len(skills.Entries)),
		Findings: make([]diagnostic.Diagnostic, 0),
		Generic:  make([]rawMarkdown, 0),
	}
	categoryRoot, state, findings, err := openCategory(root, skills.Folder)
	if err != nil {
		return result, err
	}
	result.Findings = append(result.Findings, findings...)
	if categoryRoot != nil {
		defer func() { _ = categoryRoot.Close() }()
	}
	scopeRoots := make(map[harness.PortableID]*os.Root)
	scopeStates := make(map[harness.PortableID]categoryState)
	if state == categoryPresent {
		for _, scopeID := range sortedScopes(skills.Scopes) {
			harnessScope, ok := skills.ScopeRootPath(scopeID)
			if !ok {
				continue
			}
			scopeRoot, scopeState, scopeFindings, err := openScopeRoot(
				categoryRoot, skills.Scopes[scopeID], string(harnessScope),
			)
			if err != nil {
				return result, err
			}
			result.Findings = append(result.Findings, scopeFindings...)
			scopeRoots[scopeID] = scopeRoot
			scopeStates[scopeID] = scopeState
		}
	}
	defer func() {
		for _, scopeRoot := range scopeRoots {
			if scopeRoot != nil {
				_ = scopeRoot.Close()
			}
		}
	}()
	for _, entry := range skills.Entries {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		baseHarness, relRoot, ok := skillPayloadLocation(skills, entry)
		scan := skilldomain.EntryScan{Entry: entry, HarnessBase: baseHarness}
		if !ok {
			result.Scans = append(result.Scans, scan)
			continue
		}
		if state == categoryInvalid {
			result.Scans = append(result.Scans, scan)
			continue
		}
		scopeState, scopeKnown := scopeStates[entry.Scope]
		if state == categoryAbsent || !scopeKnown || scopeState == categoryAbsent {
			scan.Missing = true
			appendOutcomeFinding(&scan.Findings, outcomeMissing, baseHarness)
			result.Scans = append(result.Scans, scan)
			continue
		}
		if scopeState == categoryInvalid {
			result.Scans = append(result.Scans, scan)
			continue
		}
		scopeRoot := scopeRoots[entry.Scope]
		if scopeRoot == nil {
			result.Scans = append(result.Scans, scan)
			continue
		}
		tree, err := scanSkillTree(ctx, scopeRoot, relRoot, baseHarness, manifest.Markdown)
		if err != nil {
			return result, err
		}
		scan.PayloadSHA256 = tree.Digest
		scan.DigestAvailable = tree.DigestAvailable
		scan.Missing = tree.Missing
		scan.Resources = tree.Resources
		scan.Files = tree.Files
		scan.Findings = tree.Findings
		if entry.Source.Kind == harness.SkillSourceLocal {
			result.Generic = append(result.Generic, tree.GenericMarkdown...)
		}
		result.Scans = append(result.Scans, scan)
	}
	return result, nil
}

func skillPayloadLocation(skills harness.SkillLocations, entry harness.SkillEntry) (string, harness.RelativePath, bool) {
	if entry.Source.Kind == harness.SkillSourceLocal {
		base, ok := skills.LocalSourcePath(entry)
		if !ok {
			return "", "", false
		}
		return string(base), entry.Source.Path, true
	}
	base, ok := skills.DestinationPath(entry)
	if !ok {
		return "", "", false
	}
	return string(base), skilldomain.Destination(entry), true
}

func sortedScopes(scopes map[harness.PortableID]harness.RelativePath) []harness.PortableID {
	names := make([]harness.PortableID, 0, len(scopes))
	for name := range scopes {
		names = append(names, name)
	}
	sort.Slice(names, func(i, j int) bool { return names[i] < names[j] })
	return names
}
