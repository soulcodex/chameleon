package filesystem

import (
	"crypto/rand"
	"encoding/hex"
	"os"
	"path"

	"github.com/soulcodex/chameleon/internal/application/change"
)

func applySymlink(root *os.Root, action change.Action) error {
	if action.Path == "" || action.Target == "" || len(action.Data) != 0 {
		return errPlanShape
	}
	if err := validateSymlinkPreimage(action.Expected); err != nil {
		return err
	}
	tempRel, err := createTempSymlink(root, action.Path, action.Target)
	if err != nil {
		return err
	}
	cleanupTemp := true
	defer func() {
		if cleanupTemp {
			_ = root.Remove(tempRel)
		}
	}()
	if err := verifyFinalTarget(root, action); err != nil {
		return err
	}
	if err := root.Rename(tempRel, action.Path); err != nil {
		return safeError("replace planned symlink", err)
	}
	cleanupTemp = false
	return nil
}

func validateSymlinkPreimage(expected change.Snapshot) error {
	if !expected.Exists {
		if expected.Regular || expected.Symlink || expected.LinkTarget != "" ||
			expected.Mode != 0 || len(expected.Data) != 0 {
			return errPlanShape
		}
		return nil
	}
	if expected.Regular && expected.Symlink || !expected.Regular && !expected.Symlink {
		return errPlanShape
	}
	if expected.Symlink && expected.LinkTarget == "" {
		return errPlanShape
	}
	if expected.Regular && expected.LinkTarget != "" {
		return errPlanShape
	}
	return nil
}

func createTempSymlink(root *os.Root, targetPath, linkTarget string) (string, error) {
	random := make([]byte, tempRandomBytes)
	if _, err := rand.Read(random); err != nil {
		return "", safeError("prepare temporary symlink", err)
	}
	tempRel := path.Join(path.Dir(targetPath), tempPrefix+hex.EncodeToString(random))
	if err := root.Symlink(linkTarget, tempRel); err != nil {
		return "", safeError("create temporary symlink", err)
	}
	return tempRel, nil
}
