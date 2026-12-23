package filesystem

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

type importWalker struct {
	ctx          context.Context
	root         *os.Root
	harnessBase  string
	policy       harness.MarkdownPolicy
	maxBytes     int64
	maxFiles     int
	maxDepth     int
	bytes        int64
	filesRead    int
	files        []skilldomain.PayloadFile
	findings     []diagnostic.Diagnostic
	pathInvalid  bool
	limitReached bool
}

var errImportRequest = errors.New("skill import inspection request is invalid")

// InspectImport reads one explicit external directory as a bounded read-only root.
func (m *Mutator) InspectImport(ctx context.Context, request skillapp.ImportInspectRequest) (skillapp.ImportInspection, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.ImportInspection{}, err
	}
	if request.Path == "" || request.HarnessBase == "" || request.MaxBytes <= 0 || request.MaxFiles <= 0 || request.MaxDepth <= 0 {
		return skillapp.ImportInspection{}, errImportRequest
	}
	path := request.Path
	if !filepath.IsAbs(path) {
		path = filepath.Join(m.cwd, path)
	}
	path = filepath.Clean(path)
	info, err := os.Lstat(path)
	if err != nil {
		return skillapp.ImportInspection{}, safeError("inspect skill import source", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return skillapp.ImportInspection{}, errors.New("skill import source must be a real existing directory")
	}
	root, err := os.OpenRoot(path)
	if err != nil {
		return skillapp.ImportInspection{}, safeError("open skill import source", err)
	}
	defer func() { _ = root.Close() }()
	walker := &importWalker{
		ctx:         ctx,
		root:        root,
		harnessBase: request.HarnessBase,
		policy:      request.Policy,
		maxBytes:    request.MaxBytes,
		maxFiles:    request.MaxFiles,
		maxDepth:    request.MaxDepth,
		files:       make([]skilldomain.PayloadFile, 0),
		findings:    make([]diagnostic.Diagnostic, 0),
	}
	if err := walker.walkDir(""); err != nil {
		return skillapp.ImportInspection{}, err
	}
	sort.Slice(walker.files, func(i, j int) bool { return walker.files[i].Path < walker.files[j].Path })
	pathFindings, pathValid := validatePayloadPaths(walker.files, request.HarnessBase)
	findings := append(walker.findings, pathFindings...)
	digestAllowed := pathValid && !walker.pathInvalid && !walker.limitReached
	content, err := inspectPayloadContent(walker.files, request.HarnessBase, request.Policy, digestAllowed, findings)
	if err != nil {
		return skillapp.ImportInspection{}, safeError("hash imported skill payload", err)
	}
	findings = append(findings, content.Findings...)
	return skillapp.ImportInspection{
		Files:           walker.files,
		Digest:          content.Digest,
		DigestAvailable: content.DigestAvailable && digestAllowed,
		Findings:        findings,
		LimitExceeded:   walker.limitReached,
	}, nil
}

func (w *importWalker) walkDir(rel string) error {
	if err := w.ctx.Err(); err != nil {
		return err
	}
	directory, err := w.root.Open(directoryOpenPath(rel))
	if err != nil {
		return safeError("open skill import directory", err)
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return safeError("list skill import directory", readErr)
	}
	if closeErr != nil {
		return safeError("close skill import directory", closeErr)
	}
	sort.Strings(names)
	for _, name := range names {
		if w.limitReached {
			return nil
		}
		if err := w.ctx.Err(); err != nil {
			return err
		}
		if err := w.visit(rel, name); err != nil {
			return err
		}
	}
	return nil
}

func (w *importWalker) visit(parent, name string) error {
	if !skilldomain.ValidResourcePath(name) {
		w.findings = append(w.findings, diagnostic.NewError(
			codeSkillResourcePath, w.harnessPath(parent), diagnostic.Position{}, messageSkillResourcePath, fixSkillPayload,
		))
		w.pathInvalid = true
		return nil
	}
	childRel := joinCategoryPath(parent, name)
	if strings.Count(childRel, "/")+1 > w.maxDepth {
		w.limitReached = true
		return nil
	}
	harnessPath := w.harnessPath(childRel)
	info, err := w.root.Lstat(childRel)
	if err != nil {
		outcome, safe := classifyPathError(err, "inspect skill import resource")
		if outcome == outcomeFatal {
			return safe
		}
		appendOutcomeFinding(&w.findings, outcome, harnessPath)
		w.pathInvalid = true
		return nil
	}
	return w.scanEntry(childRel, harnessPath, info)
}

