package filesystem

import (
	"errors"
	"io/fs"
	"os"
	"sort"
	"syscall"

	"github.com/soulcodex/chameleon/internal/application/source"
)

type confinedRootReader struct {
	root *os.Root
}

func (r *confinedRootReader) Close() error {
	return r.root.Close()
}

func (r *confinedRootReader) ReadDir(rel string) ([]string, error) {
	directory, err := r.root.Open(directoryOpenPath(rel))
	if err != nil {
		return nil, r.mapError(err, "open selected target directory")
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return nil, r.mapError(readErr, "list selected target directory")
	}
	if closeErr != nil {
		return nil, safeError("close selected target directory", closeErr)
	}
	sort.Strings(names)
	return names, nil
}

func (r *confinedRootReader) Lstat(rel string) (source.FileInfo, error) {
	info, err := r.root.Lstat(directoryOpenPath(rel))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return source.FileInfo{}, nil
		}
		return source.FileInfo{}, r.mapError(err, "inspect selected target path")
	}
	return fileInfoFromOS(info), nil
}

func (r *confinedRootReader) Stat(rel string) (source.FileInfo, error) {
	info, err := r.root.Lstat(directoryOpenPath(rel))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) || errors.Is(err, syscall.ENOTDIR) {
			return source.FileInfo{}, nil
		}
		return source.FileInfo{}, r.mapError(err, "inspect selected target entry")
	}
	return fileInfoFromOS(info), nil
}

func (r *confinedRootReader) Readlink(rel string) (string, error) {
	target, err := r.root.Readlink(directoryOpenPath(rel))
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "", source.ErrNotFound
		}
		if errors.Is(err, syscall.ENOTDIR) {
			return "", source.ErrNotDirectory
		}
		if isPathEscape(err) || errors.Is(err, syscall.ELOOP) {
			return "", source.ErrPathEscape
		}
		return "", safeError("read selected target link", err)
	}
	return target, nil
}

func (r *confinedRootReader) ReadFile(rel string) ([]byte, error) {
	data, outcome, err := readContained(r.root, rel)
	if err != nil {
		return nil, err
	}
	switch outcome {
	case outcomeOK:
		return data, nil
	case outcomeMissing:
		return nil, source.ErrNotFound
	case outcomeNotRegular:
		return nil, source.ErrNotRegular
	case outcomeEscape, outcomeInvalidLink:
		return nil, source.ErrPathEscape
	default:
		return nil, safeError("read selected target file", nil)
	}
}

func (r *confinedRootReader) mapError(err error, message string) error {
	if isPathEscape(err) || errors.Is(err, syscall.ELOOP) {
		return source.ErrPathEscape
	}
	if errors.Is(err, fs.ErrNotExist) {
		return source.ErrNotFound
	}
	if errors.Is(err, syscall.ENOTDIR) {
		return source.ErrNotDirectory
	}
	return safeError(message, err)
}

func fileInfoFromOS(info fs.FileInfo) source.FileInfo {
	return source.FileInfo{
		Exists:    true,
		IsDir:     info.IsDir(),
		IsRegular: info.Mode().IsRegular(),
		IsSymlink: info.Mode()&os.ModeSymlink != 0,
		Mode:      info.Mode().Perm(),
	}
}
