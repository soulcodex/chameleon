// Package buildversion exposes product identity and schema source metadata injected at build time.
package buildversion

import "strconv"

const (
	defaultIdentity = "dev"
	// ChannelDev identifies an explicitly development build.
	ChannelDev = "dev"
	// ChannelRelease identifies an explicitly release build.
	ChannelRelease  = "release"
	releasePrefix   = "v"
	versionParts    = 3
	sha1HexLength   = 40
	sha256HexLength = 64
)

var (
	version         = defaultIdentity
	source          = defaultIdentity
	channel         = ChannelDev
	schemaSourceRef = ""
)

// Info describes the product identity and immutable scaffold schema source supplied by the build.
type Info struct {
	Version      string
	Source       string
	SchemaSource string
}

// Get returns the resolved injected build identity.
func Get() Info {
	return Info{
		Version:      version,
		Source:       source,
		SchemaSource: ResolveSchemaSource(version, channel, schemaSourceRef),
	}
}

// ResolveSchemaSource derives an immutable schema source from explicit build semantics.
func ResolveSchemaSource(productVersion, buildChannel, explicit string) string {
	switch buildChannel {
	case ChannelRelease:
		if tag, ok := releaseTag(productVersion); ok {
			return tag
		}
		return ""
	case ChannelDev:
		if ValidSchemaSource(explicit) && isFullCommit(explicit) {
			return explicit
		}
		return ""
	default:
		return ""
	}
}

// ValidSchemaSource reports whether ref is a strict release tag or full commit identity.
func ValidSchemaSource(ref string) bool {
	if isFullCommit(ref) {
		return true
	}
	if len(ref) <= len(releasePrefix) || ref[0] != releasePrefix[0] {
		return false
	}
	tag, ok := releaseTag(ref[1:])
	return ok && tag == ref
}

func releaseTag(productVersion string) (string, bool) {
	parts := splitVersion(productVersion)
	if len(parts) != versionParts {
		return "", false
	}
	for _, part := range parts {
		if !strictDecimal(part) {
			return "", false
		}
	}
	return releasePrefix + productVersion, true
}

func splitVersion(productVersion string) []string {
	parts := make([]string, 0, versionParts)
	start := 0
	for index := 0; index < len(productVersion); index++ {
		if productVersion[index] == '.' {
			parts = append(parts, productVersion[start:index])
			start = index + 1
		}
	}
	parts = append(parts, productVersion[start:])
	return parts
}

func strictDecimal(raw string) bool {
	if raw == "" {
		return false
	}
	if len(raw) > 1 && raw[0] == '0' {
		return false
	}
	for index := 0; index < len(raw); index++ {
		if raw[index] < '0' || raw[index] > '9' {
			return false
		}
	}
	_, err := strconv.Atoi(raw)
	return err == nil
}

func isFullCommit(raw string) bool {
	if len(raw) != sha1HexLength && len(raw) != sha256HexLength {
		return false
	}
	for index := 0; index < len(raw); index++ {
		ch := raw[index]
		if ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' {
			continue
		}
		return false
	}
	return true
}
