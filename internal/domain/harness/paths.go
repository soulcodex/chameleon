// Package harness owns typed manifest locations, paths and Markdown policy.
package harness

import (
	"errors"
	"strings"
)

// ManifestFileName is the sole authoring manifest filename.
const ManifestFileName = "chameleon.yaml"

// Root control filenames owned by harness locations and mutation roots.
const (
	AgentsFileName    = "AGENTS.md"
	RouterFileName    = "ROUTER.md"
	LockFileName      = "chameleon.skills.lock.json"
	GitignoreFileName = ".gitignore"
)

// Default folder values used when a manifest or location omits a folder.
const (
	DefaultRulesFolder    Folder = "rules"
	DefaultAgentsFolder   Folder = "agents"
	DefaultSkillsFolder   Folder = "skills"
	DefaultAdaptersFolder Folder = "adapters"
	DefaultStateFolder    Folder = ".chameleon"
)

// Reserved OKF control filenames that cannot be declared as concept resources.
const (
	IndexFileName         = "index.md"
	LogFileName           = "log.md"
	minDottedFolderLength = 2
)

var (
	errPortableID     = errors.New("invalid portable identifier")
	errFolder         = errors.New("invalid folder name")
	errRelativePath   = errors.New("invalid relative path")
	errRepositoryPath = errors.New("invalid repository path")
)

// PortableID is a lower-case portable identifier for owned named concepts.
type PortableID string

// Folder is one portable child folder name.
type Folder string

// RelativePath is a safe path relative to its owning location root.
type RelativePath string

// RepositoryPath is a remote upstream path where "." names the repository root.
type RepositoryPath string

// ResourcePath is a harness-relative resource path used in reports.
type ResourcePath string

// ParsePortableID validates and converts a portable identifier.
func ParsePortableID(raw string) (PortableID, error) {
	if !ValidPortableID(raw) {
		return "", errPortableID
	}
	return PortableID(raw), nil
}

// ValidPortableID reports whether raw matches the portable identifier grammar.
func ValidPortableID(raw string) bool {
	if raw == "" || raw[0] < 'a' || raw[0] > 'z' {
		return false
	}
	afterSeparator := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		switch {
		case ch >= 'a' && ch <= 'z':
			afterSeparator = false
		case ch >= '0' && ch <= '9':
			if i == 0 {
				return false
			}
			afterSeparator = false
		case ch == '-' || ch == '_':
			if i == 0 || i == len(raw)-1 || afterSeparator {
				return false
			}
			afterSeparator = true
		default:
			return false
		}
	}
	return !afterSeparator
}

// ParseFolder validates and converts a configured category folder.
func ParseFolder(raw string) (Folder, error) {
	if !ValidFolder(raw) {
		return "", errFolder
	}
	return Folder(raw), nil
}

// ValidFolder reports whether raw is one lower-case portable folder component.
func ValidFolder(raw string) bool {
	if raw == "" || raw == IndexFileName || raw == LogFileName {
		return false
	}
	first := raw[0]
	if first == '.' {
		if len(raw) < minDottedFolderLength {
			return false
		}
		raw = raw[1:]
		first = raw[0]
	}
	if first < 'a' || first > 'z' {
		return false
	}
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '-' {
			continue
		}
		if ch == '.' && i+1 < len(raw) && validFolderDotNext(raw[i+1]) {
			continue
		}
		return false
	}
	return true
}

func validFolderDotNext(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= '0' && ch <= '9' || ch == '_' || ch == '-'
}

// ParseRelativePath validates and converts a safe relative path.
func ParseRelativePath(raw string) (RelativePath, error) {
	if !ValidRelativePath(raw) {
		return "", errRelativePath
	}
	return RelativePath(raw), nil
}

// ParseRepositoryPath validates and converts a remote repository path.
func ParseRepositoryPath(raw string) (RepositoryPath, error) {
	if !ValidRepositoryPath(raw) {
		return "", errRepositoryPath
	}
	return RepositoryPath(raw), nil
}

// ValidRepositoryPath reports whether raw is "." or a safe relative repository path.
func ValidRepositoryPath(raw string) bool {
	return raw == "." || ValidRelativePath(raw)
}

// ValidRelativePath reports whether raw is a safe slash-separated relative path.
func ValidRelativePath(raw string) bool {
	if raw == "" || strings.ContainsRune(raw, '\\') {
		return false
	}
	segments := strings.Split(raw, "/")
	for _, segment := range segments {
		if !validPathSegment(segment) {
			return false
		}
	}
	return true
}

func validPathSegment(segment string) bool {
	if segment == "" || segment == "." || segment == ".." {
		return false
	}
	first := segment[0]
	if !isASCIIAlphanumeric(first) {
		return false
	}
	for i := 1; i < len(segment); i++ {
		ch := segment[i]
		if !isASCIIAlphanumeric(ch) && ch != '.' && ch != '_' && ch != '-' {
			return false
		}
	}
	return true
}

func isASCIIAlphanumeric(ch byte) bool {
	return ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9'
}

// ResolveResource joins a location folder and a contained relative path once.
func ResolveResource(folder Folder, rel RelativePath) ResourcePath {
	return JoinResource(ResourcePath(folder), rel)
}

// JoinResource appends a relative path once to an existing resource root.
func JoinResource(base ResourcePath, rel RelativePath) ResourcePath {
	if rel == "" {
		return base
	}
	return ResourcePath(string(base) + "/" + string(rel))
}

// ValidateConceptEntry validates one declared rule or agent entry path.
func ValidateConceptEntry(rel RelativePath) bool {
	raw := string(rel)
	if !ValidRelativePath(raw) || !strings.HasSuffix(raw, ".md") {
		return false
	}
	base := raw
	if slash := strings.LastIndex(raw, "/"); slash >= 0 {
		base = raw[slash+1:]
	}
	return base != IndexFileName && base != LogFileName
}
