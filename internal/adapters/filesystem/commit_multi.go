package filesystem

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
)

var errInvalidMultiPlan = errors.New("invalid multi-root mutation plan")

type createStep struct {
	scope change.Scope
	path  string
}

// CommitMulti preflights and commits one ordered cross-root plan with ordered locks and per-action rechecks.
func (m *Mutator) CommitMulti(ctx context.Context, plan change.MultiPlan) (change.Outcome, error) {
	outcome := change.Outcome{
		Committed: make([]change.Summary, 0),
		Failed:    make([]change.Summary, 0),
		Remaining: make([]change.Summary, 0),
	}
	roots := make(map[change.Scope]string, len(plan.Roots))
	steps := make([]createStep, 0)
	for _, root := range plan.Roots {
		if root.Scope == "" || root.Path == "" || !filepath.IsAbs(root.Path) {
			return outcome, errInvalidMultiPlan
		}
		cleaned := filepath.Clean(root.Path)
		if _, duplicate := roots[root.Scope]; duplicate {
			return outcome, errInvalidMultiPlan
		}
		roots[root.Scope] = cleaned
		for _, directory := range root.MissingDirectories {
			if !filepath.IsAbs(directory) || filepath.Clean(directory) != directory {
				return outcome, errInvalidMultiPlan
			}
			steps = append(steps, createStep{scope: root.Scope, path: directory})
		}
	}
	for _, action := range plan.Actions {
		if _, ok := roots[action.Scope]; !ok || !validRelativeActionPath(action.Path) {
			return outcome, errInvalidMultiPlan
		}
	}
	if err := validateCreationPlan(plan, roots); err != nil {
		outcome.Remaining = append(outcome.Remaining, plan.Summarize()...)
		return outcome, err
	}
	for index, step := range steps {
		if err := ctx.Err(); err != nil {
			outcome.Remaining = append(outcome.Remaining, remainingSteps(steps[index:], plan.Actions)...)
			return outcome, err
		}
		if err := os.Mkdir(step.path, directoryMode); err != nil {
			outcome.Failed = append(outcome.Failed, change.Summary{
				Kind: change.Directory, Scope: step.scope, Path: step.path,
			})
			outcome.Remaining = append(outcome.Remaining, remainingSteps(steps[index+1:], plan.Actions)...)
			return outcome, safeError("create selected apply root directory", err)
		}
		outcome.Committed = append(outcome.Committed, change.Summary{
			Kind: change.Directory, Scope: step.scope, Path: step.path,
		})
	}
	opened := make(map[change.Scope]*os.Root, len(roots))
	closeRoots := func() {
		for _, root := range opened {
			_ = root.Close()
		}
	}
	for scope, rootPath := range roots {
		if err := validateExistingRoot(rootPath); err != nil {
			closeRoots()
			outcome.Remaining = append(outcome.Remaining, change.Summarize(plan.Actions)...)
			return outcome, err
		}
		root, err := os.OpenRoot(rootPath)
		if err != nil {
			closeRoots()
			outcome.Remaining = append(outcome.Remaining, change.Summarize(plan.Actions)...)
			return outcome, safeError("open selected apply root", err)
		}
		opened[scope] = root
	}
	lockOrder := make([]change.Scope, 0, len(roots))
	for scope := range roots {
		lockOrder = append(lockOrder, scope)
	}
	sort.SliceStable(lockOrder, func(i, j int) bool { return roots[lockOrder[i]] < roots[lockOrder[j]] })
	locked := make([]*os.File, 0, len(lockOrder))
	unlock := func() {
		for _, file := range locked {
			_ = file.Close()
		}
	}
	for _, scope := range lockOrder {
		lock, err := acquireRootLock(opened[scope])
		if err != nil {
			unlock()
			closeRoots()
			outcome.Remaining = append(outcome.Remaining, change.Summarize(plan.Actions)...)
			return outcome, err
		}
		locked = append(locked, lock)
	}
	defer unlock()
	defer closeRoots()
	rootFor := actionRootResolver(func(action change.Action) *os.Root { return opened[action.Scope] })
	if err := commitActionSequence(ctx, rootFor, plan.Actions, 0, &outcome); err != nil {
		return outcome, err
	}
	return outcome, nil
}

func validateCreationPlan(plan change.MultiPlan, roots map[change.Scope]string) error {
	for _, root := range plan.Roots {
		rootPath := roots[root.Scope]
		info, err := os.Lstat(rootPath)
		if len(root.MissingDirectories) == 0 {
			if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
				return errRootNotDirectory
			}
			continue
		}
		if err == nil {
			return errRootAppeared
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return safeError("inspect OpenCode configuration root", err)
		}
		if filepath.Clean(root.MissingDirectories[len(root.MissingDirectories)-1]) != rootPath {
			return errInvalidMultiPlan
		}
		first := root.MissingDirectories[0]
		parent := filepath.Dir(first)
		parentInfo, parentErr := os.Lstat(parent)
		if parentErr != nil || parentInfo.Mode()&os.ModeSymlink != 0 || !parentInfo.IsDir() {
			return errRootParent
		}
		for index, directory := range root.MissingDirectories {
			if index > 0 && filepath.Dir(directory) != root.MissingDirectories[index-1] {
				return errInvalidMultiPlan
			}
			if _, statErr := os.Lstat(directory); statErr == nil {
				return errRootAppeared
			} else if !errors.Is(statErr, fs.ErrNotExist) {
				return safeError("inspect OpenCode configuration directory", statErr)
			}
		}
	}
	return nil
}

func validRelativeActionPath(path string) bool {
	if path == "" || filepath.IsAbs(path) || strings.Contains(path, "\\") {
		return false
	}
	cleaned := filepath.ToSlash(filepath.Clean(path))
	return cleaned != ".." && !strings.HasPrefix(cleaned, "../")
}

func remainingSteps(steps []createStep, actions []change.Action) []change.Summary {
	result := make([]change.Summary, 0, len(steps)+len(actions))
	for _, step := range steps {
		result = append(result, change.Summary{Kind: change.Directory, Scope: step.scope, Path: step.path})
	}
	result = append(result, change.Summarize(actions)...)
	return result
}
