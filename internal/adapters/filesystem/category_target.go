package filesystem

import (
	"context"
	"os"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/source"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func inspectCategoryTarget(ctx context.Context, categoryRoot *os.Root, state categoryState, folder harness.Folder, rel harness.RelativePath, policy categoryPathPolicy) (source.TargetSnapshot, error) {
	target := source.TargetSnapshot{}
	if state == categoryAbsent {
		target.MissingDirectories = missingCategoryDirectories(folder, rel)
		return target, nil
	}
	segments := strings.Split(string(rel), "/")
	current := ""
	missingAncestor := false
	for index := 0; index < len(segments)-1; index++ {
		if err := ctx.Err(); err != nil {
			return source.TargetSnapshot{}, err
		}
		segment := segments[index]
		next := joinCategoryPath(current, segment)
		harnessDir := categoryHarnessPath(folder, next)
		if missingAncestor {
			target.MissingDirectories = append(target.MissingDirectories, harnessDir)
			current = next
			continue
		}
		if err := checkCategoryCaseCollision(categoryRoot, current, segment, harnessDir, policy, &target.Findings); err != nil {
			return source.TargetSnapshot{}, err
		}
		info, err := categoryRoot.Lstat(next)
		if err != nil {
			outcome, safe := classifyPathError(err, "inspect target directory")
			if outcome == outcomeFatal {
				return source.TargetSnapshot{}, safe
			}
			if outcome == outcomeMissing {
				target.MissingDirectories = append(target.MissingDirectories, harnessDir)
				missingAncestor = true
				current = next
				continue
			}
			if err := recordOutcomeFinding(&target.Findings, outcome, harnessDir, nil); err != nil {
				return source.TargetSnapshot{}, err
			}
			return target, nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target.Findings = append(target.Findings, diagnostic.NewError(
				codePathSymlink, harnessDir, diagnostic.Position{}, policy.symlinkMessage, fixPathSymlink,
			))
			return target, nil
		}
		if !info.IsDir() {
			target.Findings = append(target.Findings, diagnostic.NewError(
				codePathDirectory, harnessDir, diagnostic.Position{}, policy.directoryMessage, policy.directoryFix,
			))
			return target, nil
		}
		current = next
	}
	targetPath := categoryHarnessPath(folder, string(rel))
	finalName := segments[len(segments)-1]
	if missingAncestor {
		return target, nil
	}
	if err := checkCategoryCaseCollision(categoryRoot, current, finalName, targetPath, policy, &target.Findings); err != nil {
		return source.TargetSnapshot{}, err
	}
	info, err := categoryRoot.Lstat(string(rel))
	if err != nil {
		outcome, safe := classifyPathError(err, "inspect target")
		if outcome == outcomeFatal {
			return source.TargetSnapshot{}, safe
		}
		if outcome != outcomeMissing {
			if err := recordOutcomeFinding(&target.Findings, outcome, targetPath, nil); err != nil {
				return source.TargetSnapshot{}, err
			}
		}
		return target, nil
	}
	target.Exists = true
	if info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		target.Snapshot = change.Snapshot{Exists: true, Regular: false}
		return target, nil
	}
	target.Regular = true
	target.Snapshot = change.Snapshot{Exists: true, Regular: true, Mode: info.Mode().Perm()}
	data, outcome, err := readContained(categoryRoot, string(rel))
	if err != nil {
		return source.TargetSnapshot{}, err
	}
	if outcome != outcomeOK {
		if err := recordOutcomeFinding(&target.Findings, outcome, targetPath, nil); err != nil {
			return source.TargetSnapshot{}, err
		}
		return target, nil
	}
	target.Snapshot.Data = data
	return target, nil
}

func missingCategoryDirectories(folder harness.Folder, rel harness.RelativePath) []string {
	directories := []string{string(folder)}
	segments := strings.Split(string(rel), "/")
	current := ""
	for index := 0; index < len(segments)-1; index++ {
		current = joinCategoryPath(current, segments[index])
		directories = append(directories, categoryHarnessPath(folder, current))
	}
	return directories
}

func checkCategoryCaseCollision(categoryRoot *os.Root, parent, name, harnessPath string, policy categoryPathPolicy, findings *[]diagnostic.Diagnostic) error {
	directory, err := categoryRoot.Open(directoryOpenPath(parent))
	if err != nil {
		return safeError("open category directory for collision check", err)
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return safeError("list category directory for collision check", readErr)
	}
	if closeErr != nil {
		return safeError("close category directory", closeErr)
	}
	for _, candidate := range names {
		if candidate != name && strings.EqualFold(candidate, name) {
			*findings = append(*findings, diagnostic.NewError(
				policy.collisionCode, harnessPath, diagnostic.Position{}, policy.collisionMessage, policy.collisionFix,
			))
			return nil
		}
	}
	return nil
}
