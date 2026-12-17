package filesystem

import (
	"context"
	"os"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/adapters/yaml"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/check"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	codeRulePathSymlink  = "path.symlink"
	messagePathSymlink   = "Rule path component must be a real directory, not a symbolic link."
	fixPathSymlink       = "Replace the linked path component with a real directory inside the configured container."
	codePathDirectory    = "path.not_directory"
	messagePathDir       = "Rule path component must be a directory."
	fixPathDir           = "Replace the conflicting path component with a directory or choose another rule path."
	codeRulePathCollide  = "rule.path_collision"
	messagePathCollision = "Rule path collides with an existing path differing only by case."
	fixPathCollision     = "Use a distinct lower-case rule path without case collisions."
)

type ruleSnapshotLoader struct {
	ctx       context.Context
	root      *os.Root
	validator *schema.Validator
	findings  []diagnostic.Diagnostic
	result    rule.Snapshot
}

// LoadRules reads the selected harness manifest, declared rule sources and requested confined preflight state.
func (m *Mutator) LoadRules(ctx context.Context, request rule.LoadRequest) (rule.Snapshot, error) {
	if err := ctx.Err(); err != nil {
		return rule.Snapshot{}, err
	}
	rootPath, err := resolveRoot(request.Selection, m.cwd)
	if err != nil {
		return rule.Snapshot{}, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return rule.Snapshot{}, safeError(messageOpenHarnessRoot, err)
	}
	defer func() { _ = root.Close() }()
	loader := &ruleSnapshotLoader{
		ctx:       ctx,
		root:      root,
		validator: m.validator,
		findings:  make([]diagnostic.Diagnostic, 0),
		result: rule.Snapshot{
			Root:    rootPath,
			Entries: make([]rule.EntrySnapshot, 0),
			Scan:    rule.ScanSnapshot{Sources: make([]rule.ScannedSource, 0), Findings: make([]diagnostic.Diagnostic, 0)},
		},
	}
	if err := loader.loadManifest(); err != nil {
		return rule.Snapshot{}, err
	}
	if loader.result.ManifestValid {
		if err := loader.loadRules(request); err != nil {
			return rule.Snapshot{}, err
		}
	}
	loader.result.Findings = append(loader.result.Findings, loader.findings...)
	if loader.result.Agents, err = readMutationSnapshot(root, agentsRootName); err != nil {
		return rule.Snapshot{}, err
	}
	if loader.result.Router, err = readMutationSnapshot(root, routerRootName); err != nil {
		return rule.Snapshot{}, err
	}
	return loader.result, nil
}

func (l *ruleSnapshotLoader) loadManifest() error {
	if err := l.ctx.Err(); err != nil {
		return err
	}
	snapshot, err := readMutationSnapshot(l.root, manifestName)
	if err != nil {
		return err
	}
	l.result.ManifestSnapshot = snapshot
	if !snapshot.Exists {
		return errRootManifest
	}
	data := snapshot.Data
	if !snapshot.Regular {
		var outcome pathOutcome
		data, outcome, err = readContained(l.root, manifestName)
		if err != nil {
			return err
		}
		if outcome != outcomeOK {
			if err := recordOutcomeFinding(&l.findings, outcome, manifestName, nil); err != nil {
				return err
			}
			return nil
		}
	}
	node, parseFindings := yaml.Parse(data, manifestName)
	if len(parseFindings) > 0 {
		l.findings = append(l.findings, parseFindings...)
		return nil
	}
	projection, projectionFindings := yaml.ProjectJSON(node, manifestName)
	if len(projectionFindings) > 0 {
		l.findings = append(l.findings, projectionFindings...)
		return nil
	}
	domainManifest, findings, err := manifestadapter.Parse(projection, manifestName, l.validator)
	if err != nil {
		return safeError("validate manifest", err)
	}
	l.findings = append(l.findings, findings...)
	if hasError(findings) {
		return nil
	}
	l.result.Manifest = domainManifest
	l.result.ManifestValid = true
	return nil
}

func (l *ruleSnapshotLoader) loadRules(request rule.LoadRequest) error {
	location := l.result.Manifest.Locations.Rules
	loader := &loader{
		ctx:       l.ctx,
		root:      l.root,
		validator: l.validator,
		snapshot:  check.Snapshot{Findings: make([]diagnostic.Diagnostic, 0)},
	}
	categoryRoot, state, err := loader.openCategory(location.Folder)
	if err != nil {
		return err
	}
	l.findings = append(l.findings, loader.snapshot.Findings...)
	if categoryRoot != nil {
		defer func() { _ = categoryRoot.Close() }()
	}
	if state == categoryInvalid {
		return nil
	}
	for _, entry := range location.Entries {
		if err := l.ctx.Err(); err != nil {
			return err
		}
		entrySnapshot, err := readRuleEntry(l.ctx, categoryRoot, state, location.Folder, entry)
		if err != nil {
			return err
		}
		l.result.Entries = append(l.result.Entries, entrySnapshot)
	}
	if request.InspectTarget {
		target, err := inspectRuleTarget(l.ctx, categoryRoot, state, location.Folder, request.Target)
		if err != nil {
			return err
		}
		l.result.Target = target
	}
	if request.Scan {
		scan, err := scanRuleSources(l.ctx, categoryRoot, state, location.Folder, request.ScanPrefix)
		if err != nil {
			return err
		}
		l.result.Scan = scan
	}
	return nil
}

