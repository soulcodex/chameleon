package filesystem

import (
	"context"
	"os"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/adapters/markdown"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func scanCategorySources(ctx context.Context, categoryRoot *os.Root, state categoryState, folder harness.Folder, prefix harness.RelativePath, policy categoryPathPolicy) (source.ScanSnapshot, error) {
	scan := source.ScanSnapshot{
		Sources:  make([]source.ScannedSource, 0),
		Findings: make([]diagnostic.Diagnostic, 0),
	}
	if state == categoryInvalid || state == categoryAbsent {
		return scan, nil
	}
	startRel := ""
	if prefix != "" {
		current := ""
		for _, segment := range strings.Split(string(prefix), "/") {
			if err := ctx.Err(); err != nil {
				return scan, err
			}
			next := joinCategoryPath(current, segment)
			harnessDir := categoryHarnessPath(folder, next)
			info, err := categoryRoot.Lstat(next)
			if err != nil {
				outcome, safe := classifyPathError(err, "inspect source selection")
				if outcome == outcomeFatal {
					return scan, safe
				}
				if outcome == outcomeMissing {
					return scan, nil
				}
				if err := recordOutcomeFinding(&scan.Findings, outcome, harnessDir, nil); err != nil {
					return scan, err
				}
				return scan, nil
			}
			if info.Mode()&os.ModeSymlink != 0 {
				if err := categorySelectionSymlink(categoryRoot, next, harnessDir, policy, &scan.Findings); err != nil {
					return scan, err
				}
				return scan, nil
			}
			if !info.IsDir() {
				scan.Findings = append(scan.Findings, diagnostic.NewError(
					codePathDirectory, harnessDir, diagnostic.Position{}, policy.directoryMessage, policy.directoryFix,
				))
				return scan, nil
			}
			current = next
		}
		startRel = string(prefix)
	}
	walker := categoryScanWalker{ctx: ctx, root: categoryRoot, folder: folder, policy: policy, scan: &scan}
	if err := walker.walk(startRel); err != nil {
		return scan, err
	}
	sort.Slice(scan.Sources, func(i, j int) bool { return scan.Sources[i].Path < scan.Sources[j].Path })
	return scan, nil
}

func categorySelectionSymlink(categoryRoot *os.Root, rel, harnessPath string, policy categoryPathPolicy, findings *[]diagnostic.Diagnostic) error {
	_, outcome, err := statContained(categoryRoot, rel)
	if err != nil {
		return err
	}
	if outcome == outcomeOK {
		*findings = append(*findings, diagnostic.NewError(
			codePathSymlink, harnessPath, diagnostic.Position{}, policy.symlinkMessage, fixPathSymlink,
		))
		return nil
	}
	return recordOutcomeFinding(findings, outcome, harnessPath, nil)
}

type categoryScanWalker struct {
	ctx    context.Context
	root   *os.Root
	folder harness.Folder
	policy categoryPathPolicy
	scan   *source.ScanSnapshot
}

func (w *categoryScanWalker) walk(relDir string) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	directory, err := w.root.Open(directoryOpenPath(relDir))
	if err != nil {
		return safeError("open category directory", err)
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return safeError("list category directory", readErr)
	}
	if closeErr != nil {
		return safeError("close category directory", closeErr)
	}
	sort.Strings(names)
	for _, name := range names {
		if strings.HasPrefix(name, ".") {
			continue
		}
		if err := w.ctx.Err(); err != nil {
			return err
		}
		childRel := joinCategoryPath(relDir, name)
		harnessPath := categoryHarnessPath(w.folder, childRel)
		info, err := w.root.Lstat(childRel)
		if err != nil {
			outcome, safe := classifyPathError(err, "inspect scanned source")
			if outcome == outcomeFatal {
				return safe
			}
			if err := recordOutcomeFinding(&w.scan.Findings, outcome, harnessPath, nil); err != nil {
				return err
			}
			continue
		}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			if err := w.walkSymlink(childRel, name, harnessPath); err != nil {
				return err
			}
		case info.IsDir():
			if err := w.walk(childRel); err != nil {
				return err
			}
		case info.Mode().IsRegular():
			if isCategoryMarkdown(name) {
				if err := w.addSource(childRel, harnessPath); err != nil {
					return err
				}
			}
		default:
			if isCategoryMarkdown(name) {
				w.scan.Findings = append(w.scan.Findings, diagnostic.NewError(
					codeResourceType, harnessPath, diagnostic.Position{}, messageNotRegular, fixNotRegular,
				))
			}
		}
	}
	return nil
}

func (w *categoryScanWalker) walkSymlink(rel, name, harnessPath string) error {
	info, outcome, err := statContained(w.root, rel)
	if err != nil {
		return err
	}
	switch outcome {
	case outcomeEscape, outcomeInvalidLink:
		return recordOutcomeFinding(&w.scan.Findings, outcome, harnessPath, nil)
	case outcomeMissing:
		if isCategoryMarkdown(name) {
			return recordOutcomeFinding(&w.scan.Findings, outcome, harnessPath, nil)
		}
		return nil
	case outcomeOK:
	default:
		return recordOutcomeFinding(&w.scan.Findings, outcome, harnessPath, nil)
	}
	if info.IsDir() {
		return nil
	}
	if info.Mode().IsRegular() && isCategoryMarkdown(name) {
		return w.addSource(rel, harnessPath)
	}
	if isCategoryMarkdown(name) {
		w.scan.Findings = append(w.scan.Findings, diagnostic.NewError(
			codeResourceType, harnessPath, diagnostic.Position{}, messageNotRegular, fixNotRegular,
		))
	}
	return nil
}

func (w *categoryScanWalker) addSource(rel, harnessPath string) error {
	data, outcome, err := readContained(w.root, rel)
	if err != nil {
		return err
	}
	if outcome != outcomeOK {
		return recordOutcomeFinding(&w.scan.Findings, outcome, harnessPath, nil)
	}
	document, findings := markdown.Parse(data, harnessPath)
	w.scan.Sources = append(w.scan.Sources, source.ScannedSource{
		Path:     harness.RelativePath(rel),
		Document: document,
		Raw:      data,
		Findings: findings,
	})
	return nil
}

func isCategoryMarkdown(name string) bool {
	return strings.HasSuffix(name, markdownExtension) && !isReservedMarkdownFile(name)
}
