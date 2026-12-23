// Package output renders Chameleon results to explicit streams.
package output

import (
	"fmt"
	"io"

	"github.com/soulcodex/chameleon/internal/application"
)

const versionLineFormat = "%s %s (%s)\n"

// Renderer writes application results to a stream.
type Renderer struct {
	out io.Writer
}

// New constructs a Renderer bound to out.
func New(out io.Writer) Renderer {
	return Renderer{out: out}
}

// VersionLine formats the product identity as a single output line.
func VersionLine(identity application.Identity) string {
	return fmt.Sprintf(versionLineFormat, identity.Product, identity.Version, identity.Source)
}

// WriteVersion writes the product identity line.
func (r Renderer) WriteVersion(identity application.Identity) error {
	if _, err := io.WriteString(r.out, VersionLine(identity)); err != nil {
		return fmt.Errorf("write version: %w", err)
	}
	return nil
}