func readRuleEntry(ctx context.Context, categoryRoot *os.Root, state categoryState, folder harness.Folder, entry harness.RelativePath) (rule.EntrySnapshot, error) {
	harnessPath := string(harness.ResolveResource(folder, entry))
	snapshot := rule.EntrySnapshot{Path: entry, Status: rule.SourceMissing}
	if state == categoryAbsent {
		snapshot.Findings = append(snapshot.Findings, diagnostic.NewError(
			codeResourceMissing, harnessPath, diagnostic.Position{}, messageMissing, fixMissing,
		))
		return snapshot, nil
	}
	if err := ctx.Err(); err != nil {
		return rule.EntrySnapshot{}, err
	}
	info, err := categoryRoot.Lstat(string(entry))
	if err != nil {
		outcome, safe := classifyPathError(err, "inspect rule source")
		if outcome == outcomeFatal {
			return rule.EntrySnapshot{}, safe
		}
		snapshot.Status = statusForOutcome(outcome)
		if err := recordOutcomeFinding(&snapshot.Findings, outcome, harnessPath, nil); err != nil {
			return rule.EntrySnapshot{}, err
		}
		return snapshot, nil
	}
	if info.Mode()&os.ModeSymlink == 0 && !info.Mode().IsRegular() {
		snapshot.Status = rule.SourceNotRegular
		snapshot.Snapshot = change.Snapshot{Exists: true, Regular: false}
		snapshot.Findings = append(snapshot.Findings, diagnostic.NewError(
			codeResourceType, harnessPath, diagnostic.Position{}, messageNotRegular, fixNotRegular,
		))
		return snapshot, nil
	}
	if info.Mode()&os.ModeSymlink == 0 {
		snapshot.Snapshot = change.Snapshot{Exists: true, Regular: true, Mode: info.Mode().Perm()}
	}
	data, outcome, err := readContained(categoryRoot, string(entry))
	if err != nil {
		return rule.EntrySnapshot{}, err
	}
	if outcome != outcomeOK {
		snapshot.Status = statusForOutcome(outcome)
		if err := recordOutcomeFinding(&snapshot.Findings, outcome, harnessPath, nil); err != nil {
			return rule.EntrySnapshot{}, err
		}
		return snapshot, nil
	}
	if info.Mode()&os.ModeSymlink == 0 {
		snapshot.Snapshot.Data = data
	}
	document, findings := markdown.Parse(data, harnessPath)
	snapshot.Status = rule.SourcePresent
	snapshot.Raw = data
	snapshot.Document = document
	snapshot.Findings = append(snapshot.Findings, findings...)
	return snapshot, nil
}

func statusForOutcome(outcome pathOutcome) rule.SourceStatus {
	switch outcome {
	case outcomeMissing:
		return rule.SourceMissing
	case outcomeEscape, outcomeInvalidLink:
		return rule.SourceEscape
	case outcomeNotRegular:
		return rule.SourceNotRegular
	default:
		return rule.SourceNotRegular
	}
}

func recordOutcomeFinding(findings *[]diagnostic.Diagnostic, outcome pathOutcome, path string, cause error) error {
	var finding diagnostic.Diagnostic
	switch outcome {
	case outcomeMissing:
		finding = diagnostic.NewError(codeResourceMissing, path, diagnostic.Position{}, messageMissing, fixMissing)
	case outcomeEscape, outcomeInvalidLink:
		finding = diagnostic.NewError(codePathEscape, path, diagnostic.Position{}, messagePathEscape, fixPathEscape)
	case outcomeNotRegular:
		finding = diagnostic.NewError(codeResourceType, path, diagnostic.Position{}, messageNotRegular, fixNotRegular)
	case outcomeFatal:
		if cause != nil {
			return cause
		}
		return safeError(messageReadConfined, nil)
	default:
		return nil
	}
	*findings = append(*findings, finding)
	return nil
}

func joinRulePath(base, name string) string {
	if base == "" {
		return name
	}
	return base + "/" + name
}

func ruleHarnessPath(folder harness.Folder, rel string) string {
	return string(harness.ResolveResource(folder, harness.RelativePath(rel)))
}

func isReservedRuleFile(name string) bool {
	return name == harness.IndexFileName || name == harness.LogFileName
}
