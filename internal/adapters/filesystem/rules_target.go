package filesystem

import (
	"context"
	"os"
	"strings"

	"github.com/soulcodex/chameleon/internal/application/change"
	"github.com/soulcodex/chameleon/internal/application/rule"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
)

func inspectRuleTarget(ctx context.Context, categoryRoot *os.Root, state categoryState, folder harness.Folder, rel harness.RelativePath) (rule.TargetSnapshot, error) {
	target := rule.TargetSnapshot{}
	if state == categoryAbsent {
		target.MissingDirectories = missingRuleDirectories(folder, rel)
		return target, nil
	}
	segments := strings.Split(string(rel), "/")
	current := ""
	missingAncestor := false
	for index := 0; index < len(segments)-1; index++ {
		if err := ctx.Err(); err != nil {
			return rule.TargetSnapshot{}, err
		}
		segment := segments[index]
		next := joinRulePath(current, segment)
		harnessDir := ruleHarnessPath(folder, next)
		if missingAncestor {
			target.MissingDirectories = append(target.MissingDirectories, harnessDir)
			current = next
			continue
		}
		if err := checkRuleCaseCollision(categoryRoot, current, segment, harnessDir, &target.Findings); err != nil {
			return rule.TargetSnapshot{}, err
		}
		info, err := categoryRoot.Lstat(next)
		if err != nil {
			outcome, safe := classifyPathError(err, "inspect rule target directory")
			if outcome == outcomeFatal {
				return rule.TargetSnapshot{}, safe
			}
			if outcome == outcomeMissing {
				target.MissingDirectories = append(target.MissingDirectories, harnessDir)
				missingAncestor = true
				current = next
				continue
			}
			if err := recordOutcomeFinding(&target.Findings, outcome, harnessDir, nil); err != nil {
				return rule.TargetSnapshot{}, err
			}
			return target, nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target.Findings = append(target.Findings, diagnostic.NewError(
				codeRulePathSymlink, harnessDir, diagnostic.Position{}, messagePathSymlink, fixPathSymlink,
			))
			return target, nil
		}
		if !info.IsDir() {
			target.Findings = append(target.Findings, diagnostic.NewError(
				codePathDirectory, harnessDir, diagnostic.Position{}, messagePathDir, fixPathDir,
			))
			return target, nil
		}
		current = next
	}
	targetPath := ruleHarnessPath(folder, string(rel))
	finalName := segments[len(segments)-1]
	if missingAncestor {
		return target, nil
	}
	if err := checkRuleCaseCollision(categoryRoot, current, finalName, targetPath, &target.Findings); err != nil {
		return rule.TargetSnapshot{}, err
	}
	info, err := categoryRoot.Lstat(string(rel))
	if err != nil {
		outcome, safe := classifyPathError(err, "inspect rule target")
		if outcome == outcomeFatal {
			return rule.TargetSnapshot{}, safe
		}
		if outcome != outcomeMissing {
			if err := recordOutcomeFinding(&target.Findings, outcome, targetPath, nil); err != nil {
				return rule.TargetSnapshot{}, err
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
		return rule.TargetSnapshot{}, err
	}
	if outcome != outcomeOK {
		if err := recordOutcomeFinding(&target.Findings, outcome, targetPath, nil); err != nil {
			return rule.TargetSnapshot{}, err
		}
		return target, nil
	}
	target.Snapshot.Data = data
	return target, nil
}

func missingRuleDirectories(folder harness.Folder, rel harness.RelativePath) []string {
	directories := []string{string(folder)}
	segments := strings.Split(string(rel), "/")
	current := ""
	for index := 0; index < len(segments)-1; index++ {
		current = joinRulePath(current, segments[index])
		directories = append(directories, ruleHarnessPath(folder, current))
	}
	return directories
}

func checkRuleCaseCollision(categoryRoot *os.Root, parent, name, harnessPath string, findings *[]diagnostic.Diagnostic) error {
	directory, err := categoryRoot.Open(directoryOpenPath(parent))
	if err != nil {
		return safeError("open rule directory for collision check", err)
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return safeError("list rule directory for collision check", readErr)
	}
	if closeErr != nil {
		return safeError("close rule directory", closeErr)
	}
	for _, candidate := range names {
		if candidate != name && strings.EqualFold(candidate, name) {
			*findings = append(*findings, diagnostic.NewError(
				codeRulePathCollide, harnessPath, diagnostic.Position{}, messagePathCollision, fixPathCollision,
			))
			return nil
		}
	}
	return nil
}

func directoryOpenPath(rel string) string {
	if rel == "" {
		return "."
	}
	return rel
}
