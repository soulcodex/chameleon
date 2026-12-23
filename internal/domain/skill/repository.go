package skill

import (
	"errors"
	"net/url"
	"strings"
)

const (
	repositoryScheme       = "https"
	repositoryHost         = "github.com"
	repositorySuffix       = ".git"
	repositorySeparator    = "/"
	repositoryShorthandSep = "/"
	repositorySegmentCount = 2
	ownerMaxLength         = 39
	repositoryMaxLength    = 100
	refMaxLength           = 255
	refPrefix              = "refs/"
	refHeadsPrefix         = "refs/heads/"
	refTagsPrefix          = "refs/tags/"
)

var (
	// ErrUnsupportedRepository reports a repository host outside github.com.
	ErrUnsupportedRepository = errors.New("skill repository host is not supported; only github.com is supported")
	// ErrInvalidRepository reports a malformed repository shorthand or URL.
	ErrInvalidRepository = errors.New("skill repository must be GitHub owner/repo shorthand or an HTTPS github.com URL")
	// ErrInvalidRefSelector reports an unsafe or malformed Git ref selector.
	ErrInvalidRefSelector = errors.New("skill ref selector must be a safe Git branch, tag, or commit selector")
)

// Repository is the canonical validated GitHub repository identity.
type Repository struct {
	Owner     string
	Name      string
	Canonical string
}

// ParseRepository accepts owner/repo shorthand or an HTTPS github.com URL.
func ParseRepository(raw string) (Repository, error) {
	if raw == "" || hasControl(raw) {
		return Repository{}, ErrInvalidRepository
	}
	if strings.Contains(raw, "://") {
		return parseRepositoryURL(raw)
	}
	return parseRepositoryShorthand(raw)
}

func parseRepositoryURL(raw string) (Repository, error) {
	if strings.Contains(raw, "%") || strings.ContainsAny(raw, "?#\\") {
		return Repository{}, ErrInvalidRepository
	}
	parsed, err := url.Parse(raw)
	if err != nil {
		return Repository{}, ErrInvalidRepository
	}
	if parsed.Scheme != repositoryScheme {
		return Repository{}, ErrInvalidRepository
	}
	if parsed.Hostname() != repositoryHost {
		return Repository{}, ErrUnsupportedRepository
	}
	if parsed.Host != repositoryHost || parsed.User != nil || parsed.Opaque != "" ||
		parsed.RawQuery != "" || parsed.ForceQuery || parsed.Fragment != "" || parsed.RawPath != "" {
		return Repository{}, ErrInvalidRepository
	}
	if !strings.HasPrefix(parsed.Path, repositorySeparator) {
		return Repository{}, ErrInvalidRepository
	}
	segments := strings.Split(strings.TrimPrefix(parsed.Path, repositorySeparator), repositorySeparator)
	if len(segments) != repositorySegmentCount {
		return Repository{}, ErrInvalidRepository
	}
	return buildRepository(segments[0], segments[1])
}

func parseRepositoryShorthand(raw string) (Repository, error) {
	if strings.ContainsAny(raw, "?#@:\\") {
		return Repository{}, ErrInvalidRepository
	}
	segments := strings.Split(raw, repositoryShorthandSep)
	if len(segments) != repositorySegmentCount {
		return Repository{}, ErrInvalidRepository
	}
	return buildRepository(segments[0], segments[1])
}

func buildRepository(owner, name string) (Repository, error) {
	name = strings.TrimSuffix(name, repositorySuffix)
	if !validOwner(owner) || !validRepositoryName(name) {
		return Repository{}, ErrInvalidRepository
	}
	return Repository{
		Owner:     owner,
		Name:      name,
		Canonical: repositoryScheme + "://" + repositoryHost + "/" + owner + "/" + name + repositorySuffix,
	}, nil
}

func validOwner(owner string) bool {
	if owner == "" || len(owner) > ownerMaxLength || owner[0] == '-' || owner[len(owner)-1] == '-' {
		return false
	}
	for index := 0; index < len(owner); index++ {
		character := owner[index]
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' || character == '-' {
			continue
		}
		return false
	}
	return true
}

func validRepositoryName(name string) bool {
	if name == "" || name == "." || name == ".." || len(name) > repositoryMaxLength {
		return false
	}
	for index := 0; index < len(name); index++ {
		character := name[index]
		if character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' ||
			character >= '0' && character <= '9' || character == '.' || character == '_' || character == '-' {
			continue
		}
		return false
	}
	return true
}

func hasControl(raw string) bool {
	for index := 0; index < len(raw); index++ {
		if raw[index] < controlLimit || raw[index] == deleteControl {
			return true
		}
	}
	return false
}

// ValidRefSelector reports whether raw is a portable Git ref selector.
func ValidRefSelector(raw string) bool {
	if raw == "" || len(raw) > refMaxLength || hasControl(raw) {
		return false
	}
	first := raw[0]
	if !isRefStart(first) {
		return false
	}
	for index := 0; index < len(raw); index++ {
		if !isRefCharacter(raw[index]) {
			return false
		}
	}
	segments := strings.Split(raw, repositorySeparator)
	for _, segment := range segments {
		if !validRefSegment(segment) {
			return false
		}
	}
	if !strings.HasPrefix(raw, refPrefix) {
		return true
	}
	if strings.HasPrefix(raw, refHeadsPrefix) || TagSelector(raw) {
		return raw != refHeadsPrefix && raw != refTagsPrefix && !strings.HasSuffix(raw, repositorySeparator)
	}
	return false
}

// TagSelector reports whether selector uses the Git tag ref prefix.
func TagSelector(selector string) bool {
	return strings.HasPrefix(selector, refTagsPrefix)
}

func isRefStart(character byte) bool {
	return character >= 'a' && character <= 'z' || character >= 'A' && character <= 'Z' || character >= '0' && character <= '9'
}

func isRefCharacter(character byte) bool {
	return isRefStart(character) || character == '.' || character == '_' || character == '-' ||
		character == '/'
}

func validRefSegment(segment string) bool {
	if segment == "" || segment == "." || segment == ".." {
		return false
	}
	return segment[0] != '.'
}
