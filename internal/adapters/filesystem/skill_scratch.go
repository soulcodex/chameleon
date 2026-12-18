package filesystem

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	scratchDirPattern     = "chameleon-skills-*"
	scratchFilePattern    = "blob-*"
	messageScratchInside  = "acquisition scratch must be outside the selected harness root"
	messageReadScratch    = "read skill acquisition scratch payload"
	scratchDirPermission  = os.FileMode(0o700)
	scratchFilePermission = os.FileMode(0o600)
)

var errScratchLimit = errors.New("skill scratch file limit exceeded")

type skillScratch struct {
	dir string
}

type limitedScratchFile struct {
	file    *os.File
	limit   int64
	written int64
}

// CreateScratch creates one private outside-root operation scratch directory.
func (m *Mutator) CreateScratch(ctx context.Context, root string) (skillapp.Scratch, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	rootPath, err := normalizedPath(root)
	if err != nil {
		return nil, safeError("normalize harness root", err)
	}
	tempPath, err := normalizedPath(os.TempDir())
	if err != nil {
		return nil, safeError("normalize temporary directory", err)
	}
	if pathWithin(rootPath, tempPath) {
		return nil, errors.New(messageScratchInside)
	}
	dir, err := os.MkdirTemp(tempPath, scratchDirPattern)
	if err != nil {
		return nil, safeError("create acquisition scratch", err)
	}
	if err := os.Chmod(dir, scratchDirPermission); err != nil {
		_ = os.RemoveAll(dir)
		return nil, safeError("protect acquisition scratch", err)
	}
	return &skillScratch{dir: dir}, nil
}

func normalizedPath(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(filepath.Clean(absolute))
}

func pathWithin(root, candidate string) bool {
	rel, err := filepath.Rel(root, candidate)
	if err != nil || rel == "." {
		return err == nil
	}
	return !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && rel != ".."
}

func (s *skillScratch) CreateWriter(limit int64) (string, io.WriteCloser, error) {
	if limit < 0 {
		return "", nil, errScratchLimit
	}
	file, err := os.CreateTemp(s.dir, scratchFilePattern)
	if err != nil {
		return "", nil, safeError("create acquisition scratch file", err)
	}
	if err := file.Chmod(scratchFilePermission); err != nil {
		name := file.Name()
		_ = file.Close()
		_ = os.Remove(name)
		return "", nil, safeError("protect acquisition scratch file", err)
	}
	return filepath.Base(file.Name()), &limitedScratchFile{file: file, limit: limit}, nil
}

func (w *limitedScratchFile) Write(data []byte) (int, error) {
	if int64(len(data)) > w.limit-w.written {
		return 0, errScratchLimit
	}
	written, err := w.file.Write(data)
	w.written += int64(written)
	return written, err
}

func (w *limitedScratchFile) Close() error {
	return w.file.Close()
}

func (s *skillScratch) Inspect(ctx context.Context, request skillapp.PayloadInspectRequest) (skillapp.PayloadInspection, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.PayloadInspection{}, err
	}
	root, err := os.OpenRoot(s.dir)
	if err != nil {
		return skillapp.PayloadInspection{}, safeError(messageReadScratch, err)
	}
	defer func() { _ = root.Close() }()
	files, err := loadScratchFiles(ctx, root, request)
	if err != nil {
		return skillapp.PayloadInspection{}, err
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	pathFindings, pathValid := validatePayloadPaths(files, request.HarnessBase)
	content, err := inspectPayloadContent(files, request.HarnessBase, request.Policy, pathValid, pathFindings)
	if err != nil {
		return skillapp.PayloadInspection{}, safeError("hash skill payload", err)
	}
	findings := append(pathFindings, content.Findings...)
	return skillapp.PayloadInspection{
		Digest:          content.Digest,
		DigestAvailable: content.DigestAvailable && pathValid,
		Files:           files,
		Findings:        findings,
	}, nil
}

func (s *skillScratch) Cleanup() error {
	if s == nil || s.dir == "" {
		return nil
	}
	return os.RemoveAll(s.dir)
}

func loadScratchFiles(ctx context.Context, root *os.Root, request skillapp.PayloadInspectRequest) ([]skilldomain.PayloadFile, error) {
	files := make([]skilldomain.PayloadFile, 0, len(request.Files))
	for _, record := range request.Files {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if record.ScratchName == "" || filepath.Base(record.ScratchName) != record.ScratchName || record.ScratchName == "." {
			return nil, safeError(messageReadScratch, nil)
		}
		info, err := root.Lstat(record.ScratchName)
		if err != nil || !info.Mode().IsRegular() {
			return nil, safeError(messageReadScratch, err)
		}
		file, err := root.Open(record.ScratchName)
		if err != nil {
			return nil, safeError(messageReadScratch, err)
		}
		data, readErr := io.ReadAll(file)
		closeErr := file.Close()
		if readErr != nil || closeErr != nil || int64(len(data)) != record.Size {
			return nil, safeError(messageReadScratch, readErr)
		}
		files = append(files, skilldomain.PayloadFile{
			Path:       record.Path,
			Content:    data,
			Executable: record.Executable,
		})
	}
	return files, nil
}