func (w *importWalker) scanEntry(childRel, harnessPath string, info fs.FileInfo) error {
	if info.Mode()&os.ModeSymlink == 0 {
		if info.IsDir() {
			return w.walkDir(childRel)
		}
		if info.Mode().IsRegular() {
			return w.addRegular(childRel, harnessPath, info.Mode().Perm()&executableMask != 0, info.Size())
		}
		w.addSpecial(harnessPath)
		return nil
	}
	target, outcome, err := statContained(w.root, childRel)
	if err != nil {
		return err
	}
	if outcome != outcomeOK {
		appendOutcomeFinding(&w.findings, outcome, harnessPath)
		w.pathInvalid = true
		return nil
	}
	if target.IsDir() {
		w.findings = append(w.findings, diagnostic.NewError(
			codeSkillDirectoryLink, harnessPath, diagnostic.Position{}, messageSkillDirectoryLink, fixSkillPayload,
		))
		w.pathInvalid = true
		return nil
	}
	if !target.Mode().IsRegular() {
		w.addSpecial(harnessPath)
		return nil
	}
	return w.addRegular(childRel, harnessPath, target.Mode().Perm()&executableMask != 0, target.Size())
}

func (w *importWalker) addRegular(childRel, harnessPath string, executable bool, size int64) error {
	if w.filesRead+1 > w.maxFiles || size < 0 || size > w.maxBytes-w.bytes {
		w.limitReached = true
		return nil
	}
	data, outcome, tooLarge, err := readImportContained(w.root, childRel, w.maxBytes-w.bytes)
	if err != nil {
		return err
	}
	if tooLarge {
		w.limitReached = true
		return nil
	}
	if outcome != outcomeOK {
		appendOutcomeFinding(&w.findings, outcome, harnessPath)
		w.pathInvalid = true
		return nil
	}
	if w.bytes+int64(len(data)) > w.maxBytes {
		w.limitReached = true
		return nil
	}
	w.bytes += int64(len(data))
	w.filesRead++
	w.files = append(w.files, skilldomain.PayloadFile{
		Path:       childRel,
		Content:    data,
		Executable: executable,
	})
	return nil
}

func (w *importWalker) addSpecial(harnessPath string) {
	w.findings = append(w.findings, diagnostic.NewError(
		codeSkillResourceSpecial, harnessPath, diagnostic.Position{}, messageSkillResourceSpecial, fixSkillPayload,
	))
	w.pathInvalid = true
}

func (w *importWalker) harnessPath(rel string) string {
	if rel == "" {
		return w.harnessBase
	}
	return w.harnessBase + "/" + rel
}

func readImportContained(root *os.Root, rel string, limit int64) ([]byte, pathOutcome, bool, error) {
	info, outcome, err := statContained(root, rel)
	if outcome != outcomeOK {
		return nil, outcome, false, err
	}
	if !info.Mode().IsRegular() {
		return nil, outcomeNotRegular, false, nil
	}
	if info.Size() > limit {
		return nil, outcomeOK, true, nil
	}
	file, err := root.Open(rel)
	if err != nil {
		outcome, safe := classifyPathError(err, "open imported skill resource")
		return nil, outcome, false, safe
	}
	opened, err := file.Stat()
	if err != nil {
		_ = file.Close()
		return nil, outcomeFatal, false, safeError("inspect imported skill resource", err)
	}
	if !opened.Mode().IsRegular() {
		_ = file.Close()
		return nil, outcomeNotRegular, false, nil
	}
	data, readErr := io.ReadAll(io.LimitReader(file, limit+1))
	closeErr := file.Close()
	if readErr != nil {
		return nil, outcomeFatal, false, safeError("read imported skill resource", readErr)
	}
	if closeErr != nil {
		return nil, outcomeFatal, false, safeError("close imported skill resource", closeErr)
	}
	if int64(len(data)) > limit {
		return nil, outcomeOK, true, nil
	}
	return data, outcomeOK, false, nil
}
