package skill

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/soulcodex/chameleon/internal/domain/harness"
)

const (
	contentHashPrefix = "chameleon.skill.content.v1"
	uint64FieldBytes  = 8
	controlLimit      = 0x20
	deleteControl     = 0x7f
)

var (
	// ErrUnsupportedSourceKind reports an unknown skill source kind.
	ErrUnsupportedSourceKind = errors.New("unsupported skill source kind")
	// ErrDuplicatePayloadPath reports two payload records claiming one path.
	ErrDuplicatePayloadPath = errors.New("duplicate skill payload path")
	// ErrUnsafePayloadPath reports a payload path outside the portable Git tree grammar.
	ErrUnsafePayloadPath = errors.New("unsafe skill payload path")
)

var (
	payloadPrefixBytes  = []byte(contentHashPrefix)
	payloadPrefixEnd    = []byte{0}
	executableFlagStart = []byte{1}
	executableFlagNone  = []byte{0}
)

// PayloadFile is one regular-file payload record at a tree-relative path.
type PayloadFile struct {
	Path       string
	Content    []byte
	Executable bool
}

// ValidResourcePath reports whether path is a safe slash-separated UTF-8 payload path.
func ValidResourcePath(path string) bool {
	if path == "" || !utf8.ValidString(path) || strings.Contains(path, "\\") {
		return false
	}
	for _, character := range path {
		if character < controlLimit || character == deleteControl {
			return false
		}
	}
	for _, segment := range strings.Split(path, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// PayloadSHA256 computes the framed SHA-256 digest of complete payload file records.
func PayloadSHA256(files []PayloadFile) (string, error) {
	ordered := append([]PayloadFile(nil), files...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Path < ordered[j].Path })
	hasher := sha256.New()
	_, _ = hasher.Write(payloadPrefixBytes)
	_, _ = hasher.Write(payloadPrefixEnd)
	var length [uint64FieldBytes]byte
	for index, file := range ordered {
		if !ValidResourcePath(file.Path) {
			return "", ErrUnsafePayloadPath
		}
		if index > 0 && ordered[index-1].Path == file.Path {
			return "", ErrDuplicatePayloadPath
		}
		binary.BigEndian.PutUint64(length[:], uint64(len(file.Path)))
		_, _ = hasher.Write(length[:])
		_, _ = hasher.Write([]byte(file.Path))
		if file.Executable {
			_, _ = hasher.Write(executableFlagStart)
		} else {
			_, _ = hasher.Write(executableFlagNone)
		}
		binary.BigEndian.PutUint64(length[:], uint64(len(file.Content)))
		_, _ = hasher.Write(length[:])
		_, _ = hasher.Write(file.Content)
	}
	return hex.EncodeToString(hasher.Sum(nil)), nil
}

type declarationRecord struct {
	Scope       string            `json:"scope"`
	ID          string            `json:"id"`
	Source      declarationSource `json:"source"`
	Destination string            `json:"destination"`
}

type declarationSource struct {
	Type         string `json:"type"`
	Path         string `json:"path,omitempty"`
	Repository   string `json:"repository,omitempty"`
	SkillPath    string `json:"skill_path,omitempty"`
	RequestedRef string `json:"requested_ref,omitempty"`
}

// DeclarationSHA256 hashes the normalized declaration identity without activation or credentials.
func DeclarationSHA256(entry harness.SkillEntry) (string, error) {
	source, err := declarationSourceFor(entry.Source)
	if err != nil {
		return "", err
	}
	record := declarationRecord{
		Scope:       string(entry.Scope),
		ID:          string(entry.ID),
		Source:      source,
		Destination: string(Destination(entry)),
	}
	encoded, err := json.Marshal(record)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

func declarationSourceFor(source harness.SkillSource) (declarationSource, error) {
	switch source.Kind {
	case harness.SkillSourceLocal:
		return declarationSource{Type: string(harness.SkillSourceLocal), Path: string(source.Path)}, nil
	case harness.SkillSourceGit:
		return declarationSource{
			Type:         string(harness.SkillSourceGit),
			Repository:   source.Repository,
			SkillPath:    string(source.SkillPath),
			RequestedRef: source.Ref,
		}, nil
	default:
		return declarationSource{}, ErrUnsupportedSourceKind
	}
}
