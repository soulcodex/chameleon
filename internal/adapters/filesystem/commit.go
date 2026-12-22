package filesystem

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"github.com/soulcodex/chameleon/internal/application/change"
)

const lockFlags = unix.LOCK_EX | unix.LOCK_NB

var (
	errRootAppeared         = errors.New("harness root appeared before exclusive creation")
	errSnapshotChange       = errors.New("planned target changed before commit")
	errPlanShape            = errors.New("invalid mutation plan")
	errInvalidFileMode      = errors.New("desired file mode must be 0644 or 0755")
	errInvalidDirectoryMode = errors.New("desired directory mode must be 0700 or 0755")
)

// Commit locks an existing or exclusively created root and applies the bounded plan.
func (m *Mutator) Commit(ctx context.Context, rootPath string, plan change.Plan) (change.Outcome, error) {
	outcome := change.Outcome{
		Committed: make([]change.Summary, 0),
		Failed:    make([]change.Summary, 0),
		Remaining: make([]change.Summary, 0),
	}
	actions := plan.Actions
	start := 0
	if plan.RootCreate {
		if len(actions) == 0 || actions[0].Kind != change.Directory || actions[0].Path != change.RootPath {
			return outcome, errPlanShape
		}
		if err := createRootExclusive(rootPath); err != nil {
			outcome.Failed = append(outcome.Failed, actions[0].Summarize())
			outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[1:])...)
			return outcome, err
		}
		outcome.Committed = append(outcome.Committed, actions[0].Summarize())
		start = 1
	}
	if err := validateExistingRoot(rootPath); err != nil {
		outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[start:])...)
		return outcome, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[start:])...)
		return outcome, safeError(messageOpenHarnessRoot, err)
	}
	defer func() { _ = root.Close() }()
	lockFile, err := acquireRootLock(root)
	if err != nil {
		outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[start:])...)
		return outcome, err
	}
	defer func() { _ = lockFile.Close() }()
	if err := commitActionSequence(ctx, func(change.Action) *os.Root { return root }, actions, start, &outcome); err != nil {
		return outcome, err
	}
	return outcome, nil
}

type actionRootResolver func(change.Action) *os.Root

func commitActionSequence(
	ctx context.Context,
	rootFor actionRootResolver,
	actions []change.Action,
	start int,
	outcome *change.Outcome,
) error {
	if err := precommitSnapshots(ctx, rootFor, actions, start, outcome); err != nil {
		return err
	}
	for index := start; index < len(actions); index++ {
		if err := ctx.Err(); err != nil {
			outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[index:])...)
			return err
		}
		action := actions[index]
		root := rootFor(action)
		if err := verifySnapshot(root, action); err != nil {
			outcome.Failed = append(outcome.Failed, action.Summarize())
			outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[index+1:])...)
			return err
		}
		if err := applyAction(root, action); err != nil {
			outcome.Failed = append(outcome.Failed, action.Summarize())
			outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[index+1:])...)
			return err
		}
		outcome.Committed = append(outcome.Committed, action.Summarize())
	}
	return nil
}

func precommitSnapshots(
	ctx context.Context,
	rootFor actionRootResolver,
	actions []change.Action,
	start int,
	outcome *change.Outcome,
) error {
	for index := start; index < len(actions); index++ {
		if err := ctx.Err(); err != nil {
			outcome.Remaining = append(outcome.Remaining, change.Summarize(actions[start:])...)
			return err
		}
		if err := verifySnapshot(rootFor(actions[index]), actions[index]); err != nil {
			outcome.Failed = append(outcome.Failed, actions[index].Summarize())
			for other := start; other < len(actions); other++ {
				if other != index {
					outcome.Remaining = append(outcome.Remaining, actions[other].Summarize())
				}
			}
			return err
		}
	}
	return nil
}

func createRootExclusive(rootPath string) error {
	parent := filepath.Dir(rootPath)
	parentInfo, err := os.Lstat(parent)
	if err != nil || parentInfo.Mode()&os.ModeSymlink != 0 || !parentInfo.IsDir() {
		return errRootParent
	}
	if _, err := os.Lstat(rootPath); err == nil {
		return errRootAppeared
	} else if !errors.Is(err, fs.ErrNotExist) {
		return safeError("inspect harness root", err)
	}
	if err := os.Mkdir(rootPath, directoryMode); err != nil {
		return safeError("create harness root", err)
	}
	return nil
}

func validateExistingRoot(rootPath string) error {
	info, err := os.Lstat(rootPath)
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return errRootNotDirectory
	}
	return nil
}

func acquireRootLock(root *os.Root) (*os.File, error) {
	file, err := root.Open(".")
	if err != nil {
		return nil, safeError("open harness root for lock", err)
	}
	conn, err := file.SyscallConn()
	if err != nil {
		_ = file.Close()
		return nil, safeError("prepare harness root lock", err)
	}
	var lockErr error
	controlErr := conn.Control(func(fd uintptr) {
		if err := unix.Flock(int(fd), lockFlags); err != nil {
			lockErr = err
		}
	})
	if controlErr != nil {
		_ = file.Close()
		return nil, safeError("acquire harness root lock", controlErr)
	}
	if lockErr != nil {
		_ = file.Close()
		return nil, safeError("acquire harness root lock", lockErr)
	}
	return file, nil
}

func verifySnapshot(root *os.Root, action change.Action) error {
	if action.Kind == change.Rename {
		return verifyRenameSnapshot(root, action)
	}
	current, err := readMutationSnapshot(root, action.Path)
	if err != nil {
		return err
	}
	if !snapshotsEqual(current, action.Expected) {
		return errSnapshotChange
	}
	return nil
}

func applyAction(root *os.Root, action change.Action) error {
	switch action.Kind {
	case change.Directory:
		mode, err := desiredDirectoryMode(action)
		if err != nil {
			return err
		}
		if err := root.Mkdir(action.Path, mode); err != nil {
			return safeError("create planned directory", err)
		}
		return nil
	case change.Remove:
		if err := root.Remove(action.Path); err != nil {
			return safeError("remove planned file", err)
		}
		return nil
	case change.Create, change.Replace:
		return replaceFile(root, action)
	case change.Symlink:
		return applySymlink(root, action)
	case change.Rename:
		if action.Path == "" || action.Target == "" || action.Path == action.Target {
			return errPlanShape
		}
		if err := root.Rename(action.Path, action.Target); err != nil {
			return safeError("rename planned directory", err)
		}
		return nil
	default:
		return errPlanShape
	}
}

func desiredDirectoryMode(action change.Action) (os.FileMode, error) {
	if action.Mode == 0 {
		return directoryMode, nil
	}
	if action.Mode != action.Mode.Perm() || !change.ValidDirectoryMode(action.Mode) {
		return 0, errInvalidDirectoryMode
	}
	return action.Mode.Perm(), nil
}
