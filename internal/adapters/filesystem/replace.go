package filesystem

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"path"

	"github.com/soulcodex/chameleon/internal/application/change"
)

const (
	tempPrefix      = ".chameleon-tmp-"
	tempRandomBytes = 8
	tempOpenFlags   = os.O_WRONLY | os.O_CREATE | os.O_EXCL
	tempOpenMode    = 0o600
)

func replaceFile(root *os.Root, action change.Action) error {
	mode, err := desiredFileMode(action)
	if err != nil {
		return err
	}
	tempRel, file, err := openTemp(root, action.Path)
	if err != nil {
		return err
	}
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = root.Remove(tempRel)
		}
	}()
	if err := file.Chmod(mode); err != nil {
		_ = file.Close()
		return safeError("set replacement permissions", err)
	}
	if _, err := file.Write(action.Data); err != nil {
		_ = file.Close()
		return safeError("write replacement", err)
	}
	if err := file.Sync(); err != nil {
		_ = file.Close()
		return safeError("sync replacement", err)
	}
	if err := file.Close(); err != nil {
		return safeError("close replacement", err)
	}
	if err := verifyFinalTarget(root, action); err != nil {
		return err
	}
	if err := root.Rename(tempRel, action.Path); err != nil {
		return safeError("replace planned file", err)
	}
	cleanupTemp = false
	return nil
}

func desiredFileMode(action change.Action) (os.FileMode, error) {
	if action.Mode != 0 {
		if !change.ValidDesiredMode(action.Mode) {
			return 0, errInvalidFileMode
		}
		return action.Mode.Perm(), nil
	}
	if action.Kind == change.Replace {
		return action.Expected.Mode.Perm(), nil
	}
	return os.FileMode(defaultFileMode), nil
}

func openTemp(root *os.Root, targetPath string) (string, *os.File, error) {
	random := make([]byte, tempRandomBytes)
	if _, err := rand.Read(random); err != nil {
		return "", nil, safeError("prepare temporary file", err)
	}
	tempRel := path.Join(path.Dir(targetPath), tempPrefix+hex.EncodeToString(random))
	file, err := root.OpenFile(tempRel, tempOpenFlags, tempOpenMode)
	if err != nil {
		return "", nil, safeError("create temporary file", err)
	}
	return tempRel, file, nil
}

func verifyFinalTarget(root *os.Root, action change.Action) error {
	info, err := root.Lstat(action.Path)
	if action.Kind == change.Create {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return safeError("verify planned target", err)
		}
		return errSnapshotChange
	}
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return errSnapshotChange
		}
		return safeError("verify planned target", err)
	}
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Mode().Perm() != action.Expected.Mode.Perm() {
		return errSnapshotChange
	}
	return nil
}
