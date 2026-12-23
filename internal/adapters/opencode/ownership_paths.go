package opencode

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"github.com/soulcodex/chameleon/internal/application/source"
	"path/filepath"
	"strings"

	"github.com/soulcodex/chameleon/internal/domain/diagnostic"
)

func newError(code, path, message, fix string) diagnostic.Diagnostic {
	return diagnostic.NewError(code, path, diagnostic.Position{}, message, fix)
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// overlapFindings rejects selected roots whose containment could overwrite canonical input or staging output.
func overlapFindings(sourceRoot, targetRoot string) []diagnostic.Diagnostic {
	source := filepath.Clean(sourceRoot)
	target := filepath.Clean(targetRoot)
	if source == "" || target == "" || containsPath(source, target) || containsPath(target, source) {
		return []diagnostic.Diagnostic{newError(
			codeOverlap, logicalPath(""), messageOverlap, fixOverlap,
		)}
	}
	return nil
}

func containsPath(parent, child string) bool {
	rel, err := filepath.Rel(parent, child)
	if err != nil || filepath.IsAbs(rel) {
		return false
	}
	return rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func joinOpenCodePath(parent, name string) string {
	if parent == "" {
		return name
	}
	return parent + "/" + name
}

func pathConflictFinding(relative string) diagnostic.Diagnostic {
	return newError(codePathConflict, logicalPath(relative), messagePathConflict, fixPathConflict)
}

func collisionFinding(relative string) diagnostic.Diagnostic {
	return newError(codeCollision, logicalPath(relative), messageCollision, fixCollision)
}

func ownedMissingFinding(relative string) diagnostic.Diagnostic {
	return newError(codeOwnedMissing, logicalPath(relative), messageOwnedMissing, fixRestoreOwned)
}

func ownedModifiedFinding(relative string) diagnostic.Diagnostic {
	return newError(codeOwnedModified, logicalPath(relative), messageOwnedModified, fixOwnedModified)
}

func isEscape(err error) bool {
	return errors.Is(err, source.ErrPathEscape)
}

// checkCaseCollisions reports case-only path conflicts for candidate selected-root-relative paths.
func checkCaseCollisions(reader source.RootReader, paths []string) ([]diagnostic.Diagnostic, error) {
	findings := make([]diagnostic.Diagnostic, 0)
	reported := make(map[string]bool)
	for _, path := range paths {
		if reported[path] {
			continue
		}
		conflict, err := caseConflict(reader, path)
		if err != nil {
			return nil, err
		}
		if conflict {
			reported[path] = true
			findings = append(findings, pathConflictFinding(path))
		}
	}
	return findings, nil
}

func caseConflict(reader source.RootReader, path string) (bool, error) {
	segments := strings.Split(path, "/")
	parent := ""
	for _, segment := range segments {
		names, err := reader.ReadDir(parent)
		if err != nil {
			if errors.Is(err, source.ErrNotFound) || errors.Is(err, source.ErrNotDirectory) {
				return false, nil
			}
			if isEscape(err) {
				return true, nil
			}
			return false, err
		}
		foundExact := false
		for _, name := range names {
			if name == segment {
				foundExact = true
				continue
			}
			if strings.EqualFold(name, segment) {
				return true, nil
			}
		}
		if !foundExact {
			return false, nil
		}
		parent = joinOpenCodePath(parent, segment)
	}
	return false, nil
}

// checkPathTypes verifies existing parent components are real directories for one managed path.
func checkPathTypes(reader source.RootReader, path string) ([]diagnostic.Diagnostic, error) {
	segments := strings.Split(path, "/")
	prefix := ""
	for index := 0; index < len(segments)-1; index++ {
		prefix = joinOpenCodePath(prefix, segments[index])
		info, err := reader.Lstat(prefix)
		if err != nil {
			if isEscape(err) {
				return []diagnostic.Diagnostic{pathConflictFinding(path)}, nil
			}
			return nil, err
		}
		if !info.Exists {
			return nil, nil
		}
		if info.IsSymlink || !info.IsDir {
			return []diagnostic.Diagnostic{pathConflictFinding(path)}, nil
		}
	}
	return nil, nil
}
