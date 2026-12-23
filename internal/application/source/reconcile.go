package source

import (
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

// Selection narrows reconciliation to one container-relative subtree; an empty prefix selects the whole category.
type Selection struct {
	Prefix harness.RelativePath
}

// Matches reports whether rel belongs to the selected subtree or whole category.
func (s Selection) Matches(rel harness.RelativePath) bool {
	if s.Prefix == "" {
		return true
	}
	return strings.HasPrefix(string(rel), string(s.Prefix)+"/")
}

// ProblemKind classifies one deterministic reconciliation problem.
type ProblemKind string

const (
	// ProblemPathCollision reports a case-only membership or scanned path collision.
	ProblemPathCollision ProblemKind = "path_collision"
	// ProblemInvalidScanPath reports a discovered source path that cannot be declared as a concept entry.
	ProblemInvalidScanPath ProblemKind = "invalid_scan_path"
)

// Problem is one harness-relative reconciliation conflict.
type Problem struct {
	Kind ProblemKind
	Path string
}

// ReconcileResult is the deterministic proposed category membership and source set.
type ReconcileResult struct {
	ProposedEntries []harness.RelativePath
	Sources         []Document
	Additions       []harness.RelativePath
	Removals        []harness.RelativePath
	Problems        []Problem
}

// Reconcile prunes selected missing membership first, then validates path collisions and scanned additions.
func Reconcile(manifest harness.Manifest, category Category, snapshot Snapshot, selection Selection) ReconcileResult {
	location, ok := category.Location(manifest)
	if !ok {
		return ReconcileResult{}
	}
	result := ReconcileResult{
		ProposedEntries: make([]harness.RelativePath, 0, len(location.Entries)),
		Sources:         make([]Document, 0, len(snapshot.Entries)),
		Additions:       make([]harness.RelativePath, 0),
		Removals:        make([]harness.RelativePath, 0),
		Problems:        make([]Problem, 0),
	}
	entryByPath := make(map[harness.RelativePath]EntrySnapshot, len(snapshot.Entries))
	for _, entry := range snapshot.Entries {
		entryByPath[entry.Path] = entry
	}
	for _, entry := range location.Entries {
		state := entryByPath[entry]
		if selection.Matches(entry) && state.Status == StatusMissing {
			result.Removals = append(result.Removals, entry)
			continue
		}
		result.ProposedEntries = append(result.ProposedEntries, entry)
		result.Sources = append(result.Sources, state.SourceDocument())
	}
	result.Problems = append(result.Problems, MembershipCollisionProblems(location.Folder, result.ProposedEntries)...)
	seen := make(map[string]harness.RelativePath, len(result.ProposedEntries))
	for _, entry := range result.ProposedEntries {
		seen[strings.ToLower(string(entry))] = entry
	}
	scanSources := make(map[harness.RelativePath]ScannedSource, len(snapshot.Scan.Sources))
	additions := make([]harness.RelativePath, 0)
	for _, scanned := range snapshot.Scan.Sources {
		path := HarnessPath(location.Folder, scanned.Path)
		if !harness.ValidateConceptEntry(scanned.Path) {
			result.Problems = append(result.Problems, Problem{Kind: ProblemInvalidScanPath, Path: path})
			continue
		}
		if _, duplicate := scanSources[scanned.Path]; duplicate {
			result.Problems = append(result.Problems, Problem{Kind: ProblemPathCollision, Path: path})
			continue
		}
		scanSources[scanned.Path] = scanned
		if !selection.Matches(scanned.Path) {
			continue
		}
		if _, exists := entryByPath[scanned.Path]; exists {
			continue
		}
		key := strings.ToLower(string(scanned.Path))
		if previous, collision := seen[key]; collision && previous != scanned.Path {
			result.Problems = append(result.Problems, Problem{Kind: ProblemPathCollision, Path: path})
			continue
		}
		seen[key] = scanned.Path
		additions = append(additions, scanned.Path)
	}
	sort.Slice(additions, func(i, j int) bool { return additions[i] < additions[j] })
	result.Additions = additions
	for _, addition := range additions {
		result.Sources = append(result.Sources, scanSources[addition].SourceDocument())
	}
	return result
}

// MembershipCollisionProblems reports case-only membership path collisions for one category folder.
func MembershipCollisionProblems(folder harness.Folder, entries []harness.RelativePath) []Problem {
	seen := make(map[string]harness.RelativePath, len(entries))
	problems := make([]Problem, 0)
	for _, entry := range entries {
		key := strings.ToLower(string(entry))
		if previous, collision := seen[key]; collision && previous != entry {
			problems = append(problems, Problem{Kind: ProblemPathCollision, Path: HarnessPath(folder, entry)})
			continue
		}
		seen[key] = entry
	}
	return problems
}
