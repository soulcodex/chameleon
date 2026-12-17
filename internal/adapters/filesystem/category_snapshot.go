package filesystem

import (
	"context"
	"os"

	manifestadapter "github.com/soulcodex/chameleon/internal/adapters/manifest"
	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/adapters/schema"
	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

type categorySnapshotLoader struct {
	ctx       context.Context
	root      *os.Root
	validator *schema.Validator
	findings  []diagnostic.Diagnostic
	result    source.Snapshot
}

func loadCategorySnapshot(ctx context.Context, root *os.Root, rootPath string, validator *schema.Validator, request source.LoadRequest) (source.Snapshot, error) {
	loader := &categorySnapshotLoader{
		ctx:       ctx,
		root:      root,
		validator: validator,
		findings:  make([]diagnostic.Diagnostic, 0),
		result: source.Snapshot{
			Root:    rootPath,
			Entries: make([]source.EntrySnapshot, 0),
			Scan:    source.ScanSnapshot{Sources: make([]source.ScannedSource, 0), Findings: make([]diagnostic.Diagnostic, 0)},
		},
	}
	if err := loader.loadManifest(); err != nil {
		return source.Snapshot{}, err
	}
	if loader.result.ManifestValid {
		if err := loader.loadCategory(request); err != nil {
			return source.Snapshot{}, err
		}
	}
	loader.result.Findings = append(loader.result.Findings, loader.findings...)
	return loader.result, nil
}

func (l *categorySnapshotLoader) loadManifest() error {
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
			appendOutcomeFinding(&l.findings, outcome, manifestName)
			return nil
		}
	}
	domainManifest, findings, err := manifestadapter.ParseManifest(data, manifestName, l.validator)
	if err != nil {
		return safeError(messageValidateManifest, err)
	}
	l.findings = append(l.findings, findings...)
	if diagnostic.HasErrors(findings) {
		return nil
	}
	l.result.Manifest = domainManifest
	l.result.ManifestValid = true
	return nil
}

func (l *categorySnapshotLoader) loadCategory(request source.LoadRequest) error {
	location, ok := request.Category.Location(l.result.Manifest)
	if !ok {
		return errUnsupportedCategory
	}
	policy, err := pathPolicyFor(request.Category)
	if err != nil {
		return err
	}
	categoryRoot, state, findings, err := openCategory(l.root, location.Folder)
	if err != nil {
		return err
	}
	l.findings = append(l.findings, findings...)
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
		entrySnapshot, err := readCategoryEntry(l.ctx, categoryRoot, state, location.Folder, entry)
		if err != nil {
			return err
		}
		l.result.Entries = append(l.result.Entries, entrySnapshot)
	}
	if request.InspectTarget {
		target, err := inspectCategoryTarget(l.ctx, categoryRoot, state, location.Folder, request.Target, policy)
		if err != nil {
			return err
		}
		l.result.Target = target
	}
	if request.Scan {
		scan, err := scanCategorySources(l.ctx, categoryRoot, state, location.Folder, request.ScanPrefix, policy)
		if err != nil {
			return err
		}
		l.result.Scan = scan
	}
	return nil
}

func readCategoryEntry(ctx context.Context, categoryRoot *os.Root, state categoryState, folder harness.Folder, entry harness.RelativePath) (source.EntrySnapshot, error) {
	harnessPath := string(harness.ResolveResource(folder, entry))
	snapshot := source.EntrySnapshot{Path: entry, Status: source.StatusMissing}
	if state == categoryAbsent {
		appendOutcomeFinding(&snapshot.Findings, outcomeMissing, harnessPath)
		return snapshot, nil
	}
	if err := ctx.Err(); err != nil {
		return source.EntrySnapshot{}, err
	}
	info, err := categoryRoot.Lstat(string(entry))
	if err != nil {
		outcome, safe := classifyPathError(err, "inspect source")
		if outcome == outcomeFatal {
			return source.EntrySnapshot{}, safe
		}
		snapshot.Status = statusForOutcome(outcome)
		appendOutcomeFinding(&snapshot.Findings, outcome, harnessPath)
		return snapshot, nil
	}
	if info.Mode()&os.ModeSymlink == 0 && !info.Mode().IsRegular() {
		snapshot.Status = source.StatusNotRegular
		snapshot.Snapshot = change.Snapshot{Exists: true, Regular: false}
		appendOutcomeFinding(&snapshot.Findings, outcomeNotRegular, harnessPath)
		return snapshot, nil
	}
	if info.Mode()&os.ModeSymlink == 0 {
		snapshot.Snapshot = change.Snapshot{Exists: true, Regular: true, Mode: info.Mode().Perm()}
	}
	data, outcome, err := readContained(categoryRoot, string(entry))
	if err != nil {
		return source.EntrySnapshot{}, err
	}
	if outcome != outcomeOK {
		snapshot.Status = statusForOutcome(outcome)
		appendOutcomeFinding(&snapshot.Findings, outcome, harnessPath)
		return snapshot, nil
	}
	if info.Mode()&os.ModeSymlink == 0 {
		snapshot.Snapshot.Data = data
	}
	document, findings := markdown.Parse(data, harnessPath)
	snapshot.Status = source.StatusPresent
	snapshot.Raw = data
	snapshot.Document = document
	snapshot.Findings = append(snapshot.Findings, findings...)
	return snapshot, nil
}

func statusForOutcome(outcome pathOutcome) source.Status {
	switch outcome {
	case outcomeMissing:
		return source.StatusMissing
	case outcomeEscape, outcomeInvalidLink:
		return source.StatusEscape
	case outcomeNotRegular:
		return source.StatusNotRegular
	default:
		return source.StatusNotRegular
	}
}
