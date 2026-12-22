package source

import (
	"errors"
	"io/fs"

	"github.com/soulcodex/chameleon/internal/application/change"
)

var (
	// ErrPathEscape reports a confined read path that escapes its selected root.
	ErrPathEscape = errors.New("selected path escapes its root")
	// ErrNotFound reports an absent confined path.
	ErrNotFound = errors.New("selected path not found")
	// ErrNotRegular reports a selected path that is not a regular file.
	ErrNotRegular = errors.New("selected path is not a regular file")
	// ErrNotDirectory reports a selected path that is not a directory.
	ErrNotDirectory = errors.New("selected path is not a directory")
)

// FileInfo describes one confined selected-root entry without exposing host metadata.
type FileInfo struct {
	Exists    bool
	IsDir     bool
	IsRegular bool
	IsSymlink bool
	Mode      fs.FileMode
}

// RootReader reads one confined selected root without writing or following symbolic links.
type RootReader interface {
	ReadDir(rel string) ([]string, error)
	Lstat(rel string) (FileInfo, error)
	Stat(rel string) (FileInfo, error)
	Readlink(rel string) (string, error)
	ReadFile(rel string) ([]byte, error)
	Close() error
}

// TargetRootState classifies a selected target root and any finite missing directory chain.
type TargetRootState struct {
	Path               string
	Exists             bool
	Directory          bool
	Symlink            bool
	ParentConflict     bool
	MissingDirectories []string
}

// ConfinedPathRead reports one generic confined path read and its missing directory chain.
type ConfinedPathRead struct {
	Snapshot           change.Snapshot
	MissingDirectories []string
	InvalidPath        bool
}
