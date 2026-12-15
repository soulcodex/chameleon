// Package application owns Chameleon use cases.
package application

import "github.com/soulcodex/chameleon/internal/pkg/buildversion"

// ProductName is the canonical Chameleon product name.
const ProductName = "chameleon"

// Identity is the product identity presented by the CLI.
type Identity struct {
	Product string
	Version string
	Source  string
}

// Service holds application use cases with their injected build metadata.
type Service struct {
	identity Identity
}

// New constructs the application service from injected build metadata.
func New(info buildversion.Info) Service {
	return Service{
		identity: Identity{
			Product: ProductName,
			Version: info.Version,
			Source:  info.Source,
		},
	}
}

// Identity returns the running product identity.
func (s Service) Identity() Identity {
	return s.identity
}
