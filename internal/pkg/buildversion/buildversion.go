// Package buildversion exposes the product identity injected at build time.
package buildversion

const defaultIdentity = "dev"

var (
	version = defaultIdentity
	source  = defaultIdentity
)

// Info describes the version and source identity supplied by the build.
type Info struct {
	Version string
	Source  string
}

// Get returns the injected build identity.
func Get() Info {
	return Info{Version: version, Source: source}
}
