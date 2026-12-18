package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/soulcodex/chameleon/internal/adapters/schema"
	skillapp "github.com/soulcodex/chameleon/internal/application/skill"
	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
	"github.com/soulcodex/chameleon/internal/domain/harness"
	skilldomain "github.com/soulcodex/chameleon/internal/domain/skill"
)

const (
	codeInstallTargetSymlink = "skill.target_symlink"
	codeInstallTargetDir     = "skill.target_not_directory"
	codeInstallTargetCase    = "skill.target_case_collision"

	messageInstallTargetSymlink = "Skill target path component must be a real directory, not a symbolic link."
	messageInstallTargetDir     = "Skill target path component must be a directory."
	messageInstallTargetCase    = "Skill target path collides with an existing path differing only by case."

	fixInstallTargetSymlink = "Replace the linked target path component with a real directory inside the harness root."
	fixInstallTargetDir     = "Replace the conflicting target path component with a directory or choose another destination."
	fixInstallTargetCase    = "Use a distinct destination path without case collisions."
)

var skillTargetPathPolicy = categoryPathPolicy{
	collisionCode:    codeInstallTargetCase,
	collisionMessage: messageInstallTargetCase,
	collisionFix:     fixInstallTargetCase,
}

// InspectInstall inspects confined canonical targets and derived ownership state without writes.
func (m *Mutator) InspectInstall(ctx context.Context, request skillapp.InstallInspectRequest) (skillapp.InstallInspectResult, error) {
	if err := ctx.Err(); err != nil {
		return skillapp.InstallInspectResult{}, err
	}
	rootPath, err := resolveRoot(request.Selection, m.cwd)
	if err != nil {
		return skillapp.InstallInspectResult{}, err
	}
	root, err := os.OpenRoot(rootPath)
	if err != nil {
		return skillapp.InstallInspectResult{}, safeError(messageOpenHarnessRoot, err)
	}
	defer func() { _ = root.Close() }()
	normalized, err := filepath.Abs(rootPath)
	if err != nil {
		return skillapp.InstallInspectResult{}, safeError("normalize harness root", err)
	}
	result := skillapp.InstallInspectResult{
		Root:    filepath.Clean(normalized),
		Targets: make([]skillapp.TargetInspection, 0, len(request.Targets)),
	}
	for _, target := range request.Targets {
		if err := ctx.Err(); err != nil {
			return skillapp.InstallInspectResult{}, err
		}
		inspection, err := inspectInstallTarget(ctx, root, target)
		if err != nil {
			return skillapp.InstallInspectResult{}, err
		}
		result.Targets = append(result.Targets, inspection)
	}
	ownership, err := inspectOwnership(root, request.Manifest, m.validator)
	if err != nil {
		return skillapp.InstallInspectResult{}, err
	}
	result.Ownership = ownership
	return result, nil
}

func inspectInstallTarget(ctx context.Context, root *os.Root, target harness.ResourcePath) (skillapp.TargetInspection, error) {
	result := skillapp.TargetInspection{Findings: make([]diagnostic.Diagnostic, 0)}
	if target == "" {
		return result, safeError("inspect install target", nil)
	}
	segments := strings.Split(string(target), "/")
	current := ""
	prefix := ""
	for index, segment := range segments {
		if err := ctx.Err(); err != nil {
			return skillapp.TargetInspection{}, err
		}
		next := joinCategoryPath(current, segment)
		prefix = joinCategoryPath(prefix, segment)
		if err := checkCategoryCaseCollision(root, current, segment, prefix, skillTargetPathPolicy, &result.Findings); err != nil {
			return skillapp.TargetInspection{}, err
		}
		info, err := root.Lstat(next)
		if err != nil {
			outcome, safe := classifyPathError(err, "inspect skill install target")
			if outcome == outcomeFatal {
				return skillapp.TargetInspection{}, safe
			}
			if outcome == outcomeMissing {
				missingPrefix := prefix
				result.MissingDirectories = append(result.MissingDirectories, missingPrefix)
				for _, missing := range segments[index+1:] {
					missingPrefix = missingPrefix + "/" + missing
					result.MissingDirectories = append(result.MissingDirectories, missingPrefix)
				}
				return result, nil
			}
			appendOutcomeFinding(&result.Findings, outcome, prefix)
			return result, nil
		}
		if info.Mode()&os.ModeSymlink != 0 {
			result.Findings = append(result.Findings, diagnostic.NewError(
				codeInstallTargetSymlink, prefix, diagnostic.Position{}, messageInstallTargetSymlink, fixInstallTargetSymlink,
			))
			return result, nil
		}
		if !info.IsDir() {
			result.Findings = append(result.Findings, diagnostic.NewError(
				codeInstallTargetDir, prefix, diagnostic.Position{}, messageInstallTargetDir, fixInstallTargetDir,
			))
			return result, nil
		}
		current = next
	}
	result.RealDirectory = true
	entries, err := walkTargetEntries(ctx, root, string(target))
	if err != nil {
		return skillapp.TargetInspection{}, err
	}
	result.Entries = entries
	return result, nil
}

func walkTargetEntries(ctx context.Context, root *os.Root, target string) ([]skillapp.ExistingEntry, error) {
	targetRoot, err := root.OpenRoot(target)
	if err != nil {
		return nil, safeError("open skill install target", err)
	}
	defer func() { _ = targetRoot.Close() }()
	entries := make([]skillapp.ExistingEntry, 0)
	if err := walkTargetDir(ctx, targetRoot, "", &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

func walkTargetDir(ctx context.Context, root *os.Root, dirRel string, entries *[]skillapp.ExistingEntry) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	directory, err := root.Open(directoryOpenPath(dirRel))
	if err != nil {
		return safeError("open skill install target directory", err)
	}
	names, readErr := directory.Readdirnames(-1)
	closeErr := directory.Close()
	if readErr != nil {
		return safeError("list skill install target directory", readErr)
	}
	if closeErr != nil {
		return safeError("close skill install target directory", closeErr)
	}
	sort.Strings(names)
	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}
		rel := joinCategoryPath(dirRel, name)
		info, err := root.Lstat(rel)
		if err != nil {
			return safeError("inspect skill install target entry", err)
		}
		entry := skillapp.ExistingEntry{Path: rel}
		switch {
		case info.Mode()&os.ModeSymlink != 0:
			entry.Kind = skillapp.ExistingSymlink
		case info.IsDir():
			entry.Kind = skillapp.ExistingDirectory
		case info.Mode().IsRegular():
			entry.Kind = skillapp.ExistingRegular
			entry.Executable = info.Mode().Perm()&executableMask != 0
			entry.Mode = info.Mode().Perm()
			data, outcome, readErr := readContained(root, rel)
			if readErr != nil {
				return readErr
			}
			if outcome != outcomeOK {
				return safeError("read skill install target entry", nil)
			}
			entry.Data = data
		default:
			entry.Kind = skillapp.ExistingOther
		}
		*entries = append(*entries, entry)
		if entry.Kind == skillapp.ExistingDirectory {
			if err := walkTargetDir(ctx, root, rel, entries); err != nil {
				return err
			}
		}
	}
	return nil
}

func inspectOwnership(root *os.Root, manifest harness.Manifest, validator *schema.Validator) (skillapp.OwnershipInspection, error) {
	result := skillapp.OwnershipInspection{
		Path:     string(harness.ResolveResource(manifest.Locations.State, harness.RelativePath(skilldomain.OwnershipFileName))),
		Findings: make([]diagnostic.Diagnostic, 0),
	}
	stateRoot, state, findings, err := openCategory(root, manifest.Locations.State)
	if err != nil {
		return skillapp.OwnershipInspection{}, err
	}
	result.Findings = append(result.Findings, findings...)
	if state == categoryInvalid {
		return result, nil
	}
	if state == categoryAbsent {
		result.MissingDirectories = append(result.MissingDirectories, string(manifest.Locations.State))
		return result, nil
	}
	defer func() { _ = stateRoot.Close() }()
	snapshot, err := readMutationSnapshot(stateRoot, skilldomain.OwnershipFileName)
	if err != nil {
		return skillapp.OwnershipInspection{}, err
	}
	result.Snapshot = snapshot
	if !snapshot.Exists {
		return result, nil
	}
	result.Present = true
	if !snapshot.Regular {
		result.Findings = append(result.Findings, diagnostic.NewError(
			codeOwnershipNotRegular, result.Path, diagnostic.Position{}, messageOwnershipNotRegular, fixOwnershipNotRegular,
		))
		return result, nil
	}
	receipt, valid, decodeFindings, err := decodeOwnership(validator, snapshot.Data, result.Path)
	if err != nil {
		return skillapp.OwnershipInspection{}, safeError("validate skills ownership receipt", err)
	}
	result.Receipt = receipt
	result.Valid = valid
	result.Findings = append(result.Findings, decodeFindings...)
	return result, nil
}
